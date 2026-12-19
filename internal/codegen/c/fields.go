package c

// Field-level wire emission. Every rule here mirrors the C++ backend's folded
// form: the bit count is computed at GENERATION time and the offset written
// with serialize_write_bits, rather than calling a ranged helper with runtime
// bounds. That is what makes the C output bit-identical to the other four.

import (
	"fmt"
	"math/big"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// call wraps an expression that returns 1/0 in the early-out the whole target
// uses: a failed operation latches the stream error and unwinds immediately.
func (g *gen) call(ind, expr string) {
	g.pf("%sif ( !%s )\n%s{\n%s    return 0;\n%s}\n", ind, expr, ind, ind, ind)
}

func (g *gen) emitWriteField(f *ir.Field, ind string) {
	switch {
	case f.Type.Kind == ir.TString:
		// Composed from primitives, NOT serialize_write_string: schema frames
		// the length over [0, N] where the runtime's string call frames it over
		// [0, N-1]. One bit of difference, and every following field shifts.
		//
		// Check the length before inspecting the caller's buffer. Both text
		// rules are debug assertions on write; the reader validates untrusted
		// bytes in every build (SPEC §4.7, §5).
		g.call(ind, fmt.Sprintf("serialize_write_int( stream, value->%s_length, 0, %s )", f.Name, g.renderInt(f.Type.SizeExpr, big.NewInt(f.Type.Size))))
		g.pf("%s{\n%s    int32_t i;\n%s    for ( i = 0; i < value->%s_length; i++ )\n%s    {\n", ind, ind, ind, f.Name, ind)
		g.pf("%s        serialize_assert( value->%s[i] != 0 ); /* interior null on write (SPEC §4.7) */\n", ind, f.Name)
		g.pf("%s    }\n%s}\n", ind, ind)
		g.pf("%sserialize_assert( schema_utf8_valid_( (const uint8_t *) value->%s, value->%s_length ) ); /* ill-formed text on write (SPEC §5.1) */\n", ind, f.Name, f.Name)
		g.call(ind, fmt.Sprintf("serialize_write_bytes( stream, (const serialize_uint8_t *) value->%s, (int) value->%s_length )", f.Name, f.Name))
	case f.Type.Kind == ir.TBytes:
		g.call(ind, fmt.Sprintf("serialize_write_int( stream, value->%s_length, 0, %s )", f.Name, g.renderInt(f.Type.SizeExpr, big.NewInt(f.Type.Size))))
		g.call(ind, fmt.Sprintf("serialize_write_bytes( stream, value->%s, (int) value->%s_length )", f.Name, f.Name))
	case f.Array == ir.ArrayCounted:
		// the count is a writer contract like any other range: a debug assert
		// that compiles out under NDEBUG, ahead of the runtime call whose own
		// range check is an assert too. What is written is the caller's
		// responsibility in release; catching a bad count in debug is ours
		// (SPEC §4.6, §5)
		bound := g.renderInt(f.ArrayExpr, big.NewInt(f.ArrayBound))
		g.pf("%sserialize_assert( value->%s_count >= %d && value->%s_count <= %s );\n", ind, f.Name, f.ArrayMin, f.Name, bound)
		g.call(ind, fmt.Sprintf("serialize_write_int( stream, value->%s_count, %d, %s )", f.Name, f.ArrayMin, bound))
		g.pf("%s{\n%s    int32_t i;\n%s    for ( i = 0; i < value->%s_count; i++ )\n%s    {\n", ind, ind, ind, f.Name, ind)
		g.emitWriteScalar(f, fmt.Sprintf("value->%s[i]", f.Name), ind+"        ")
		g.pf("%s    }\n%s}\n", ind, ind)
	case f.Array == ir.ArrayFixed && g.bulkBytes[f]:
		// statically byte-aligned [N]uint8: the bulk path is byte-identical
		// to the per-byte loop (its internal align is zero bits here) and
		// memcpys instead of 8-bit packing
		g.call(ind, fmt.Sprintf("serialize_write_bytes( stream, value->%s, %s ) /* byte-aligned [N]uint8 — bulk copy, wire-identical to the per-byte loop */", f.Name, g.renderInt(f.ArrayExpr, big.NewInt(f.ArrayBound))))
	case f.Array == ir.ArrayFixed:
		g.pf("%s{\n%s    int32_t i;\n%s    for ( i = 0; i < %s; i++ )\n%s    {\n", ind, ind, ind, g.renderInt(f.ArrayExpr, big.NewInt(f.ArrayBound)), ind)
		g.emitWriteScalar(f, fmt.Sprintf("value->%s[i]", f.Name), ind+"        ")
		g.pf("%s    }\n%s}\n", ind, ind)
	default:
		g.emitWriteScalar(f, "value->"+f.Name, ind)
	}
}

func (g *gen) emitWriteScalar(f *ir.Field, expr, ind string) {
	switch f.Type.Kind {
	case ir.TBool:
		g.call(ind, fmt.Sprintf("serialize_write_bool( stream, %s )", expr))
	case ir.TFloat32:
		if f.HasFloatRange {
			// A compressed float is finite and inside [min, max] before it is
			// quantized (SPEC §5.1 row 10): caller misuse is a debug assert,
			// gone under NDEBUG, and a release build writes what the caller
			// passed. The runtime's [0, 1] clamp is not the value check, and
			// its integer clamp after rounding is part of quantizing an
			// in-range value (PACKET-WIRE-ALGORITHM §2.5).
			steps, wireBits := ir.CompressedFloatParams(f.FMin, f.FMax, f.Resolution)
			min32 := float32(f.FMin)
			max32 := float32(f.FMax)
			delta := max32 - min32
			g.pf("%sserialize_assert( %s >= %s && %s <= %s );\n", ind, expr,
				formatFloat32(min32), expr, formatFloat32(max32))
			// The runtime's precomputed entry point: the step
			// count, wire width and float32 range width depend only on the
			// declaration, so ir.CompressedFloatParams derives them ONCE at
			// generation time — the same derivation the Go fold
			// emits from — and the quantization arithmetic
			// keeps its one audited home in serialize.h.
			g.call(ind, fmt.Sprintf("serialize_write_compressed_float_precomputed( stream, %s, %du, %d, %s, %s )",
				expr, steps, wireBits, formatFloat32(delta), formatFloat32(min32)))
			return
		}
		g.call(ind, fmt.Sprintf("serialize_write_float( stream, %s )", expr))
	case ir.TFloat64:
		g.call(ind, fmt.Sprintf("serialize_write_double( stream, %s )", expr))
	case ir.TFixed:
		g.emitWriteFixed(f, expr, ind)
	case ir.TInt:
		if f.Type.Width == 128 {
			g.emitWrite128(f, expr, ind)
			return
		}
		g.emitWriteRangedInt(f, expr, ind)
	case ir.TBits:
		g.emitWriteBits(f, expr, ind)
	case ir.TNamed:
		switch ref := f.Type.Ref.(type) {
		case *ir.Enum:
			bits := ir.BitsRequired(big.NewInt(0), big.NewInt(ref.Max))
			// storage headroom above the wire range is writer misuse, not
			// content: a debug assert that compiles out under NDEBUG, the
			// same guard the C++ backend folds in (SPEC §5). The low half is
			// vacuous where the enum's underlying type is unsigned, which is
			// what the emitted storage asks for.
			g.pf("%sserialize_assert( %s <= %s_MAX );\n", ind, expr, screaming(f.Type.Name))
			if bits > 0 {
				g.call(ind, fmt.Sprintf("serialize_write_bits( stream, (serialize_uint32_t) %s, %d )", expr, bits))
			}
			// bits == 0: a degenerate range costs nothing — the value is
			// recovered from the range alone on read
		case *ir.Flags:
			if ref.WireBits < 64 {
				// storage is wider than the wire: a mask bit above the wire
				// width is writer misuse, not silent truncation — a debug
				// assert, the same guard the C++ backend folds in (SPEC §5)
				g.pf("%sserialize_assert( %s < ( 1ULL << %d ) );\n", ind, expr, ref.WireBits)
			}
			if ref.WireBits > 32 {
				wide := *f
				wide.Type.Width = ref.WireBits
				g.emitWriteBits(&wide, expr, ind)
				break
			}
			g.call(ind, fmt.Sprintf("serialize_write_bits( stream, (serialize_uint32_t) %s, %d )", expr, ref.WireBits))
		case *ir.Struct:
			g.call(ind, fmt.Sprintf("write_%s( stream, &%s )", snake(f.Type.Name), expr))
		case *ir.Union:
			g.call(ind, fmt.Sprintf("write_%s( stream, &%s )", snake(f.Type.Name), expr))
		default:
			g.unsupported("field %s references %s, whose kind has no C write emission", f.Name, f.Type.Name)
		}
	default:
		g.unsupported("field %s has type kind %v, which has no C write emission", f.Name, f.Type.Kind)
	}
}

func (g *gen) emitWriteRangedInt(f *ir.Field, expr, ind string) {
	if !f.HasIntRange {
		// bare integer at its storage width
		if f.Type.Width == 64 {
			g.call(ind, fmt.Sprintf("serialize_write_uint64( stream, (serialize_uint64_t) %s )", expr))
			return
		}
		if f.Type.Signed && f.Type.Width < 32 {
			// through the same-width unsigned first: the direct cast
			// sign-extends a negative intN past its declared width, which
			// write_bits asserts against. The C++ backend narrows the same way.
			g.call(ind, fmt.Sprintf("serialize_write_bits( stream, (serialize_uint32_t) (serialize_uint%d_t) %s, %d )", f.Type.Width, expr, f.Type.Width))
			return
		}
		g.call(ind, fmt.Sprintf("serialize_write_bits( stream, (serialize_uint32_t) %s, %d )", expr, f.Type.Width))
		return
	}

	// The FOLDED form, matching the other four backends: the bit count is
	// computed here, at generation time, and the offset written with
	// serialize_write_bits. Calling the ranged helper with runtime bounds
	// would be equivalent on the wire but not expressible in C for an
	// unsigned range wider than int32 -- [0, 4294967295] does not fit the
	// int32 parameter. Folding sidesteps that and is bit-identical by
	// construction.
	bits := ir.BitsRequired(f.IntMin, f.IntMax)
	g.emitRangeAssertWrite(f, expr, ind)
	if bits == 0 {
		return // degenerate range: the value is the range
	}
	// The offset is taken in UNSIGNED arithmetic, both operands cast first,
	// exactly as the C++ backend writes uint64_t( value ) - uint64_t( min ).
	// Subtracting in the storage's signed type overflows — undefined
	// behaviour — whenever value - min exceeds the type's maximum: any
	// value >= 0 against an INT64_MIN floor, or an int32 spanning more than
	// 2^31. Unsigned subtraction wraps modulo 2^N by definition, and the true
	// offset is in [0, 2^bits), so the low bits are exact. A field of 32 wire
	// bits or fewer subtracts in 32-bit unsigned arithmetic, the rest in 64.
	if bits <= 32 {
		offset := fmt.Sprintf("(serialize_uint32_t) ( %s )", expr)
		if f.IntMin.Sign() != 0 {
			offset = fmt.Sprintf("(serialize_uint32_t) %s - (serialize_uint32_t) %s", expr, paren(g.renderInt(f.IntMinExpr, f.IntMin)))
		}
		g.call(ind, fmt.Sprintf("serialize_write_bits( stream, %s, %d )", offset, bits))
		return
	}
	offset := "(serialize_uint64_t) " + expr
	if f.IntMin.Sign() != 0 {
		offset = fmt.Sprintf("(serialize_uint64_t) %s - (serialize_uint64_t) %s", expr, paren(g.renderInt(f.IntMinExpr, f.IntMin)))
	}
	// low 32 first, then the remainder -- the same split serialize_bits uses
	g.pf("%s{\n%s    serialize_uint64_t offset_value = %s;\n", ind, ind, offset)
	g.call(ind+"    ", "serialize_write_bits( stream, (serialize_uint32_t) ( offset_value & 0xFFFFFFFFu ), 32 )")
	g.call(ind+"    ", fmt.Sprintf("serialize_write_bits( stream, (serialize_uint32_t) ( offset_value >> 32 ), %d )", bits-32))
	g.pf("%s}\n", ind)
}

// emitRangeAssertWrite asserts the field's declared range on write. A value
// outside it is WRITER MISUSE, not content: the guard is a serialize_assert
// that fires in a debug build and compiles out under NDEBUG, exactly as the
// C++ backend's emitWriteRangedFold32/64 fold it in (SPEC §5). "Every
// language, by design, compiles out asserts/checks in release build. This is
// the whole point!"
//
// Each half is emitted only when it CAN be false for the storage type. GCC's
// -Wtype-limits rejects a vacuous comparison (an unsigned value < 0, or a
// bound at the type's own maximum) and this family builds with -Werror, so a
// guard that is merely redundant on clang is a build failure on gcc. The C++
// backend elides the same way; it just gets there by casting to int64_t.
func (g *gen) emitRangeAssertWrite(f *ir.Field, expr, ind string) {
	if g.refuseBounds {
		if g.prechecked[f] {
			return // refused at the top of the write function
		}
		if cond := g.rangeOutside(f, expr); cond != "" {
			g.pf("%sif ( %s )\n%s{\n%s    return serialize_write_fail( stream );\n%s}\n", ind, cond, ind, ind, ind)
		}
		return
	}
	loNeeded, hiNeeded := true, true
	if lo, hi, ok := storageRange(f); ok {
		if f.IntMin.Cmp(lo) <= 0 {
			loNeeded = false
		}
		if f.IntMax.Cmp(hi) >= 0 {
			hiNeeded = false
		}
	}
	if !loNeeded && !hiNeeded {
		return // the declared range is the storage range: nothing to check
	}

	cast := "serialize_int64_t"
	suffix := "LL"
	if !f.Type.Signed && f.Type.Width >= 64 {
		cast = "serialize_uint64_t"
		suffix = "ULL"
	}

	lo := g.renderIntSuffixed(f.IntMinExpr, f.IntMin, suffix)
	hi := g.renderIntSuffixed(f.IntMaxExpr, f.IntMax, suffix)
	var cond string
	switch {
	case loNeeded && hiNeeded:
		cond = fmt.Sprintf("(%s) %s >= %s && (%s) %s <= %s", cast, expr, lo, cast, expr, hi)
	case loNeeded:
		cond = fmt.Sprintf("(%s) %s >= %s", cast, expr, lo)
	default:
		cond = fmt.Sprintf("(%s) %s <= %s", cast, expr, hi)
	}
	g.pf("%sserialize_assert( %s );\n", ind, cond)
}

// rangeOutside is the C condition that holds when expr is OUTSIDE the field's
// declared range (Config.RefuseBounds, --c-bounds refuse), with the same
// vacuous-half elision as emitRangeAssertWrite; empty when the declared range
// is the storage range.
func (g *gen) rangeOutside(f *ir.Field, expr string) string {
	if f.Type.Width == 128 {
		return g.rangeOutside128(f, expr)
	}
	loNeeded, hiNeeded := true, true
	if lo, hi, ok := storageRange(f); ok {
		if f.IntMin.Cmp(lo) <= 0 {
			loNeeded = false
		}
		if f.IntMax.Cmp(hi) >= 0 {
			hiNeeded = false
		}
	}
	cast := "serialize_int64_t"
	suffix := "LL"
	if !f.Type.Signed && f.Type.Width >= 64 {
		cast = "serialize_uint64_t"
		suffix = "ULL"
	}
	lo := g.renderIntSuffixed(f.IntMinExpr, f.IntMin, suffix)
	hi := g.renderIntSuffixed(f.IntMaxExpr, f.IntMax, suffix)
	switch {
	case loNeeded && hiNeeded:
		return fmt.Sprintf("(%s) %s < %s || (%s) %s > %s", cast, expr, lo, cast, expr, hi)
	case loNeeded:
		return fmt.Sprintf("(%s) %s < %s", cast, expr, lo)
	case hiNeeded:
		return fmt.Sprintf("(%s) %s > %s", cast, expr, hi)
	}
	return ""
}

// rangeOutside128 is rangeOutside for a ranged int128 (two 64-bit lanes in
// serialize.c, compared through serialize_int128_compare): a degenerate range
// is one value, and a half at the storage bound is vacuous and left out.
func (g *gen) rangeOutside128(f *ir.Field, expr string) string {
	if f.IntMin == nil || f.IntMax == nil {
		return ""
	}
	lo := g.int128Literal(f.IntMinExpr, f.IntMin)
	if f.IntMin.Cmp(f.IntMax) == 0 {
		return fmt.Sprintf("!serialize_int128_equal( %s, %s )", expr, lo)
	}
	hi := g.int128Literal(f.IntMaxExpr, f.IntMax)
	loNeeded, hiNeeded := true, true
	if slo, shi, ok := storageRange(f); ok {
		loNeeded = f.IntMin.Cmp(slo) > 0
		hiNeeded = f.IntMax.Cmp(shi) < 0
	}
	switch {
	case loNeeded && hiNeeded:
		return fmt.Sprintf("serialize_int128_compare( %s, %s ) < 0 || serialize_int128_compare( %s, %s ) > 0", expr, lo, expr, hi)
	case loNeeded:
		return fmt.Sprintf("serialize_int128_compare( %s, %s ) < 0", expr, lo)
	case hiNeeded:
		return fmt.Sprintf("serialize_int128_compare( %s, %s ) > 0", expr, hi)
	}
	return ""
}

// storageRange is the inclusive range the field's STORAGE type can hold. A
// declared bound at or past it makes that half of the guard vacuous.
func storageRange(f *ir.Field) (*big.Int, *big.Int, bool) {
	if f.Type.Kind != ir.TInt {
		return nil, nil, false
	}
	one := big.NewInt(1)
	if f.Type.Signed {
		hi := new(big.Int).Sub(new(big.Int).Lsh(one, uint(f.Type.Width-1)), one)
		lo := new(big.Int).Neg(new(big.Int).Lsh(one, uint(f.Type.Width-1)))
		return lo, hi, true
	}
	hi := new(big.Int).Sub(new(big.Int).Lsh(one, uint(f.Type.Width)), one)
	return big.NewInt(0), hi, true
}

func (g *gen) emitWriteBits(f *ir.Field, expr, ind string) {
	if f.Type.Width > 32 {
		// The >32 split from STANDARD.md: the low 32 bits as one group, then
		// the remainder. NOT serialize_write_uint64 -- that always spends a
		// full 64 bits, which is right only when the width IS 64. A bits(33)
		// field would otherwise cost 31 bits too many and shift every field
		// after it.
		g.pf("%s{\n%s    serialize_uint64_t bits_value = (serialize_uint64_t) %s;\n", ind, ind, expr)
		g.call(ind+"    ", "serialize_write_bits( stream, (serialize_uint32_t) ( bits_value & 0xFFFFFFFFu ), 32 )")
		g.call(ind+"    ", fmt.Sprintf("serialize_write_bits( stream, (serialize_uint32_t) ( bits_value >> 32 ), %d )", f.Type.Width-32))
		g.pf("%s}\n", ind)
		return
	}
	g.call(ind, fmt.Sprintf("serialize_write_bits( stream, (serialize_uint32_t) %s, %d )", expr, f.Type.Width))
}

// ---- read ----

func (g *gen) emitReadField(f *ir.Field, ind string) {
	switch {
	case f.Type.Kind == ir.TString:
		g.call(ind, fmt.Sprintf("serialize_read_int( stream, &value->%s_length, 0, %s )", f.Name, g.renderInt(f.Type.SizeExpr, big.NewInt(f.Type.Size))))
		g.call(ind, fmt.Sprintf("serialize_read_bytes( stream, (serialize_uint8_t *) value->%s, (int) value->%s_length )", f.Name, f.Name))
		g.pf("%sif ( !schema_utf8_valid_( (const uint8_t *) value->%s, value->%s_length ) )\n%s{\n", ind, f.Name, f.Name, ind)
		g.pf("%s    return serialize_read_fail( stream, SERIALIZE_REFUSAL_INVALID_UTF8 ); /* malformed UTF-8 is content the read refuses (SPEC §4.7) */\n%s}\n", ind, ind)
		// the interior-null rule is generated-code validation (SPEC §4.7);
		// the word-wise scan lives in schema_interior_null_ (SchemaRuntime.h)
		g.pf("%sif ( schema_interior_null_( (const uint8_t *) value->%s, value->%s_length ) )\n%s{\n", ind, f.Name, f.Name, ind)
		g.pf("%s    return serialize_read_fail( stream, SERIALIZE_REFUSAL_EMBEDDED_NUL ); /* an interior null is content the read refuses (SPEC §4.7) */\n%s}\n", ind, ind)
		// the terminator is not transmitted; the reader supplies it
		g.pf("%svalue->%s[value->%s_length] = 0;\n", ind, f.Name, f.Name)
	case f.Type.Kind == ir.TBytes:
		g.call(ind, fmt.Sprintf("serialize_read_int( stream, &value->%s_length, 0, %s )", f.Name, g.renderInt(f.Type.SizeExpr, big.NewInt(f.Type.Size))))
		g.call(ind, fmt.Sprintf("serialize_read_bytes( stream, value->%s, (int) value->%s_length )", f.Name, f.Name))
	case f.Array == ir.ArrayCounted:
		g.call(ind, fmt.Sprintf("serialize_read_int( stream, &value->%s_count, %d, %s )", f.Name, f.ArrayMin, g.renderInt(f.ArrayExpr, big.NewInt(f.ArrayBound))))
		g.pf("%s{\n%s    int32_t i;\n%s    for ( i = 0; i < value->%s_count; i++ )\n%s    {\n", ind, ind, ind, f.Name, ind)
		g.emitReadScalar(f, fmt.Sprintf("value->%s[i]", f.Name), ind+"        ")
		g.pf("%s    }\n%s}\n", ind, ind)
	case f.Array == ir.ArrayFixed && g.bulkBytes[f]:
		g.call(ind, fmt.Sprintf("serialize_read_bytes( stream, value->%s, %s ) /* byte-aligned [N]uint8 — bulk copy, wire-identical to the per-byte loop */", f.Name, g.renderInt(f.ArrayExpr, big.NewInt(f.ArrayBound))))
	case f.Array == ir.ArrayFixed:
		g.pf("%s{\n%s    int32_t i;\n%s    for ( i = 0; i < %s; i++ )\n%s    {\n", ind, ind, ind, g.renderInt(f.ArrayExpr, big.NewInt(f.ArrayBound)), ind)
		g.emitReadScalar(f, fmt.Sprintf("value->%s[i]", f.Name), ind+"        ")
		g.pf("%s    }\n%s}\n", ind, ind)
	default:
		g.emitReadScalar(f, "value->"+f.Name, ind)
	}
}

func (g *gen) emitReadScalar(f *ir.Field, expr, ind string) {
	switch f.Type.Kind {
	case ir.TBool:
		// serialize_read_bool takes int *; storage is bool
		g.pf("%s{\n%s    int bool_value = 0;\n", ind, ind)
		g.call(ind+"    ", "serialize_read_bool( stream, &bool_value )")
		g.pf("%s    %s = bool_value != 0;\n%s}\n", ind, expr, ind)
	case ir.TFloat32:
		if f.HasFloatRange {
			// read twin of the write-side fold: same generation-time
			// constants, and the headroom refusal stays inside the runtime
			// entry point where it always lived
			steps, wireBits := ir.CompressedFloatParams(f.FMin, f.FMax, f.Resolution)
			min32 := float32(f.FMin)
			delta := float32(f.FMax) - min32
			g.call(ind, fmt.Sprintf("serialize_read_compressed_float_precomputed( stream, &%s, %du, %d, %s, %s )",
				expr, steps, wireBits, formatFloat32(delta), formatFloat32(min32)))
			return
		}
		g.call(ind, fmt.Sprintf("serialize_read_float( stream, &%s )", expr))
	case ir.TFloat64:
		g.call(ind, fmt.Sprintf("serialize_read_double( stream, &%s )", expr))
	case ir.TFixed:
		g.emitReadFixed(f, expr, ind)
	case ir.TInt:
		if f.Type.Width == 128 {
			g.emitRead128(f, expr, ind)
			return
		}
		g.emitReadRangedInt(f, expr, ind)
	case ir.TBits:
		g.emitReadBits(f, expr, ind)
	case ir.TNamed:
		switch ref := f.Type.Ref.(type) {
		case *ir.Enum:
			bits := ir.BitsRequired(big.NewInt(0), big.NewInt(ref.Max))
			if bits == 0 {
				// degenerate range: the value is the range
				g.pf("%s%s = 0;\n", ind, expr)
				return
			}
			g.pf("%s{\n%s    serialize_uint32_t enum_value = 0;\n", ind, ind)
			g.call(ind+"    ", fmt.Sprintf("serialize_read_bits( stream, &enum_value, %d )", bits))
			if uint64(ref.Max) < uint64(1)<<uint(bits)-1 {
				g.pf("%s    if ( enum_value > %s_MAX )\n%s    {\n%s        return serialize_read_fail( stream, SERIALIZE_REFUSAL_VALUE_OUT_OF_RANGE ); /* not a wire-legal value */\n%s    }\n", ind, screaming(f.Type.Name), ind, ind, ind)
			}
			g.pf("%s    %s = (%s) enum_value;\n%s}\n", ind, expr, f.Type.Name, ind)
		case *ir.Flags:
			if ref.WireBits > 32 {
				wide := *f
				wide.Type.Width = ref.WireBits
				g.emitReadBits(&wide, expr, ind)
				break
			}
			g.pf("%s{\n%s    serialize_uint32_t flags_value = 0;\n", ind, ind)
			g.call(ind+"    ", fmt.Sprintf("serialize_read_bits( stream, &flags_value, %d )", ref.WireBits))
			g.pf("%s    %s = (%s) flags_value;\n%s}\n", ind, expr, f.Type.Name, ind)
		case *ir.Struct:
			g.call(ind, fmt.Sprintf("schema_read_%s_body_( stream, &%s )", snake(f.Type.Name), expr))
		case *ir.Union:
			g.call(ind, fmt.Sprintf("schema_read_%s_body_( stream, &%s )", snake(f.Type.Name), expr))
		default:
			g.unsupported("field %s references %s, whose kind has no C read emission", f.Name, f.Type.Name)
		}
	default:
		g.unsupported("field %s has type kind %v, which has no C read emission", f.Name, f.Type.Kind)
	}
}

func (g *gen) emitReadRangedInt(f *ir.Field, expr, ind string) {
	if !f.HasIntRange {
		if f.Type.Width == 64 {
			g.pf("%s{\n%s    serialize_uint64_t raw = 0;\n", ind, ind)
			g.call(ind+"    ", "serialize_read_uint64( stream, &raw )")
			g.pf("%s    %s = (%s) raw;\n%s}\n", ind, expr, g.storageType(f), ind)
			return
		}
		g.pf("%s{\n%s    serialize_uint32_t raw = 0;\n", ind, ind)
		g.call(ind+"    ", fmt.Sprintf("serialize_read_bits( stream, &raw, %d )", f.Type.Width))
		g.pf("%s    %s = (%s) raw;\n%s}\n", ind, expr, g.storageType(f), ind)
		return
	}

	bits := ir.BitsRequired(f.IntMin, f.IntMax)
	if bits == 0 {
		g.pf("%s%s = (%s) %s;\n", ind, expr, g.storageType(f), paren(g.renderInt(f.IntMinExpr, f.IntMin)))
		return
	}
	span := new(big.Int).Sub(f.IntMax, f.IntMin)
	g.pf("%s{\n%s    serialize_uint64_t offset_value = 0;\n", ind, ind)
	if bits <= 32 {
		g.pf("%s    serialize_uint32_t raw = 0;\n", ind)
		g.call(ind+"    ", fmt.Sprintf("serialize_read_bits( stream, &raw, %d )", bits))
		g.pf("%s    offset_value = raw;\n", ind)
	} else {
		g.pf("%s    serialize_uint32_t lo = 0;\n%s    serialize_uint32_t hi = 0;\n", ind, ind)
		g.call(ind+"    ", "serialize_read_bits( stream, &lo, 32 )")
		g.call(ind+"    ", fmt.Sprintf("serialize_read_bits( stream, &hi, %d )", bits-32))
		g.pf("%s    offset_value = (serialize_uint64_t) lo | ( ( (serialize_uint64_t) hi ) << 32 );\n", ind)
	}
	// A successful read bounds the offset to its encoded width. Reject encodings
	// only when the declared span leaves headroom in that encoded width.
	// The refusal latches the stream (serialize_read_fail), so the documented
	// "check once at the end" holds for a value refused here as it does for a
	// buffer that ran out.
	maxOffset := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(bits)), big.NewInt(1))
	if span.Cmp(maxOffset) < 0 {
		g.pf("%s    if ( offset_value > %s )\n%s    {\n%s        return serialize_read_fail( stream, SERIALIZE_REFUSAL_VALUE_OUT_OF_RANGE );\n%s    }\n", ind, g.spanBound(f, span), ind, ind, ind)
	}
	if f.IntMin.Sign() == 0 {
		g.pf("%s    %s = (%s) offset_value;\n%s}\n", ind, expr, g.storageType(f), ind)
	} else {
		g.pf("%s    %s = (%s) ( offset_value + (serialize_uint64_t) %s );\n%s}\n", ind, expr, g.storageType(f), paren(g.renderInt(f.IntMinExpr, f.IntMin)), ind)
	}
}

// spanBound renders the largest legal wire offset, max - min, for the read
// side's refusal. It is spelled from the SAME symbolic bounds the write side
// asserts against (MAX_OBJECTS - 1, -MAX_POSITION_UNITS), so the two halves
// read as one declaration; the difference is taken in unsigned 64-bit
// arithmetic, which cannot overflow because the span is in [0, 2^64). A
// bound with no legal symbolic spelling folds, and when both fold the span is
// the one literal it always was.
func (g *gen) spanBound(f *ir.Field, span *big.Int) string {
	hiSym, loSym := g.symbolic(f.IntMaxExpr), g.symbolic(f.IntMinExpr)
	if !hiSym && !loSym {
		return span.String() + "ULL"
	}
	hi := "(serialize_uint64_t) " + paren(g.renderInt(f.IntMaxExpr, f.IntMax))
	if f.IntMin.Sign() == 0 {
		return hi
	}
	return hi + " - (serialize_uint64_t) " + paren(g.renderInt(f.IntMinExpr, f.IntMin))
}

// paren wraps s in one pair of parentheses unless it already is a single
// parenthesized group or a bare identifier or literal, so a folded
// ( -9223372036854775807LL - 1 ) or a #define's own (( … )) never doubles.
func paren(s string) string {
	if wrapped(s) {
		return s
	}
	bare := true
	for _, r := range s {
		if r != '_' && (r < '0' || r > '9') && (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') {
			bare = false
			break
		}
	}
	if bare {
		return s
	}
	return "( " + s + " )"
}

// wrapped reports whether s is ONE parenthesized group: its first '(' closes
// at its last byte. "(a) - (b)" starts and ends with parentheses and is not.
func wrapped(s string) bool {
	if len(s) < 2 || s[0] != '(' || s[len(s)-1] != ')' {
		return false
	}
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 && i != len(s)-1 {
				return false
			}
		}
	}
	return depth == 0
}

func (g *gen) emitReadBits(f *ir.Field, expr, ind string) {
	if f.Type.Width > 32 {
		g.pf("%s{\n%s    serialize_uint32_t lo = 0;\n%s    serialize_uint32_t hi = 0;\n", ind, ind, ind)
		g.call(ind+"    ", "serialize_read_bits( stream, &lo, 32 )")
		g.call(ind+"    ", fmt.Sprintf("serialize_read_bits( stream, &hi, %d )", f.Type.Width-32))
		g.pf("%s    %s = (%s) ( (serialize_uint64_t) lo | ( ( (serialize_uint64_t) hi ) << 32 ) );\n%s}\n",
			ind, expr, g.storageType(f), ind)
		return
	}
	g.pf("%s{\n%s    serialize_uint32_t raw = 0;\n", ind, ind)
	g.call(ind+"    ", fmt.Sprintf("serialize_read_bits( stream, &raw, %d )", f.Type.Width))
	g.pf("%s    %s = (%s) raw;\n%s}\n", ind, expr, g.storageType(f), ind)
}

// ---- fixed point ----

// fixedCall picks the runtime entry point for a Q format's storage width.
// serialize.c offers 32/64/128 only, and the language admits I+F in
// {8,16,32,64,128}. Widths 8 and 16 ride the 32-bit call: serialize.c ignores
// integer_bits entirely and derives the span from (min << fraction_bits), so
// the widened call produces IDENTICAL bytes. The narrowing is storage-side.
func fixedCall(width int) (string, string) {
	switch {
	case width <= 32:
		return "32", "serialize_int32_t"
	case width <= 64:
		return "64", "serialize_int64_t"
	default:
		return "128", "serialize_int128_t"
	}
}

func (g *gen) emitWriteFixed(f *ir.Field, expr, ind string) {
	suffix, temp := fixedCall(f.Type.Width)
	lo, hi := f.IntMin, f.IntMax
	if lo == nil || hi == nil {
		g.unsupported("fixed field %s has no resolved whole-unit bounds", f.Name)
		return
	}
	if lo.Cmp(hi) == 0 {
		// degenerate range: ZERO bits — the §5 misuse assert and no wire call
		// at all, so no runtime degenerate support is needed (SPEC §4.6,
		// decided deliberately). The one legal raw is min << F, compared in
		// the storage's own signedness (a wide ufixed raw can live above
		// INT64_MAX). The C++ backend asserts the same equality.
		rawMin := new(big.Int).Lsh(lo, uint(f.Type.FracBits))
		switch {
		case f.Type.Width == 128 && f.Type.Signed:
			g.pf("%sserialize_assert( serialize_int128_equal( %s, %s ) );\n",
				ind, expr, g.int128Literal(nil, rawMin))
		case f.Type.Width == 128:
			g.pf("%sserialize_assert( serialize_uint128_equal( %s, %s ) );\n",
				ind, expr, uint128Literal(rawMin))
		case f.Type.Signed:
			g.pf("%sserialize_assert( (serialize_int64_t) %s == %s );\n",
				ind, expr, intLit(rawMin, "LL"))
		default:
			g.pf("%sserialize_assert( (serialize_uint64_t) %s == %s );\n",
				ind, expr, intLit(rawMin, "ULL"))
		}
		return
	}
	if !f.Type.Signed {
		g.emitWriteUfixed(f, expr, ind)
		return
	}
	// through a temp so a narrower storage member widens to the call's type
	g.pf("%s{\n%s    %s fixed_value = %s;\n", ind, ind, temp, expr)
	g.call(ind+"    ", fmt.Sprintf("serialize_write_fixed%s( stream, fixed_value, %d, %d, %s, %s )",
		suffix, f.Type.IntBits, f.Type.FracBits, g.renderIntSuffixed(f.IntMinExpr, lo, "LL"), g.renderIntSuffixed(f.IntMaxExpr, hi, "LL")))
	g.pf("%s}\n", ind)
}

// emitWriteUfixed routes an unsigned fixed write. The C runtime's fixed
// entries take SIGNED values and sign-extend them into the shared unsigned
// 128-bit core, and validate that the whole-unit bounds fit the signed Q I.F
// declaration: storage of 32 bits or fewer zero-extends through the fixed64
// entry's int64 value with IntBits + 1, and 64-bit storage zero-extends into
// the fixed128 entry's low lane with IntBits + 1. For 128-bit storage,
// IntBits < 64 has no spare 129th sign bit, so it translates the whole-unit
// bounds by -2^(I-1) and toggles the high lane's sign bit
// (hi ^ 0x8000000000000000ULL), while IntBits >= 64 bit-casts lane for lane
// with unchanged bounds. The wire sees only the raw span and offset, so the
// entry width and sign-bit translation never move a byte.
func (g *gen) emitWriteUfixed(f *ir.Field, expr, ind string) {
	lo := g.renderIntSuffixed(f.IntMinExpr, f.IntMin, "LL")
	hi := g.renderIntSuffixed(f.IntMaxExpr, f.IntMax, "LL")
	switch {
	case f.Type.Width <= 32:
		g.pf("%s{\n%s    serialize_int64_t fixed_value = (serialize_int64_t) %s;\n", ind, ind, expr)
		g.call(ind+"    ", fmt.Sprintf("serialize_write_fixed64( stream, fixed_value, %d, %d, %s, %s )",
			f.Type.IntBits+1, f.Type.FracBits, lo, hi))
		g.pf("%s}\n", ind)
	case f.Type.Width == 64:
		g.pf("%s{\n%s    serialize_int128_t fixed_value = serialize_int128_make( 0, %s );\n", ind, ind, expr)
		g.call(ind+"    ", fmt.Sprintf("serialize_write_fixed128( stream, fixed_value, %d, %d, %s, %s )",
			f.Type.IntBits+1, f.Type.FracBits, lo, hi))
		g.pf("%s}\n", ind)
	case f.Type.IntBits < 64:
		bias := new(big.Int).Lsh(big.NewInt(1), uint(f.Type.IntBits-1))
		loBiased := intLit(new(big.Int).Sub(f.IntMin, bias), "LL")
		hiBiased := intLit(new(big.Int).Sub(f.IntMax, bias), "LL")
		g.pf("%s{\n%s    serialize_int128_t fixed_value = serialize_int128_make( %s.hi ^ 0x8000000000000000ULL, %s.lo );\n", ind, ind, expr, expr)
		g.call(ind+"    ", fmt.Sprintf("serialize_write_fixed128( stream, fixed_value, %d, %d, %s, %s )",
			f.Type.IntBits, f.Type.FracBits, loBiased, hiBiased))
		g.pf("%s}\n", ind)
	default:
		g.pf("%s{\n%s    serialize_int128_t fixed_value = serialize_int128_make( %s.hi, %s.lo );\n", ind, ind, expr, expr)
		g.call(ind+"    ", fmt.Sprintf("serialize_write_fixed128( stream, fixed_value, %d, %d, %s, %s )",
			f.Type.IntBits, f.Type.FracBits, lo, hi))
		g.pf("%s}\n", ind)
	}
}

func (g *gen) emitReadFixed(f *ir.Field, expr, ind string) {
	suffix, temp := fixedCall(f.Type.Width)
	lo, hi := f.IntMin, f.IntMax
	if lo == nil || hi == nil {
		g.unsupported("fixed field %s has no resolved whole-unit bounds", f.Name)
		return
	}
	if lo.Cmp(hi) == 0 {
		// degenerate range: zero bits — the value is the range, raw
		// min << F, materialized with no wire call (SPEC §4.6), in the
		// storage's own signedness
		rawMin := new(big.Int).Lsh(lo, uint(f.Type.FracBits))
		switch {
		case f.Type.Width == 128 && f.Type.Signed:
			g.pf("%s%s = %s;\n", ind, expr, g.int128Literal(nil, rawMin))
		case f.Type.Width == 128:
			g.pf("%s%s = %s;\n", ind, expr, uint128Literal(rawMin))
		case f.Type.Signed:
			g.pf("%s%s = (%s) %s;\n", ind, expr, g.storageType(f), intLit(rawMin, "LL"))
		default:
			g.pf("%s%s = (%s) %s;\n", ind, expr, g.storageType(f), intLit(rawMin, "ULL"))
		}
		return
	}
	if !f.Type.Signed {
		g.emitReadUfixed(f, expr, ind)
		return
	}
	// The temp is REQUIRED on read even where the write could cast inline:
	// &value->small is int16_t* and the call wants serialize_int32_t*.
	g.pf("%s{\n%s    %s fixed_value;\n", ind, ind, temp)
	if f.Type.Width == 128 {
		g.pf("%s    fixed_value = serialize_int128_make( 0, 0 );\n", ind)
	} else {
		g.pf("%s    fixed_value = 0;\n", ind)
	}
	g.call(ind+"    ", fmt.Sprintf("serialize_read_fixed%s( stream, &fixed_value, %d, %d, %s, %s )",
		suffix, f.Type.IntBits, f.Type.FracBits, g.renderIntSuffixed(f.IntMinExpr, lo, "LL"), g.renderIntSuffixed(f.IntMaxExpr, hi, "LL")))
	if f.Type.Width == 128 {
		g.pf("%s    %s = fixed_value;\n%s}\n", ind, expr, ind)
		return
	}
	g.pf("%s    %s = (%s) fixed_value;\n%s}\n", ind, expr, g.storageType(f), ind)
}

// emitReadUfixed is emitWriteUfixed's read twin: the same per-width entry
// routing, with the raw recovered from the entry's signed carrier by the
// inverse bit-exact conversion. A decoded raw is inside the raw bounds or
// the read already failed, so every narrowing below is lossless.
func (g *gen) emitReadUfixed(f *ir.Field, expr, ind string) {
	lo := g.renderIntSuffixed(f.IntMinExpr, f.IntMin, "LL")
	hi := g.renderIntSuffixed(f.IntMaxExpr, f.IntMax, "LL")
	switch {
	case f.Type.Width <= 32:
		g.pf("%s{\n%s    serialize_int64_t fixed_value = 0;\n", ind, ind)
		g.call(ind+"    ", fmt.Sprintf("serialize_read_fixed64( stream, &fixed_value, %d, %d, %s, %s )",
			f.Type.IntBits+1, f.Type.FracBits, lo, hi))
		g.pf("%s    %s = (%s) fixed_value;\n%s}\n", ind, expr, g.storageType(f), ind)
	case f.Type.Width == 64:
		g.pf("%s{\n%s    serialize_int128_t fixed_value = serialize_int128_make( 0, 0 );\n", ind, ind)
		g.call(ind+"    ", fmt.Sprintf("serialize_read_fixed128( stream, &fixed_value, %d, %d, %s, %s )",
			f.Type.IntBits+1, f.Type.FracBits, lo, hi))
		g.pf("%s    %s = fixed_value.lo;\n%s}\n", ind, expr, ind)
	case f.Type.IntBits < 64:
		bias := new(big.Int).Lsh(big.NewInt(1), uint(f.Type.IntBits-1))
		loBiased := intLit(new(big.Int).Sub(f.IntMin, bias), "LL")
		hiBiased := intLit(new(big.Int).Sub(f.IntMax, bias), "LL")
		g.pf("%s{\n%s    serialize_int128_t fixed_value = serialize_int128_make( 0, 0 );\n", ind, ind)
		g.call(ind+"    ", fmt.Sprintf("serialize_read_fixed128( stream, &fixed_value, %d, %d, %s, %s )",
			f.Type.IntBits, f.Type.FracBits, loBiased, hiBiased))
		g.pf("%s    %s = serialize_uint128_make( fixed_value.hi ^ 0x8000000000000000ULL, fixed_value.lo );\n%s}\n", ind, expr, ind)
	default:
		g.pf("%s{\n%s    serialize_int128_t fixed_value = serialize_int128_make( 0, 0 );\n", ind, ind)
		g.call(ind+"    ", fmt.Sprintf("serialize_read_fixed128( stream, &fixed_value, %d, %d, %s, %s )",
			f.Type.IntBits, f.Type.FracBits, lo, hi))
		g.pf("%s    %s = serialize_uint128_make( fixed_value.hi, fixed_value.lo );\n%s}\n", ind, expr, ind)
	}
}

// ---- 128-bit integers ----

func (g *gen) emitWrite128(f *ir.Field, expr, ind string) {
	if !f.Type.Signed {
		// uint128 is NOT ranged: always 128 bits, low half first
		g.call(ind, fmt.Sprintf("serialize_write_uint128( stream, %s )", expr))
		return
	}
	if f.IntMin == nil || f.IntMax == nil {
		g.unsupported("int128 field %s has no resolved range — int128 is always ranged (SPEC §4.3)", f.Name)
		return
	}
	if g.refuseBounds && !g.prechecked[f] {
		// --c-bounds refuse: serialize_write_int128's own range check is a
		// serialize_assert, so the refusal is emitted here, in every build
		if cond := g.rangeOutside128(f, expr); cond != "" {
			g.pf("%sif ( %s )\n%s{\n%s    return serialize_write_fail( stream );\n%s}\n", ind, cond, ind, ind, ind)
		}
	}
	if f.IntMin.Cmp(f.IntMax) == 0 {
		if g.refuseBounds {
			return // degenerate range: zero bits, refused above or at the top
		}
		// degenerate range: ZERO bits — the §5 misuse assert only, the same
		// guard the C++ backend folds in (SPEC §4.6)
		g.pf("%sserialize_assert( serialize_int128_equal( %s, %s ) );\n",
			ind, expr, g.int128Literal(f.IntMinExpr, f.IntMin))
		return
	}
	g.call(ind, fmt.Sprintf("serialize_write_int128( stream, %s, %s, %s )",
		expr, g.int128Literal(f.IntMinExpr, f.IntMin), g.int128Literal(f.IntMaxExpr, f.IntMax)))
}

func (g *gen) emitRead128(f *ir.Field, expr, ind string) {
	if !f.Type.Signed {
		g.call(ind, fmt.Sprintf("serialize_read_uint128( stream, &%s )", expr))
		return
	}
	if f.IntMin == nil || f.IntMax == nil {
		g.unsupported("int128 field %s has no resolved range", f.Name)
		return
	}
	if f.IntMin.Cmp(f.IntMax) == 0 {
		// degenerate range: zero bits — materialize (SPEC §4.6)
		g.pf("%s%s = %s;\n", ind, expr, g.int128Literal(f.IntMinExpr, f.IntMin))
		return
	}
	g.call(ind, fmt.Sprintf("serialize_read_int128( stream, &%s, %s, %s )",
		expr, g.int128Literal(f.IntMinExpr, f.IntMin), g.int128Literal(f.IntMaxExpr, f.IntMax)))
}

// int128Literal renders a big.Int as a serialize_int128_t. C has no 128-bit
// literal, so a bound wider than 64 bits is built from its two lanes; a
// value that fits int64 rides from_int64, symbolically where safe (nil e:
// the value is derived, never symbolic).
func (g *gen) int128Literal(e ir.Expr, v *big.Int) string {
	if v.IsInt64() {
		return fmt.Sprintf("serialize_int128_from_int64( %s )", g.renderIntSuffixed(e, v, "LL"))
	}
	// two's complement lanes of the 128-bit value
	mod := new(big.Int).Lsh(big.NewInt(1), 128)
	u := new(big.Int).Mod(v, mod)
	lo := new(big.Int).And(u, new(big.Int).SetUint64(^uint64(0)))
	hi := new(big.Int).Rsh(u, 64)
	return fmt.Sprintf("serialize_int128_make( %sULL, %sULL )", hi.String(), lo.String())
}
