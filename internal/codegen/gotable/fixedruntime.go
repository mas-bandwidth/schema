package gotable

// tableFixedRuntime is the FIXED FORM's package-scoped runtime
// (docs/SPEC-TABLES.md §3.4): the plan entry, the plan builder, the ONE read
// loop, the layout reader and the plan compiler. Emitted into the unit's home
// Table.go, once.
//
// THE WORD IS LAYOUT, not block (Glenn 2026-09-09 20:17Z). The form byte
// versions the file; there is no version byte inside the layout. A layout
// whose bytes are not a layout is layout_malformed. An unknown kind is refused
// (Glenn, same sitting).
//
// FILE HEADER pinned to the C++ reference (docs/SPEC-TABLES.md §3 THE FIRST BYTE):
// form byte 3 at 0, seven reserved zeros, layout hash at 8, body at 16, then
// the layout behind its u32 length, then the records. The child's 5-byte
// header was the older tree; cc6e5953 writes this one.
func tableFixedRuntimeForFloat(anyFloat bool) string {
	return `
const TableFixedForm uint8 = 3
const TableFixedHeaderBytes = 16
const TableFixedHashAt = 8

// THE FIXED LOAD'S REFUSAL NAMES ARE THE ONE ENUM (docs/SPEC-TABLES.md
// §6.5, §21.3): every fixed-form refusal is a TableRefuseReason member, and
// the emitted <T>FixedLoad writes its snake_case name into report.Reason. The
// fixed form keeps no vocabulary of its own.
//
// TableRefuseLayoutUnknown is the Reason of a file whose header hash no entry
// of this build's lineage holds (docs/SPEC-TABLES.md §21.3, algorithm §5.3
// step 5). It says what the reader knows and not which way the file lies: a
// newer writer's layout, an older one nobody locked and a damaged hash byte
// read the same.
//
// TableRefuseLayoutNewer ("ship the reader") is RESERVED (SPEC-TABLES §21.3)
// for a hash the lock lineage proves newer, which nothing on the wire or in the
// lock does today, so no Go fixed load answers it.

const (
	tableFixedCopy uint8 = iota
	tableFixedCount
	tableFixedText
	tableFixedOrdinal
	tableFixedWiden
	tableFixedConst
	tableFixedWidenF
	tableFixedBool
	tableFixedTag
	tableFixedSlack
)

const (
	tableFixedTextUTF8 uint8 = 1
	tableFixedTextBytes uint8 = 3
)

// tableFixedPresent marks a bool entry as an optional's PRESENT byte (its
// Meta); its Aux is the source bytes of the payload behind it. A count entry's
// Aux is the source bytes of one element. The pre-scan reads both to know
// dead bytes that must be zero (fixed-dead-bytes-are-zero; docs/SPEC-TABLES.md §3.4).
const tableFixedPresent uint8 = 1

const tableFixedNoGuard uint32 = 0xFFFFFFFF
const tableFixedEntryBytes int32 = 17

// THE LAYOUT'S OWN BOUNDS (docs/FIXED-FORM-ALGORITHM.md §1.1). The header is
// the u32 entry count and nothing else. 65536 is the form's record body bound,
// which a DECLARED fixed table is held to at compile time and an untrusted
// endpoint's layout is held to here, so the two sides agree by construction. The
// depth is a bound on THIS READER'S WALK and not on the wire: the reference
// states 64 and every leg states the same number.
const tableFixedLayoutHeaderBytes int32 = 4
const tableFixedRecordMaxBytes uint32 = 65536
const tableFixedMaxDepth int32 = 64

// Arg is the guard's arm ordinal: tableFixedRun compares src[Guard] against
// it. Meta is a text entry's flavour (tableFixedTextUTF8/Wide/Bytes). They
// shared one lane until reference-fix 12; compiling a string under a union
// arm overwrote the guard with the flavour and the read skipped the string.
// tableFixedEntryBytes is the FILE layout entry (id+kind+size+children),
// not this in-memory plan row — Meta does not ride the wire.
// ArgW IS THE GUARD'S WIDTH IN BYTES (§5.2 THE GUARD'S WIDTH): a union tag is
// one, two, four or eight bytes, clamped 1..8, and 0 reads as 1. The guard is
// tested at that FULL width and never at its first byte — a foreign two-byte
// tag 0x0101 is not arm 1. Arg is the arm ordinal and carries NO BYTE LANE
// (§5.8 row 5): a 256-arm union's ordinal does not fit a byte.
type TableFixedEntry struct {
	Src, Dst, Size, Aux, Guard, Min uint32
	// Arg IS THE GUARD'S ORDINAL AT FULL WIDTH (docs/FIXED-FORM-ALGORITHM.md
	// §4.1: arg : u64, "no byte lane anywhere"): a union past 255 arms or an
	// enum past 65535 variants holds its ordinal whole in this lane, and the
	// compare is made against the 64-bit tag load, never a truncation of it.
	Arg uint64
	// Guard2 / Arg2 / ArgW2 ARE THE OUTER TAG AN ARM INSIDE AN ARM ALSO ANSWERS
	// TO (docs/FIXED-FORM-ALGORITHM.md §4.1): the entry runs only when BOTH tags
	// hold their ordinal. ArgW2 of zero is "no outer tag", so a plan that never
	// nests a union leaves the lane unset and the read is unchanged.
	Guard2 uint32
	Arg2   uint64
	// GuardIndex / GuardCount ARE THE GUARD CHAIN (docs/FIXED-FORM-ALGORITHM.md
	// §4.1): offset+count into a pool of (guard, arg, argw) links, OUTERMOST
	// FIRST. GuardIndex is a BYTE OFFSET from the plan's own base, where the pool
	// is laid behind the entries the way the ordinal remap tables are, so the
	// plan stays one slice and the read loop one signature. Every guarded entry
	// carries its whole chain; the two lanes above stay its innermost two, the
	// special case, so the loop walks the pool only for a chain past two. The
	// only bound on a chain is the layout's 64 (tableFixedMaxDepth).
	GuardIndex, GuardCount uint32
	Op, ArgW, DstSize, Sign, Meta, ArgW2 uint8
}

// TableFixedGuardLink is ONE LINK of a guard chain (docs/FIXED-FORM-ALGORITHM.md
// §4.1): the offset of the tag it reads, the ordinal the tag must hold, and the
// width it is compared at. A chain is a CONJUNCTION — every link must hold.
type TableFixedGuardLink struct {
	Guard uint32
	Arg   uint64
	ArgW  uint8
}

// guardLink is link j of e's chain, read out of the pool laid behind the plan's
// entries (§4.1: offset+count into the pool). A method, so the unit's package
// scope gains no name a schema could collide with.
func (e TableFixedEntry) guardLink(plan []TableFixedEntry, j uint32) TableFixedGuardLink {
	at := uintptr(e.GuardIndex) + uintptr(j)*unsafe.Sizeof(TableFixedGuardLink{})
	return *(*TableFixedGuardLink)(unsafe.Add(unsafe.Pointer(&plan[0]), at))
}

// chainHolds is whether every link of a chain PAST TWO holds: an arm inside an
// arm inside an arm answers to EVERY enclosing tag, the outermost first
// (docs/FIXED-FORM-ALGORITHM.md §4.1). A chain of one or two is the two-lane
// special case, already tested on Guard and Guard2.
func (p TableFixedEntry) chainHolds(plan []TableFixedEntry, src []byte) bool {
	if p.GuardCount <= 2 {
		return true
	}
	for j := range p.GuardCount {
		l := p.guardLink(plan, j)
		if tableFixedTagAt(src, l.Guard, l.ArgW) != l.Arg {
			return false
		}
	}
	return true
}

type TableFixedDst struct {
	Dst, Stride, Aux, Min uint32
	Counted, Arg, Meta uint8
}

type tableFixedPlan struct {
	Entries []TableFixedEntry
	Count int32
	// Split is the number of UNGUARDED entries (docs/FIXED-FORM-ALGORITHM.md
	// §4.1): the index the guarded half starts at, stated by the plan itself.
	Split int32
}

func tableFixedWidens(from, to uint8) bool {
	if from >= 6 && from <= 9 && to >= 6 && to <= 9 {
		return to > from
	}
	if from >= 2 && from <= 5 && to >= 2 && to <= 5 {
		return to > from
	}
	// THE FIXED-POINT RUNGS, signed 20..24 and unsigned 25..29: a fixed(I,F)
	// into a wider I at equal F is a LADDER widen and not a kind that moved
	// (docs/FIXED-FORM-ALGORITHM.md §1, §5.1).
	if from >= 20 && from <= 24 && to >= 20 && to <= 24 {
		return to > from
	}
	if from >= 25 && from <= 29 && to >= 25 && to <= 29 {
		return to > from
	}
	return from == 10 && to == 11
}

// A WIDEN'S SIGN IS THE LADDER'S: the source sign-extends when the WRITER's
// kind is signed — i8..i64 and a SIGNED fixed(I,F), 20..24 — and zero-extends
// otherwise (§5.2).
func tableFixedSignedKind(kind uint8) bool {
	return (kind >= 2 && kind <= 5) || (kind >= 20 && kind <= 24)
}

// THE CLOSED KIND SET (docs/FIXED-FORM-ALGORITHM.md §1): §3's own kinds 1..30,
// the no-payload variant 32, and the ONE kind this form's layout adds, the
// optional wrapper 35. 0 is no kind at all, 31 is held by name and never
// written (R17), 33 is retired and 34 is reserved: none of the four is a kind
// a declaration spells, so none is ever an entry's kind. A KIND OUTSIDE THIS SET IS A REFUSAL, not a
// leaf to step over — the form byte versions the kinds behind it, so a kind
// this build does not know names a FORM this reader never saw.
func tableFixedKindKnown(kind uint8) bool {
	if kind >= 1 && kind <= 30 {
		return true
	}
	return kind == 32 || kind == 35
}

// tableFixedOrdinalWidth is the widths an ordinal — an enum's, a union tag's —
// is stored at.
func tableFixedOrdinalWidth(n uint32) bool { return n == 1 || n == 2 || n == 4 || n == 8 }

// tableFixedLeafSize answers whether a kind is a LEAF and, if it is, whether
// the size it states is one its kind admits (§1.2). Kind and size fix each
// other on this wire with ONE exception, stated here rather than left to be
// found: a bits(N) field rides at its DECLARED STORAGE WIDTH — four bytes for
// N <= 32 and eight above — under the unsigned integer kind its BIT COUNT
// picks, so kinds 6 and 7 admit 4 as well as their own width.
func tableFixedLeafSize(kind uint8, size uint32) (admitted, leaf bool) {
	leaf = true
	switch kind {
	case 1, 2: // bool, i8
		return size == 1, leaf
	case 3: // i16
		return size == 2, leaf
	case 4: // i32
		return size == 4, leaf
	case 5: // i64
		return size == 8, leaf
	case 6: // u8, and bits( 1 .. 8 )
		return size == 1 || size == 4, leaf
	case 7: // u16, and bits( 9 .. 16 )
		return size == 2 || size == 4, leaf
	case 8: // u32, and bits( 17 .. 32 )
		return size == 4, leaf
	case 9: // u64, flags, and bits( 33 .. 64 )
		return size == 8, leaf
	case 10: // f32
		return size == 4, leaf
	case 11: // f64
		return size == 8, leaf
	case 17: // a pointer index, which no fixed table carries
		return size == 4, leaf
	case 18, 19: // i128, u128
		return size == 16, leaf
	case 20, 25: // fixed8, ufixed8
		return size == 1, leaf
	case 21, 26:
		return size == 2, leaf
	case 22, 27:
		return size == 4, leaf
	case 23, 28:
		return size == 8, leaf
	case 24, 29:
		return size == 16, leaf
	case 32: // a variant, and an arm that holds nothing
		return size == 0, leaf
	}
	return true, false
}

// tableFixedRuns is whether an op advances src and dst together one byte at a
// time, which is the whole of what lets two adjacent entries become one.
func tableFixedRuns(op uint8) bool { return op == tableFixedCopy || op == tableFixedBool }

// THE GUARD'S WIDTH, clamped (§5.2): 0 reads as 1, and nothing above 8 is a
// width an ordinal is stored at.
func tableFixedArgWidth(w uint8) uint32 {
	if w == 0 {
		return 1
	}
	if w > 8 {
		return 8
	}
	return uint32(w)
}

// tableFixedTagAt loads the guard WHOLE, little-endian, at its own width. A
// one-byte compare fires arm 1 on a foreign 0x0101; this is the compare.
func tableFixedTagAt(src []byte, at uint32, w uint8) uint64 {
	n := tableFixedArgWidth(w)
	var v uint64
	for k := range n {
		v |= uint64(src[at+k]) << (8 * k)
	}
	return v
}

// THE PLAN IS PARTITIONED (docs/FIXED-FORM-ALGORITHM.md §4.1, §4.4, §5.9
// item 42): every UNGUARDED entry first, then every guarded one, and the
// split — the NUMBER OF UNGUARDED ENTRIES, the index the second half starts
// at, not a count of guarded ones — is a property of that order. The emitter
// lays entries down in field order, so a field past a union would land an
// unguarded entry behind a guarded one; the builders repair that here, each
// in its own half, and never coalesce across the split. The run loop still
// tests the guard per entry, which item 42 allows outright: what a leg may
// not do is skip the partition. tableFixedPartition stable-partitions the
// built entries in place and returns the split; a plan with no guarded entry
// has its split at the END, not at zero.
func tableFixedPartition(plan []TableFixedEntry, n int32) int32 {
	split := int32(0)
	for i := range n {
		if plan[i].Guard == tableFixedNoGuard {
			e := plan[i]
			copy(plan[split+1:i+1], plan[split:i])
			plan[split] = e
			split++
		}
	}
	return split
}

// tableFixedBuildPlan runs the emitted leaf walk and lays THE GUARD CHAIN
// (docs/FIXED-FORM-ALGORITHM.md §4.1). The walk records each entry's links
// INNERMOST FIRST, because an inner union stamps before the outer one that
// holds it; here they are turned OUTERMOST FIRST, the innermost two are laid on
// the Guard and Guard2 lanes (the two-lane special case), and the whole chain is
// laid ONCE into a pool behind the entries, deduped by content, so an entry
// carries offset+count into it. Two entries under one chain share one slice of
// the pool, so the coalescer compares GuardIndex and GuardCount alone.
func tableFixedBuildPlan(emit func([]TableFixedEntry, [][]TableFixedGuardLink, uint32, uint32) int, n int) tableFixedPlan {
	scratch := make([]TableFixedEntry, n)
	links := make([][]TableFixedGuardLink, n)
	written := emit(scratch, links, 0, 0)
	var pool []TableFixedGuardLink
	index := map[string]uint32{}
	for i := range written {
		chain := links[i]
		k := len(chain)
		if k == 0 {
			continue
		}
		for a, b := 0, k-1; a < b; a, b = a+1, b-1 {
			chain[a], chain[b] = chain[b], chain[a]
		}
		e := &scratch[i]
		e.Guard, e.Arg, e.ArgW = chain[k-1].Guard, chain[k-1].Arg, chain[k-1].ArgW
		if k >= 2 {
			e.Guard2, e.Arg2, e.ArgW2 = chain[k-2].Guard, chain[k-2].Arg, chain[k-2].ArgW
		}
		kb := make([]byte, 0, k*13)
		for _, l := range chain {
			kb = binary.LittleEndian.AppendUint32(kb, l.Guard)
			kb = binary.LittleEndian.AppendUint64(kb, l.Arg)
			kb = append(kb, l.ArgW)
		}
		key := string(kb)
		at, ok := index[key]
		if !ok {
			at = uint32(len(pool))
			index[key] = at
			pool = append(pool, chain...)
		}
		e.GuardIndex = at
		e.GuardCount = uint32(k)
	}
	// THE POOL RIDES BEHIND THE ENTRIES, in the plan's own allocation, and
	// GuardIndex becomes its byte offset from the plan's base.
	entryBytes := int(unsafe.Sizeof(TableFixedEntry{}))
	linkBytes := int(unsafe.Sizeof(TableFixedGuardLink{}))
	raw := make([]TableFixedEntry, n+(len(pool)*linkBytes+entryBytes-1)/entryBytes)
	copy(raw, scratch[:written])
	if len(pool) > 0 {
		base := uintptr(n * entryBytes)
		copy(unsafe.Slice((*TableFixedGuardLink)(unsafe.Add(unsafe.Pointer(&raw[0]), base)), len(pool)), pool)
		for i := range written {
			if raw[i].GuardCount != 0 {
				raw[i].GuardIndex = uint32(base) + raw[i].GuardIndex*uint32(linkBytes)
			}
		}
	}
	// A RUN COALESCES ONLY WITHIN ONE LANE WIDTH: the read lands each
	// scalar little-endian-to-native at its own width, so a merged run must
	// still know the width of the scalars it carries. Byte-wide entries
	// carry lane one; a wider copy carries its own size. A merged run
	// stamps its lane on DstSize (no copy entry of its own uses that lane);
	// an unmerged copy keeps DstSize zero and the read takes its size.
	laneOf := func(e TableFixedEntry) uint32 {
		if e.Op == tableFixedBool || e.Size <= 1 {
			return 1
		}
		return e.Size
	}
	lanes := make([]uint32, written)
	plain := make([]bool, written)
	out := 0
	for i := range written {
		if out > 0 && raw[out-1].Op == raw[i].Op && tableFixedRuns(raw[i].Op) &&
			plain[out-1] && raw[i].DstSize == 0 &&
			lanes[out-1] == laneOf(raw[i]) &&
			raw[out-1].Guard == raw[i].Guard && raw[out-1].Arg == raw[i].Arg &&
			raw[out-1].ArgW == raw[i].ArgW && raw[out-1].Meta == raw[i].Meta &&
			raw[out-1].Aux == 0 && raw[i].Aux == 0 &&
			raw[out-1].Guard2 == raw[i].Guard2 && raw[out-1].Arg2 == raw[i].Arg2 &&
			raw[out-1].ArgW2 == raw[i].ArgW2 &&
			raw[out-1].GuardIndex == raw[i].GuardIndex && raw[out-1].GuardCount == raw[i].GuardCount &&
			raw[out-1].Src+raw[out-1].Size == raw[i].Src &&
			raw[out-1].Dst+raw[out-1].Size == raw[i].Dst {
			raw[out-1].DstSize = uint8(lanes[out-1])
			raw[out-1].Size += raw[i].Size
			continue
		}
		raw[out] = raw[i]
		lanes[out] = laneOf(raw[i])
		plain[out] = raw[i].DstSize == 0
		out++
	}
	n = out
	// The split is KEPT, not discarded (docs/FIXED-FORM-ALGORITHM.md §4.1):
	// the plan states where its guarded half starts.
	split := tableFixedPartition(raw, int32(n))
	return tableFixedPlan{Entries: raw[:n], Count: int32(n), Split: split}
}

func tableFixedPut8(b []byte, v uint8) { b[0] = v }
func tableFixedPut16(b []byte, v uint16) { binary.LittleEndian.PutUint16(b, v) }
func tableFixedPut32(b []byte, v uint32) { binary.LittleEndian.PutUint32(b, v) }
func tableFixedPut64(b []byte, v uint64) { binary.LittleEndian.PutUint64(b, v) }
` + floatSource(anyFloat, `func tableFixedPutF32(b []byte, v float32) { tableFixedPut32(b, math.Float32bits(v)) }
func tableFixedPutF64(b []byte, v float64) { tableFixedPut64(b, math.Float64bits(v)) }
`) + `func tableFixedPut128(b []byte, lo, hi uint64) { tableFixedPut64(b, lo); tableFixedPut64(b[8:], hi) }
func tableFixedGet32(b []byte) uint32 { return binary.LittleEndian.Uint32(b) }
func tableFixedGet64(b []byte) uint64 { return binary.LittleEndian.Uint64(b) }

func tableFixedCopyRun(d, s []byte, n uint32) {
	if n == 0 {
		return
	}
	if n <= 16 {
		if n >= 8 {
			a := binary.LittleEndian.Uint64(s)
			b := binary.LittleEndian.Uint64(s[n-8:])
			binary.LittleEndian.PutUint64(d, a)
			binary.LittleEndian.PutUint64(d[n-8:], b)
		} else if n >= 4 {
			a := binary.LittleEndian.Uint32(s)
			b := binary.LittleEndian.Uint32(s[n-4:])
			binary.LittleEndian.PutUint32(d, a)
			binary.LittleEndian.PutUint32(d[n-4:], b)
		} else {
			d[0] = s[0]
			d[n>>1] = s[n>>1]
			d[n-1] = s[n-1]
		}
		return
	}
	copy(d[:n], s[:n])
}

// THE READ'S DESTINATION IS CALLER STORAGE, not wire: a scalar the wire
// carries little-endian lands in a Go value the host reads in its own order,
// so every multi-byte landing below converts little-endian on the source
// side to native on the destination side. On a little-endian host the two
// orders are one and the conversion is the byte copy it always was.
// tableFixedPutNative lands v in storage at the given width; a width past
// eight (a 128-bit lane) takes the low word native and zeroes the rest. A
// widen whose source is negative writes the high word's sign itself.
func tableFixedPutNative(b []byte, v uint64, size uint32) {
	if size > 8 {
		binary.NativeEndian.PutUint64(b, v)
		clear(b[8:size])
		return
	}
	var tmp, probe [8]byte
	binary.NativeEndian.PutUint64(tmp[:], v)
	binary.NativeEndian.PutUint16(probe[:], 1)
	if probe[0] == 1 {
		copy(b, tmp[:size])
	} else {
		copy(b, tmp[8-size:])
	}
}

// tableFixedCopyNative lands size source bytes in storage lane by lane: a
// lane is one scalar (1, 2, 4 or 8 bytes, or a 128-bit lane's two words),
// read little-endian and written native. A lane of one is a plain copy.
func tableFixedCopyNative(d, s []byte, size, lane uint32) {
	if lane <= 1 || size < lane {
		copy(d[:size], s[:size])
		return
	}
	for off := uint32(0); off+lane <= size; off += lane {
		switch lane {
		case 2:
			binary.NativeEndian.PutUint16(d[off:], binary.LittleEndian.Uint16(s[off:]))
		case 4:
			binary.NativeEndian.PutUint32(d[off:], binary.LittleEndian.Uint32(s[off:]))
		case 8:
			binary.NativeEndian.PutUint64(d[off:], binary.LittleEndian.Uint64(s[off:]))
		case 16:
			binary.NativeEndian.PutUint64(d[off:], binary.LittleEndian.Uint64(s[off:]))
			binary.NativeEndian.PutUint64(d[off+8:], binary.LittleEndian.Uint64(s[off+8:]))
		default:
			copy(d[off:off+lane], s[off:off+lane])
		}
	}
}

func tableFixedRun(plan []TableFixedEntry, count int32, src, dst []byte, report *TableReport) string {
	// REFUSE is total even for direct callers of the runner: the generated load
	// performs this pre-scan too, but the compiled-plan tests and any future
	// internal caller must not observe the old clamp-and-write path.
	if why := tableFixedTextRefusal(plan, count, src); why != "" {
		return why
	}
	// READ(plan, split, ...) (docs/FIXED-FORM-ALGORITHM.md §4.4): the plan is
	// partitioned unguarded-first (§4.1), so the split is the first guarded
	// index; entries below it run WITHOUT a guard test and only the guarded
	// half from split on tests one.
	split := count
	for i := range count {
		if plan[i].Guard != tableFixedNoGuard {
			split = i
			break
		}
	}
	for i := range count {
		p := plan[i]
		// THE GUARD AT ITS FULL WIDTH, never its first byte (§5.2). Below the
		// split there is no guard to test (§4.4).
		if i >= split && p.Guard != tableFixedNoGuard && tableFixedTagAt(src, p.Guard, p.ArgW) != uint64(p.Arg) {
			continue
		}
		// AN ARM INSIDE AN ARM ANSWERS TO THE OUTER TAG TOO (§4.1): the entry
		// runs only when the second lane's tag holds its ordinal as well.
		if p.ArgW2 != 0 && tableFixedTagAt(src, p.Guard2, p.ArgW2) != uint64(p.Arg2) {
			continue
		}
		// AND EVERY TAG FURTHER OUT, the guard chain past the two lanes (§4.1).
		if p.GuardCount > 2 && !p.chainHolds(plan, src) {
			continue
		}
		switch p.Op {
		case tableFixedCopy:
			// A copy lands SCALARS: little-endian on the wire, native in
			// storage, at the lane width the plan builder kept (DstSize on
			// a coalesced run, the entry's own size on a lone entry). A
			// DstSize WIDER than the entry is a lone scalar whose storage
			// is wider than its wire width (a tag or an enum in a uint32):
			// it lands native at the storage width, zero-extended.
			if uint32(p.DstSize) > p.Size {
				tableFixedPutNative(dst[p.Dst:], tableFixedTagAt(src, p.Src, uint8(p.Size)), uint32(p.DstSize))
				break
			}
			lane := uint32(p.DstSize)
			if lane == 0 {
				lane = p.Size
			}
			tableFixedCopyNative(dst[p.Dst:], src[p.Src:], p.Size, lane)
		case tableFixedTag, tableFixedBool:
			// The check loop refused a tag past the reader's arm count and a
			// bool or present byte other than 0 or 1 before this run, so the
			// bytes land as they are (docs/FIXED-FORM-ALGORITHM.md §4.5) —
			// a bool byte as itself, a tag as one native scalar.
			if p.Op == tableFixedTag {
				if uint32(p.DstSize) > p.Size {
					tableFixedPutNative(dst[p.Dst:], tableFixedTagAt(src, p.Src, uint8(p.Size)), uint32(p.DstSize))
				} else {
					tableFixedCopyNative(dst[p.Dst:], src[p.Src:], p.Size, p.Size)
				}
			} else {
				tableFixedCopyRun(dst[p.Dst:], src[p.Src:], p.Size)
			}
		case tableFixedCount:
			v := int32(tableFixedGet32(src[p.Src:]))
			binary.NativeEndian.PutUint32(dst[p.Dst:], uint32(v))
		case tableFixedText:
			v := int32(tableFixedGet32(src[p.Src:]))
			capn := p.Size
			// tableFixedTextRefusal above already proved the used extent and
			// content; this path only lands the validated value and live bytes.
			binary.NativeEndian.PutUint32(dst[p.Dst:], uint32(v))
			tableFixedCopyRun(dst[p.Aux:], src[p.Src+4:], p.Size)
			if p.Meta != tableFixedTextBytes && uint32(v) < capn {
				dst[p.Aux+uint32(v)] = 0
			}
		case tableFixedOrdinal:
			// SIXTY-FOUR BITS. An ordinal rides at 1, 2, 4 or 8 bytes (§1.2);
			// read through a 32-bit temporary an eight-byte ordinal loses its
			// top four bytes, so a forged 0x1_0000_0001 would land as 1. The
			// check loop refused a raw past the writer's set before this run
			// (docs/FIXED-FORM-ALGORITHM.md §4.5, §4.6).
			raw := tableFixedTagAt(src, p.Src, uint8(p.Size))
			p16 := (*uint16)(unsafe.Add(unsafe.Pointer(&plan[0]), uintptr(p.Aux)))
			table := unsafe.Slice(p16, int(*p16)+1)
			var v uint32
			if raw != 0 && raw <= uint64(table[0]) {
				v = uint32(table[raw])
			}
			switch p.DstSize {
			case 1:
				dst[p.Dst] = uint8(v)
			case 2:
				binary.NativeEndian.PutUint16(dst[p.Dst:], uint16(v))
			case 8:
				binary.NativeEndian.PutUint64(dst[p.Dst:], uint64(v))
			default:
				binary.NativeEndian.PutUint32(dst[p.Dst:], v)
			}
		case tableFixedWiden:
			var raw uint64
			for i := range p.Size {
				raw |= uint64(src[p.Src+i]) << (8 * i)
			}
			if p.Sign != 0 {
				bits := p.Size * 8
				top := uint64(1) << (bits - 1)
				if raw&top != 0 {
					raw |= ^((top << 1) - 1)
				}
			}
			tableFixedPutNative(dst[p.Dst:], raw, uint32(p.DstSize))
			// A SIXTEEN-BYTE DESTINATION takes the source's sign through its
			// high word: all ones for a negative signed value, zero otherwise.
			if p.DstSize > 8 && p.Sign != 0 && int64(raw) < 0 {
				for i := p.Dst + 8; i < p.Dst+uint32(p.DstSize); i++ {
					dst[i] = 0xFF
				}
			}
			report.Widened++
		case tableFixedWidenF:
			// THE FLOAT RUNG IS THE ORDINARY CONVERSION (docs/SPEC-TABLES.md §3.3,
			// §21.2): exact for a finite float32; a NaN or an infinity stays one,
			// and the finite pass after the run refuses it.
` + chooseFloatSource(anyFloat, `			binary.NativeEndian.PutUint64(dst[p.Dst:], math.Float64bits(float64(math.Float32frombits(tableFixedGet32(src[p.Src:])))))
			report.Widened++`, `			return "wire_damaged" // no floating storage exists in this unit`) + `
		case tableFixedConst:
			n := p.Size
			if p.Meta != 0 {
				n = uint32(p.Meta)
			}
			tableFixedPutNative(dst[p.Dst:], uint64(p.Aux), n)
			// The unguarded None const lands None; the check loop refused a raw
			// tag past the writer's arm count (this entry's DstSize) before this
			// run (docs/FIXED-FORM-ALGORITHM.md §4.6). tableFixedSrcEnd gives
			// this one entry a source reach, so the record bound has already
			// refused a plan that would read past it.
		}
	}
	return ""
}

// tableFixedTextIllFormed reports whether a text payload's USED units are the
// text its kind says (docs/FIXED-FORM-ALGORITHM.md §4.5, §5.4 fix 11): UTF-8
// with no zero byte for string. bytes(N) carries no text rule. Every byte past used units is dead;
// the pre-scan refuses non-zero as wire_damaged (fixed-dead-bytes-are-zero; docs/SPEC-TABLES.md §3.4). The used argument
// is the clamped length in the flavour's own units. THE STRING RULE IS THE
// PACKET READER'S EXACTLY: unicode/utf8.Valid over the used bytes, then no
// interior zero (internal/codegen/golang/functions.go, the TString arm), so
// every ill-formed sequence utf8 refuses — overlong, surrogate, past U+10FFFF,
// an invalid lead — refuses here too and not only structural truncation.
func tableFixedTextIllFormed(meta uint8, used uint32, p []byte) bool {
	switch meta {
	case tableFixedTextUTF8:
		if !utf8.Valid(p[:used]) {
			return true
		}
		if slices.Contains(p[:used], 0) {
			return true
		}
	}
	return false
}

// tableFixedUTF8Ok is the WRITER's string rule over the used bytes: well-formed
// UTF-8 with no zero byte, the answer unicode/utf8.Valid and a NUL scan give
// (docs/FIXED-FORM-ALGORITHM.md §3.1, the same rule tableFixedTextIllFormed
// holds on read). It is one pass, eight bytes a step, with no branch in the
// loop: z gathers each word's zero-byte test, which is exact (a word has a
// zero byte if and only if its lane is set), and hi gathers the high bits. A
// zero refuses; text with no high bit is ASCII and passes; only text with a
// byte at or past 0x80 goes on to utf8.Valid. The result is identical to the
// two-pass spelling.
func tableFixedUTF8Ok(p []byte) bool {
	var hi, z uint64
	i := 0
	for ; i+8 <= len(p); i += 8 {
		x := tableFixedGet64(p[i:])
		hi |= x
		z |= (x - 0x0101010101010101) &^ x
	}
	if i < len(p) && len(p) >= 8 {
		// The tail as one word, overlapping bytes already tested: the test
		// is the same answer for a byte seen twice.
		x := tableFixedGet64(p[len(p)-8:])
		hi |= x
		z |= (x - 0x0101010101010101) &^ x
	} else {
		for ; i < len(p); i++ {
			c := uint64(p[i])
			hi |= c
			z |= (c - 1) &^ c
		}
	}
	if z&0x8080808080808080 != 0 {
		return false
	}
	return hi&0x8080808080808080 == 0 || utf8.Valid(p)
}

// tableFixedTextRefusal is the fixed read's PRE-SCAN of the plan's count, text,
// bool, tag, ordinal and dead-span entries, run before the caller's storage is
// touched. A count or a text length past the PLAN's bound refuses by name —
// count_over_bound / length_over_bound — an ill-formed payload refuses
// text_ill_formed, a bool or present byte other than 0 or 1 wire_damaged, and a
// tag or ordinal past its set out_of_range (docs/SPEC-TABLES.md §3.4,
// docs/FIXED-FORM-ALGORITHM.md §4.5, §5.4 fix 11, §5.8 row 8). REFUSE is total:
// no counter moves, nothing is decoded, and not one destination byte is
// written. It walks each entry under its own guards, writes nothing and moves
// no counter.
//
// EVERY DEAD BYTE IS ZERO (docs/rulings.json fixed-dead-bytes-are-zero;
// docs/SPEC-TABLES.md §3.4; docs/FIXED-FORM-ALGORITHM.md §3.1, §4.5, §5.3): an
// absent optional's payload, a counted array's slots past its count, a text's
// units past its used length, and an inactive union arm. A dead range is
// checked here before anything lands, and a non-zero one is wire_damaged. Each
// count or optional range is added to dead, and an entry inside one is not asked.
func tableFixedTextRefusal(plan []TableFixedEntry, count int32, src []byte) string {
	var deadBuf [64][2]uint32
	dead := deadBuf[:0]
	for i := range count {
		p := plan[i]
		// THE GUARD AT ITS FULL WIDTH, never its first byte (§5.2): an arm's
		// entry runs only under its own tag, and one that does not run cannot
		// refuse. An arm inside an arm answers the outer tag too (§4.1).
		if p.Guard != tableFixedNoGuard && tableFixedTagAt(src, p.Guard, p.ArgW) != uint64(p.Arg) {
			continue
		}
		// AND THE OUTER TAGS (§4.1): the second lane, then the chain past it.
		if p.ArgW2 != 0 && tableFixedTagAt(src, p.Guard2, p.ArgW2) != uint64(p.Arg2) {
			continue
		}
		if p.GuardCount > 2 && !p.chainHolds(plan, src) {
			continue
		}
		if p.Op != tableFixedBool && tableFixedDead(dead, p.Src) {
			continue
		}
		switch p.Op {
		case tableFixedCount:
			v := int32(tableFixedGet32(src[p.Src:]))
			if v < 0 || int64(v) < int64(p.Min) || v > int32(p.Size) {
				return TableRefuseCountOverBound.Error()
			}
			if p.Aux != 0 && uint32(v) < p.Size {
				span, zero := tableFixedDeadSpan(src, p.Src+4+uint32(v)*p.Aux, p.Src+4+p.Size*p.Aux)
				if !zero {
					return TableRefuseWireDamaged.Error()
				}
				dead = append(dead, span)
			}
		case tableFixedText:
			v := int32(tableFixedGet32(src[p.Src:]))
			capn := p.Size
			if v < 0 || uint32(v) > capn {
				return TableRefuseLengthOverBound.Error()
			}
			if _, zero := tableFixedDeadSpan(src, p.Src+4+uint32(v), p.Src+4+capn); !zero {
				return TableRefuseWireDamaged.Error()
			}
			if tableFixedTextIllFormed(p.Meta, uint32(v), src[p.Src+4:]) {
				return TableRefuseTextIllFormed.Error()
			}
		case tableFixedBool:
			// a bool or present byte other than 0 or 1 is damage (§4.5)
			for k := range p.Size {
				if tableFixedDead(dead, p.Src+k) {
					continue
				}
				if src[p.Src+k] > 1 {
					return TableRefuseWireDamaged.Error()
				}
				if p.Meta == tableFixedPresent && src[p.Src+k] == 0 && p.Aux != 0 {
					span, zero := tableFixedDeadSpan(src, p.Src+k+1, p.Src+k+1+p.Aux)
					if !zero {
						return TableRefuseWireDamaged.Error()
					}
					dead = append(dead, span)
				}
			}
		case tableFixedSlack:
			// an inactive union arm: the bytes under tag 0 to the widest arm's
			// span, or those past a narrower taken arm
			if _, zero := tableFixedDeadSpan(src, p.Src, p.Src+p.Size); !zero {
				return TableRefuseWireDamaged.Error()
			}
			// No active entry reads a union's dead tail: its arm guards
			// already exclude it, so it needs no dead-span bookkeeping.
		case tableFixedTag:
			// a union tag past the reader's arm count names no arm (§4.6)
			var tag uint64
			for k := range p.Size {
				tag |= uint64(src[p.Src+k]) << (8 * k)
			}
			if tag > uint64(p.Aux) {
				return TableRefuseOutOfRange.Error()
			}
		case tableFixedOrdinal:
			// an ordinal past the writer's variant count is forged (§4.6)
			raw := tableFixedTagAt(src, p.Src, uint8(p.Size))
			p16 := (*uint16)(unsafe.Add(unsafe.Pointer(&plan[0]), uintptr(p.Aux)))
			if raw > uint64(*p16) {
				return TableRefuseOutOfRange.Error()
			}
		case tableFixedConst:
			// a union's None const reads the writer's tag: one past the
			// writer's arm count (DstSize) is forged (§4.6)
			if p.Aux == 0 && p.DstSize != 0 {
				var raw uint64
				for k := range p.Size {
					raw |= uint64(src[p.Src+k]) << (8 * k)
				}
				if raw > uint64(p.DstSize) {
					return TableRefuseOutOfRange.Error()
				}
			}
		}
	}
	return ""
}

// tableFixedAllZero is whether every byte of a dead range is zero, the
// writer's image (docs/rulings.json fixed-dead-bytes-are-zero).
func tableFixedAllZero(b []byte) bool {
	for _, c := range b {
		if c != 0 {
			return false
		}
	}
	return true
}

// tableFixedDeadSpan checks a dead range for zero and answers it clamped to the
// record the plan is read against. A plan entry past its own record is refused
// whole when the plan is laid down; the clamp here keeps a damaged plan from
// reading past the buffer, and reads no byte twice.
func tableFixedDeadSpan(src []byte, from, to uint32) ([2]uint32, bool) {
	end := uint32(len(src))
	if from > end {
		from = end
	}
	if to > end {
		to = end
	}
	if from > to {
		from = to
	}
	return [2]uint32{from, to}, tableFixedAllZero(src[from:to])
}

// tableFixedDead is whether src offset at lies in one of the slack spans the
// pre-scan has found.
func tableFixedDead(dead [][2]uint32, at uint32) bool {
	for _, d := range dead {
		if at >= d[0] && at < d[1] {
			return true
		}
	}
	return false
}

type tableFixedLayoutEntry struct {
	Id uint64
	Size, Children uint32
	Kind uint8
}
type tableFixedLayoutView struct {
	Bytes []byte
	Count int32
}

// AN INDEX PAST THE ENTRIES IS ANSWERED, NOT READ. Every index into a layout is
// arithmetic over child counts a STRANGER wrote, so the one place that can hold
// the whole walk inside the buffer is the one place that touches it. An
// out-of-range index answers kind 0xFF, which is a kind no declaration has and
// nothing matches, so the walk that asked for it finds nothing and moves on.
func tableFixedEntryAt(b tableFixedLayoutView, i int32) tableFixedLayoutEntry {
	if b.Bytes == nil || i < 0 || i >= b.Count {
		return tableFixedLayoutEntry{Kind: 0xFF}
	}
	e := b.Bytes[int64(tableFixedLayoutHeaderBytes)+int64(i)*int64(tableFixedEntryBytes):]
	return tableFixedLayoutEntry{
		Id: tableFixedGet64(e),
		Kind: e[8],
		Size: tableFixedGet32(e[9:]),
		Children: tableFixedGet32(e[13:]),
	}
}

// tableFixedSubtree is how many entries the subtree rooted at i occupies, so a
// walk steps over a child it does not want without knowing what is in it.
//
// ITERATIVE ON PURPOSE (docs/FIXED-FORM-ALGORITHM.md §1.1). A layout is a
// stranger's bytes, so a chain of single-child entries is a stack depth the WIRE
// gets to choose; this walk gives it none. The pending counter is the pre-order
// walk's own arithmetic: one entry is owed at the start, each entry owes its
// children, and the subtree ends when nothing is owed.
func tableFixedSubtree(b tableFixedLayoutView, i int32) int32 {
	if i < 0 || i >= b.Count {
		return 1
	}
	pending := int64(1)
	n := int32(0)
	at := i
	for pending > 0 && at < b.Count {
		pending--
		n++
		pending += int64(tableFixedEntryAt(b, at).Children)
		at++
		if pending > int64(b.Count) {
			break
		}
	}
	return n
}

func tableFixedUnionArmBytes(b tableFixedLayoutView, i int32) uint32 {
	e := tableFixedEntryAt(b, i)
	var widest uint32
	at := i + 1
	for k := uint32(0); k < e.Children && at < b.Count; k++ {
		a := tableFixedEntryAt(b, at)
		if a.Size > widest {
			widest = a.Size
		}
		at += tableFixedSubtree(b, at)
	}
	return widest
}

// ---- THE LAYOUT'S OWN VALIDATION, RULE BY NAMED RULE -----------------------
//
// A LAYOUT ARRIVES FROM AN UNTRUSTED ENDPOINT and it is the one structure a reader
// must parse before it knows anything at all, so every rule below runs BEFORE a
// single record byte is touched and each refuses under ITS OWN NAME rather than
// under one word for all of them (docs/FIXED-FORM-ALGORITHM.md §1.1).
//
// NOR IS THERE A CYCLE RULE, because a pre-order walk cannot express a cycle: an
// entry's children ARE THE ENTRIES THAT FOLLOW IT, so a child's index is always
// higher than its parent's, the layout is finite, and there is no back reference
// for a cycle to be made of. The tree-closure rule is what bounds the walk, and
// the depth rule is what bounds the reader's stack.
type tableFixedCheck struct {
	layout tableFixedLayoutView
	why string
}

// Keep the FIRST reason and stop: the order of the rules is load-bearing, so the
// reason a reader reports is the first one the layout broke.
func (c *tableFixedCheck) fail(why string) {
	if c.why == "" {
		c.why = why
	}
}

// tableFixedCheckEntry validates the subtree rooted at i and answers how many
// entries it occupies, which is the same arithmetic tableFixedSubtree does and
// is why that walk is safe to run afterwards and only afterwards.
func tableFixedCheckEntry(c *tableFixedCheck, i, depth int32) int32 {
	if c.why != "" {
		return 0
	}
	if i < 0 || i >= c.layout.Count {
		c.fail("layout_tree_unclosed")
		return 0
	}
	if depth > tableFixedMaxDepth {
		c.fail("layout_too_deep")
		return 0
	}
	e := tableFixedEntryAt(c.layout, i)
	// THE CLOSED KIND SET, FIRST: a kind outside it is a layout of another form
	// and is refused whole, never walked and never stepped over.
	if !tableFixedKindKnown(e.Kind) {
		c.fail("layout_kind_unknown")
		return 0
	}
	if e.Size > tableFixedRecordMaxBytes {
		c.fail("layout_record_too_large")
		return 0
	}

	// THE CHILDREN FIRST, in the pre-order the layout is written in.
	at := i + 1
	var sum uint64
	var widest, firstSize, secondSize, firstChildren uint32
	var firstKind uint8
	kidsAreVariants := true
	for k := range e.Children {
		child := at
		used := tableFixedCheckEntry(c, child, depth+1)
		if c.why != "" {
			return 0
		}
		ce := tableFixedEntryAt(c.layout, child)
		if k == 0 {
			firstSize, firstKind, firstChildren = ce.Size, ce.Kind, ce.Children
		}
		if k == 1 {
			secondSize = ce.Size
		}
		if ce.Kind != 32 {
			kidsAreVariants = false
		}
		// THE SUM IS 64 BITS precisely so a u32 that overflows is CAUGHT rather
		// than wrapped into a small number that then agrees with its parent.
		sum += uint64(ce.Size)
		if ce.Size > widest {
			widest = ce.Size
		}
		if sum > uint64(tableFixedRecordMaxBytes) {
			c.fail("layout_record_too_large")
			return 0
		}
		at += used
	}

	admitted, leaf := tableFixedLeafSize(e.Kind, e.Size)
	if !admitted {
		c.fail("layout_size_mismatch")
		return 0
	}
	if leaf {
		if e.Children != 0 {
			c.fail("layout_kind_invalid")
			return 0
		}
		return at - i
	}
	switch e.Kind {
	case 13: // a TABLE: its size is the SUM of its fields'
		if uint64(e.Size) != sum {
			c.fail("layout_size_mismatch")
			return 0
		}
	case 35: // the OPTIONAL WRAPPER: one child, one present byte in front of it
		if e.Children != 1 {
			c.fail("layout_kind_invalid")
			return 0
		}
		if uint64(e.Size) != sum+1 {
			c.fail("layout_size_mismatch")
			return 0
		}
	case 14: // an ARRAY: a whole number of elements, behind a count or not
		if e.Children != 1 {
			c.fail("layout_kind_invalid")
			return 0
		}
		if firstSize == 0 {
			c.fail("layout_size_mismatch")
			return 0
		}
		bare := e.Size%firstSize == 0
		counted := e.Size >= 4 && (e.Size-4)%firstSize == 0
		if !bare && !counted {
			c.fail("layout_size_mismatch")
			return 0
		}
	case 16: // an ENUM-KEYED array: the KEY ENUM then the ELEMENT, every slot written
		if e.Children != 2 {
			c.fail("layout_kind_invalid")
			return 0
		}
		if firstKind != 30 {
			c.fail("layout_kind_invalid")
			return 0
		}
		if secondSize == 0 || e.Size%secondSize != 0 {
			c.fail("layout_size_mismatch")
			return 0
		}
		// AT LEAST one slot per variant. Not exactly one: an enum widened by an
		// explicit max has more slots than it has names, and the layout carries
		// only the names.
		if e.Size/secondSize < firstChildren {
			c.fail("layout_size_mismatch")
			return 0
		}
	case 15: // a UNION: the TAG at its own width, then the WIDEST ARM
		if e.Children == 0 {
			c.fail("layout_kind_invalid")
			return 0
		}
		if e.Size <= widest {
			c.fail("layout_size_mismatch")
			return 0
		}
		if !tableFixedOrdinalWidth(e.Size - widest) {
			c.fail("layout_size_mismatch")
			return 0
		}
	case 30: // an ENUM: the ordinal's storage width, and its children are VARIANTS
		if !tableFixedOrdinalWidth(e.Size) {
			c.fail("layout_size_mismatch")
			return 0
		}
		if e.Children != 0 && !kidsAreVariants {
			c.fail("layout_kind_invalid")
			return 0
		}
	case 12: // string(N): the length, then N bytes
		if e.Children != 0 {
			c.fail("layout_kind_invalid")
			return 0
		}
		if e.Size < 4 {
			c.fail("layout_size_mismatch")
			return 0
		}

	default:
		// Every kind of the closed set is either a leaf above or a case here, so
		// this is unreachable — and it refuses rather than admits, because a
		// kind that reached it is a kind the two lists disagree about.
		c.fail("layout_kind_unknown")
		return 0
	}
	return at - i
}

func tableFixedTagBytes(b tableFixedLayoutView, i int32) uint32 {
	return tableFixedEntryAt(b, i).Size - tableFixedUnionArmBytes(b, i)
}

// tableFixedParseLayout is the WHOLE of what a reader trusts a layout on. It
// answers the view and a REASON BY NAME — empty when the layout passed every
// rule — and the caller reports that reason. A layout that fails any rule SETS
// NOTHING: no view, no plan, and no counter moved.
//
// THE ORDER IS LOAD-BEARING (docs/FIXED-FORM-ALGORITHM.md §1.1): rule 1; the
// root's kind and size; then the walk — index in range (5), depth (7), kind
// known (2), own size (6), the children, then the size and shape rules (3, 4);
// and last that the walk consumed exactly the entries (5).
func tableFixedParseLayout(bytes []byte) (tableFixedLayoutView, string) {
	var out tableFixedLayoutView
	// THE RESIDUE: bytes that are not a layout at all — fewer than a header's
	// worth of them — are layout_malformed and not one of the seven.
	if int64(len(bytes)) < int64(tableFixedLayoutHeaderBytes) {
		return out, "layout_malformed"
	}
	// 1. THE ENTRY COUNT FITS THE LAYOUT LENGTH EXACTLY
	count := tableFixedGet32(bytes)
	if count == 0 || count > 0x7fffffff || int64(count)*int64(tableFixedEntryBytes)+int64(tableFixedLayoutHeaderBytes) != int64(len(bytes)) {
		return out, "layout_count_mismatch"
	}
	view := tableFixedLayoutView{Bytes: bytes, Count: int32(count)}
	// 2. THE ROOT IS A TABLE, and its size is the record's body
	root := tableFixedEntryAt(view, 0)
	if root.Kind != 13 {
		return out, "layout_kind_invalid"
	}
	if root.Size == 0 || root.Size > tableFixedRecordMaxBytes {
		return out, "layout_record_too_large"
	}
	// 3. EVERY KIND IN THE CLOSED SET AND USED AS ITS DEFINITION ALLOWS, EVERY
	//    SIZE THE ONE ITS CHILDREN ACCOUNT FOR, NOTHING PAST THE WALK'S BOUND
	c := tableFixedCheck{layout: view}
	used := tableFixedCheckEntry(&c, 0, 0)
	if c.why != "" {
		return out, c.why
	}
	// 4. THE PRE-ORDER WALK CONSUMES EXACTLY THE ENTRIES: the tree closes and
	//    the layout has nothing left over
	if used != view.Count {
		return out, "layout_tree_unclosed"
	}
	return view, ""
}

type tableFixedCompiler struct {
	plan []TableFixedEntry
	capacity, count, pool int32
	overflow bool
	// tooLarge is ONE ENTRY PAST THE WRITER'S RECORD, which refuses the plan
	// WHOLE under layout_record_too_large (§5.2) and never lands a short read.
	tooLarge bool
	// record is the WRITER's declared root size, the bound every entry's
	// source extent is held to.
	record uint32
	// argW is the CURRENT union's tag width, stamped onto every guarded push.
	argW uint8
	// chain is THE GUARD CHAIN of the arm being compiled, OUTERMOST FIRST
	// (docs/FIXED-FORM-ALGORITHM.md §4.1): one link per enclosing union, pushed
	// on the way into an arm and popped on the way out. chainAt is its byte
	// offset in the pool once laid, and chainLaid whether it has been: a chain is
	// laid once per arm, and only when an entry beneath it is pushed.
	chain     []TableFixedGuardLink
	chainAt   uint32
	chainLaid bool
	report *TableReport
	// unlawful is a removed writer field, arm or variant, a narrowed span,
	// or a kind moved off every ladder: no plan
	// is laid, and a file under the entry's hash refuses layout_malformed
	// (docs/FIXED-FORM-ALGORITHM.md §5.4).
	unlawful int8 // 0 none, 1 layout_malformed, 3 kind_mismatch (writer ?T into reader bare T, R2)
}

// layGuards lays one guard chain into the plan's pool, behind the entries and
// 8-aligned, and answers its byte offset from the plan's base
// (docs/FIXED-FORM-ALGORITHM.md §4.1: offset+count into a pool of links). Pool
// storage that meets the entries is plan_too_large, as for a remap table.
func (c *tableFixedCompiler) layGuards(links []TableFixedGuardLink) uint32 {
	bytes := int32(unsafe.Sizeof(TableFixedGuardLink{})) * int32(len(links))
	total := int32(unsafe.Sizeof(TableFixedEntry{})) * c.capacity
	c.pool = (c.pool + bytes + 7) &^ 7
	if total-c.pool < c.count*int32(unsafe.Sizeof(TableFixedEntry{})) {
		c.overflow = true
		return 0
	}
	at := uint32(total - c.pool)
	copy(unsafe.Slice((*TableFixedGuardLink)(unsafe.Add(unsafe.Pointer(&c.plan[0]), uintptr(at))), len(links)), links)
	return at
}

// tableFixedSrcEnd is the last source byte, exclusive, an entry reads — the
// guard included, because a guarded entry loads the tag before anything else.
func tableFixedSrcEnd(e TableFixedEntry) uint64 {
	var end uint64
	switch e.Op {
	case tableFixedConst:
		end = 0 // a constant reads no source at all
		if e.Aux == 0 && e.DstSize != 0 {
			// EXCEPT THE UNION'S None CONST, which reads the writer's raw tag
			// to count a clamp past DstSize arms (schema#1254). It has a source
			// reach, so one past the writer's record refuses the plan whole
			// like every other entry — and the read loop needs no bound of its
			// own.
			end = uint64(e.Src) + uint64(e.Size)
		}
	case tableFixedCount:
		end = uint64(e.Src) + 4 // Size is the BOUND, not a byte count
	case tableFixedText:
		end = uint64(e.Src) + 4 + uint64(e.Size)
	default:
		end = uint64(e.Src) + uint64(e.Size)
	}
	if e.Guard != tableFixedNoGuard {
		if g := uint64(e.Guard) + uint64(tableFixedArgWidth(e.ArgW)); g > end {
			end = g
		}
	}
	// THE OUTER TAG IS READ BEFORE THE ENTRY TOO (§4.1), so its bytes are part
	// of the entry's source reach.
	if e.ArgW2 != 0 {
		if g := uint64(e.Guard2) + uint64(tableFixedArgWidth(e.ArgW2)); g > end {
			end = g
		}
	}
	return end
}

func tableFixedPush(c *tableFixedCompiler, e TableFixedEntry) {
	if e.Guard != tableFixedNoGuard {
		e.ArgW = uint8(tableFixedArgWidth(c.argW))
	}
	// THE GUARD CHAIN (docs/FIXED-FORM-ALGORITHM.md §4.1): an entry pushed
	// beneath a union answers to EVERY enclosing tag, outermost first, so it
	// carries the arm's whole chain as offset+count into the pool, and its two
	// lanes are the chain's innermost two. Each link's tag is part of the
	// entry's source reach, so a link past the writer's record refuses the plan
	// whole like any other read past it.
	if k := len(c.chain); k > 0 && e.Guard != tableFixedNoGuard {
		in := c.chain[k-1]
		e.Guard, e.Arg, e.ArgW = in.Guard, in.Arg, in.ArgW
		if k >= 2 {
			out := c.chain[k-2]
			e.Guard2, e.Arg2, e.ArgW2 = out.Guard, out.Arg, out.ArgW
		}
		for _, l := range c.chain {
			if c.record != 0 && uint64(l.Guard)+uint64(tableFixedArgWidth(l.ArgW)) > uint64(c.record) {
				c.tooLarge = true
				return
			}
		}
		if !c.chainLaid {
			c.chainAt = c.layGuards(c.chain)
			c.chainLaid = true
			if c.overflow {
				return
			}
		}
		e.GuardIndex = c.chainAt
		e.GuardCount = uint32(k)
	}
	// ONE ENTRY PAST THE WRITER'S RECORD REFUSES THE PLAN WHOLE (§5.2). The
	// bound is the writer's declared root size and not this reader's: an entry
	// that reached past it would read the NEXT record's bytes.
	if c.record != 0 && tableFixedSrcEnd(e) > uint64(c.record) {
		c.tooLarge = true
		return
	}
	room := c.capacity - (c.pool+int32(unsafe.Sizeof(TableFixedEntry{}))-1)/int32(unsafe.Sizeof(TableFixedEntry{}))
	if c.count >= room {
		c.overflow = true
		return
	}
	c.plan[c.count] = e
	c.count++
}

// tableFixedRemapMax is the longest remap table the pool's u16 length word can
// name. A writer's variant count above it is a layout this reader cannot plan.
const tableFixedRemapMax uint32 = 0xFFFF

func tableFixedLayTable(c *tableFixedCompiler, values []uint16, n int32) uint32 {
	bytes := (n + 1) * 2
	total := int32(unsafe.Sizeof(TableFixedEntry{})) * c.capacity
	c.pool += bytes
	if total-c.pool < c.count*int32(unsafe.Sizeof(TableFixedEntry{})) {
		c.overflow = true
		return 0
	}
	at := uint32(total - c.pool)
	dst := unsafe.Slice((*uint16)(unsafe.Add(unsafe.Pointer(&c.plan[0]), uintptr(at))), n+1)
	dst[0] = uint16(n)
	copy(dst[1:], values[:n])
	return at
}

// A lawful older writer names only fields, arms and variants the reader retains.
// Deprecation retains the slot and its name; removing it cannot leave source
// bytes outside the check pass (docs/FIXED-FORM-ALGORITHM.md §5.2, §5.8 rule 6).
func tableFixedChildrenNamed(theirs tableFixedLayoutView, ti int32, mine tableFixedLayoutView, mi int32) bool {
	tc := ti + 1
	for range tableFixedEntryAt(theirs, ti).Children {
		mc := mi + 1
		named := false
		for range tableFixedEntryAt(mine, mi).Children {
			if tableFixedEntryAt(theirs, tc).ID == tableFixedEntryAt(mine, mc).ID {
				named = true
				break
			}
			mc += tableFixedSubtree(mine, mc)
		}
		if !named {
			return false
		}
		tc += tableFixedSubtree(theirs, tc)
	}
	return true
}

func tableFixedMatchChildren(c *tableFixedCompiler, theirs tableFixedLayoutView, ti int32, theirAt uint32, mine tableFixedLayoutView, mi int32, dst []TableFixedDst, myAt, guard uint32, arg uint64, census bool) {
	te := tableFixedEntryAt(theirs, ti)
	me := tableFixedEntryAt(mine, mi)
	if !tableFixedChildrenNamed(theirs, ti, mine, mi) {
		c.unlawful = 1
		return
	}
	myChild := mi + 1
	for range me.Children {
		mc := tableFixedEntryAt(mine, myChild)
		theirChild := ti + 1
		theirOff := theirAt
		for range te.Children {
			tc := tableFixedEntryAt(theirs, theirChild)
			if tc.ID == mc.ID {
				tableFixedCompileEntry(c, theirs, theirChild, theirOff, mine, myChild, dst, myAt, guard, arg, census)
				break
			}
			theirOff += tc.Size
			theirChild += tableFixedSubtree(theirs, theirChild)
		}
		myChild += tableFixedSubtree(mine, myChild)
	}
}

func tableFixedCompileEntry(c *tableFixedCompiler, theirs tableFixedLayoutView, ti int32, theirAt uint32, mine tableFixedLayoutView, mi int32, dst []TableFixedDst, myAt, guard uint32, arg uint64, census bool) {
	te := tableFixedEntryAt(theirs, ti)
	me := tableFixedEntryAt(mine, mi)
	d := dst[mi]
	at := myAt + d.Dst
	auxAt := myAt + d.Aux
	if te.Kind != me.Kind && !(me.Kind == 35) {
		if tableFixedWidens(te.Kind, me.Kind) {
			e := TableFixedEntry{Src: theirAt, Dst: at, Size: te.Size, DstSize: uint8(me.Size), Guard: guard, Arg: arg}
			if te.Kind == 10 {
				e.Op = tableFixedWidenF
			} else {
				e.Op = tableFixedWiden
			}
			if tableFixedSignedKind(te.Kind) {
				e.Sign = 1
			}
			tableFixedPush(c, e)
			return
		}
		if te.Kind == 35 {
			c.unlawful = 3 // the writer carried ?T
		} else {
			c.unlawful = 1
		}
		return
	}
	// T INTO ?T (§5.2 EMIT, bill §12.8): the reader wrapped a value the writer
	// carried bare. The PRESENT byte is an UNGUARDED constant 1 at the
	// wrapper's aux lane, and the payload is compiled against the writer's own
	// entry under the same guard and ordinal. It is not a kind that moved.
	if me.Kind == 35 && te.Kind != 35 {
		tableFixedPush(c, TableFixedEntry{Dst: auxAt, Size: 1, Aux: 1, Guard: guard, Op: tableFixedConst, Arg: arg})
		tableFixedCompileEntry(c, theirs, ti, theirAt, mine, mi+1, dst, myAt, guard, arg, census)
		return
	}
	switch me.Kind {
	case 35:
		tableFixedPush(c, TableFixedEntry{Src: theirAt, Dst: auxAt, Size: 1, Aux: te.Size - 1, Meta: tableFixedPresent, Guard: guard, Op: tableFixedBool, Arg: arg})
		tableFixedCompileEntry(c, theirs, ti+1, theirAt+1, mine, mi+1, dst, myAt, guard, arg, census)
	case 13:
		tableFixedMatchChildren(c, theirs, ti, theirAt, mine, mi, dst, at, guard, arg, census)
	case 14:
		tel := tableFixedEntryAt(theirs, ti+1)
		mel := tableFixedEntryAt(mine, mi+1)
		head := uint32(0)
		if d.Counted != 0 {
			head = 4
		}
		// A required count word past the writer's field reaches beyond its
		// record; refuse before subtracting the head from an unsigned size.
		if te.Size < head {
			c.tooLarge = true
			return
		}
		var theirN, myN uint32
		if tel.Size != 0 {
			theirN = (te.Size - head) / tel.Size
		}
		if mel.Size != 0 {
			myN = (me.Size - head) / mel.Size
		}
		if theirN > myN { c.unlawful = 1; return }
		theirBase := theirAt + head
		n := theirN
		n = min(n, myN)
		if d.Counted != 0 {
			// THE COUNT'S BOUND IS THE WRITER'S their_n (§5.2 EMIT kind 14,
			// §5.3 step 11: BOUNDS runs against the PLAN's bounds). The
			// reader's own bound is the wrong number: a forged 7 from a writer
			// bounded at 4 must land 4 and COUNT, not be admitted because this
			// reader grew to 8. n is their_n held to this reader's storage,
			// which is their_n itself on every legal widening.
			tableFixedPush(c, TableFixedEntry{Src: theirAt, Dst: auxAt, Size: n, Min: d.Min, Aux: tel.Size, Guard: guard, Op: tableFixedCount, Arg: arg})
		}
		for i := range n {
			tableFixedCompileEntry(c, theirs, ti+1, theirBase+i*tel.Size, mine, mi+1, dst, at+i*d.Stride, guard, arg, census && i == 0)
		}
	case 16:
		if !tableFixedChildrenNamed(theirs, ti+1, mine, mi+1) {
			c.unlawful = 1
			return
		}
		tkey := tableFixedEntryAt(theirs, ti+1)
		mkey := tableFixedEntryAt(mine, mi+1)
		tel := ti + 1 + tableFixedSubtree(theirs, ti+1)
		mel := mi + 1 + tableFixedSubtree(mine, mi+1)
		tee := tableFixedEntryAt(theirs, tel)
		mee := tableFixedEntryAt(mine, mel)
		if te.Size/tee.Size > me.Size/mee.Size {
			c.unlawful = 1
			return
		}
		for k := range mkey.Children {
			keyId := tableFixedEntryAt(mine, mi+2+int32(k)).ID
			for j := range tkey.Children {
				if tableFixedEntryAt(theirs, ti+2+int32(j)).ID != keyId {
					continue
				}
				tableFixedCompileEntry(c, theirs, tel, theirAt+j*tee.Size, mine, mel, dst, at+k*d.Stride, guard, arg, census && k == 0)
				break
			}
		}
	case 15:
		if !tableFixedChildrenNamed(theirs, ti, mine, mi) {
			c.unlawful = 1
			return
		}
		theirTag := tableFixedTagBytes(theirs, ti)
		myTag := tableFixedTagBytes(mine, mi)
		dstTag := uint8(myTag)
		if d.Stride != 0 {
			dstTag = uint8(d.Stride)
		}
		// None goes down first, guarded only by the outer arm. Each matched
		// writer arm then overwrites it with the reader's ordinal. A missing
		// writer arm makes the lineage unlawful above; a tag outside the
		// writer's set refuses in the check pass, before any record lands.
		none := TableFixedEntry{Src: theirAt, Dst: auxAt, Size: theirTag, Meta: dstTag, Guard: guard, Op: tableFixedConst, Arg: arg}
		if te.Children > 0 && te.Children <= 255 {
			none.DstSize = uint8(te.Children)
		}
		tableFixedPush(c, none)
		// THE WRITER'S TAG WIDTH IS THE GUARD'S (§5.2 THE GUARD'S WIDTH): every
		// entry pushed beneath this union is compared at it, whole.
		savedW := c.argW
		c.argW = 1
		if theirTag >= 1 && theirTag <= 8 {
			c.argW = uint8(theirTag)
		}
		span := te.Size - theirTag
		myArm := mi + 1
		for k := range me.Children {
			ma := tableFixedEntryAt(mine, myArm)
			theirArm := ti + 1
			for j := range te.Children {
				ta := tableFixedEntryAt(theirs, theirArm)
				if ta.ID == ma.ID {
					// THE ARM ANSWERS TO THIS TAG AND TO EVERY TAG OUTSIDE IT
					// (docs/FIXED-FORM-ALGORITHM.md §4.1): one link is pushed
					// on the way into the arm, the arm's own tag const included,
					// and popped on the way out. The bound is the layout's 64:
					// the walk that reaches here is already held to it.
					savedAt, savedLaid := c.chainAt, c.chainLaid
					c.chain = append(c.chain, TableFixedGuardLink{Guard: theirAt, Arg: uint64(j + 1), ArgW: c.argW})
					c.chainLaid = false
					tableFixedPush(c, TableFixedEntry{Src: theirAt, Dst: auxAt, Size: uint32(dstTag), Aux: k + 1, Guard: theirAt, Op: tableFixedConst, Arg: uint64(j + 1)})
					tableFixedCompileEntry(c, theirs, theirArm, theirAt+theirTag, mine, myArm, dst, at, theirAt, uint64(j+1), census)
					if ta.Size < span {
						// THE BYTES PAST A NARROWER TAKEN ARM ARE DEAD.
						tableFixedPush(c, TableFixedEntry{Src: theirAt + theirTag + ta.Size, Size: span - ta.Size, Guard: theirAt, Op: tableFixedSlack})
					}
					c.chain = c.chain[:len(c.chain)-1]
					c.chainAt, c.chainLaid = savedAt, savedLaid
					break
				}
				theirArm += tableFixedSubtree(theirs, theirArm)
			}
			myArm += tableFixedSubtree(mine, myArm)
		}
		// TAG 0 NAMES NO ARM: the whole widest arm's span is dead
		// (docs/rulings.json fixed-dead-bytes-are-zero; docs/FIXED-FORM-ALGORITHM.md
		// §3.1, §4.5).
		if span > 0 {
			savedAt, savedLaid := c.chainAt, c.chainLaid
			c.chain = append(c.chain, TableFixedGuardLink{Guard: theirAt, Arg: 0, ArgW: c.argW})
			c.chainLaid = false
			tableFixedPush(c, TableFixedEntry{Src: theirAt + theirTag, Size: span, Guard: theirAt, Op: tableFixedSlack})
			c.chain = c.chain[:len(c.chain)-1]
			c.chainAt, c.chainLaid = savedAt, savedLaid
		}
		c.argW = savedW
	case 30:
		// A GROWN ORDINAL WIDTH IS A WIDEN, unsigned, and it counts widened
		// (§5.2 EMIT kind 30, §5.4). Only a SAME-WIDTH ordinal takes the remap
		// table.
		if te.Size < me.Size {
			if !tableFixedChildrenNamed(theirs, ti, mine, mi) {
				c.unlawful = 1
				return
			}
			tableFixedPush(c, TableFixedEntry{Src: theirAt, Dst: at, Size: te.Size, Guard: guard,
				Op: tableFixedWiden, Arg: arg, DstSize: uint8(me.Size)})
			return
		}
		// THE TABLE IS AS LONG AS THE WRITER'S VARIANT COUNT (§5.2), not 255:
		// capped at 255 a 300-variant writer's variant 299 read as out of the
		// set and landed None. Past the uint16 length word the plan refuses
		// by name as plan_too_large (§5.8 row 14): the plan-storage overflow,
		// never the record-bound refusal an entry past the record earns.
		n := te.Children
		if n > tableFixedRemapMax {
			c.overflow = true
			return
		}
		if !tableFixedChildrenNamed(theirs, ti, mine, mi) {
			c.unlawful = 1
			return
		}
		m := make([]uint16, n)
		for j := range n {
			vid := tableFixedEntryAt(theirs, ti+1+int32(j)).ID
			var landed uint16
			for k := range me.Children {
				if tableFixedEntryAt(mine, mi+1+int32(k)).ID == vid {
					landed = uint16(k + 1)
					break
				}
			}
			m[j] = landed
		}
		e := TableFixedEntry{Src: theirAt, Dst: at, Size: te.Size, Guard: guard, Op: tableFixedOrdinal, Arg: arg, DstSize: uint8(me.Size)}
		e.Aux = tableFixedLayTable(c, m, int32(n))
		tableFixedPush(c, e)
	case 12:
		if te.Size > me.Size {
			c.unlawful = 1
			return
		}
		units := me.Size - 4
		units = min(units, te.Size-4)
		tableFixedPush(c, TableFixedEntry{Src: theirAt, Dst: at, Size: units, Aux: auxAt, Guard: guard, Op: tableFixedText, Arg: arg, Meta: d.Meta})
	default:
		e := TableFixedEntry{Src: theirAt, Dst: at, Guard: guard, Arg: arg}
		if te.Size == me.Size {
			e.Size = me.Size
			e.Op = tableFixedCopy
			if me.Kind == 1 {
				e.Op = tableFixedBool
			}
			tableFixedPush(c, e)
		} else if te.Size < me.Size && me.Size <= 8 {
			e.Size = te.Size
			e.DstSize = uint8(me.Size)
			e.Op = tableFixedWiden
			tableFixedPush(c, e)
		} else {
			c.unlawful = 1
		}
	}
}

func tableFixedCompile(theirs tableFixedLayoutView, myLayout []byte, dst []TableFixedDst, plan []TableFixedEntry, report *TableReport) int32 {
	if len(plan) == 0 {
		return -1
	}
	// THE READER'S OWN LAYOUT, and a failure to parse it owes its OWN name and
	// not plan_too_large: -2 is that, -1 is the plan storage (reference fix 3).
	mine, why := tableFixedParseLayout(myLayout)
	if why != "" {
		return -2
	}
	// THE WRITER'S RECORD IS THE BOUND ON EVERY ENTRY (§5.2): the root's
	// declared size, taken from the layout this plan is compiled against.
	c := tableFixedCompiler{plan: plan, capacity: int32(len(plan)), report: report,
		record: tableFixedEntryAt(theirs, 0).Size}
	tableFixedMatchChildren(&c, theirs, 0, 0, mine, 0, dst, 0, tableFixedNoGuard, 0, true)
	// ONE ENTRY PAST THE WRITER'S RECORD REFUSES THE PLAN WHOLE, by its own
	// name: -3 is layout_record_too_large, -2 the reader's own layout, -1 the
	// plan storage.
	if c.tooLarge {
		return -3
	}
	if c.unlawful != 0 {
		return -1 - int32(c.unlawful)
	}
	if c.overflow {
		return -1
	}
	laneOf := func(e TableFixedEntry) uint32 {
		if e.Op == tableFixedBool || e.Size <= 1 {
			return 1
		}
		return e.Size
	}
	lanes := make([]uint32, c.count)
	plain := make([]bool, c.count)
	out := int32(0)
	for i := range c.count {
		if out > 0 && plan[out-1].Op == plan[i].Op && tableFixedRuns(plan[i].Op) &&
			plain[out-1] && plan[i].DstSize == 0 &&
			lanes[out-1] == laneOf(plan[i]) &&
			plan[out-1].Guard == plan[i].Guard && plan[out-1].Arg == plan[i].Arg &&
			plan[out-1].ArgW == plan[i].ArgW && plan[out-1].Meta == plan[i].Meta &&
			plan[out-1].Aux == 0 && plan[i].Aux == 0 &&
			plan[out-1].Guard2 == plan[i].Guard2 && plan[out-1].Arg2 == plan[i].Arg2 &&
			plan[out-1].ArgW2 == plan[i].ArgW2 &&
			plan[out-1].GuardIndex == plan[i].GuardIndex && plan[out-1].GuardCount == plan[i].GuardCount &&
			plan[out-1].Src+plan[out-1].Size == plan[i].Src &&
			plan[out-1].Dst+plan[out-1].Size == plan[i].Dst {
			plan[out-1].DstSize = uint8(lanes[out-1])
			plan[out-1].Size += plan[i].Size
			continue
		}
		plan[out] = plan[i]
		lanes[out] = laneOf(plan[i])
		plain[out] = plan[i].DstSize == 0
		out++
	}
	// THE PARTITION, same as the identity builder above: the walk pushes
	// guarded and unguarded entries in field order, and a field past a union
	// would land behind a guarded one. §5.9 item 42 owes the order on this
	// path too, and the lineage plans below are compiled here, so they are
	// partitioned by construction. The returned count's plan states its split
	// at the first guarded index (docs/FIXED-FORM-ALGORITHM.md §4.1), which
	// tableFixedRun derives once (§4.4).
	tableFixedPartition(plan, out)
	return out
}

// tableFixedHole is one dst range the winning plan does not land. Load copies
// declared defaults into exactly these, from one Reset image. Identity's list
// on Go is ABI padding and unselected union arms.
type tableFixedHole struct {
	Off, Size uint32
}

func tableFixedLand(cover []byte, off, n uint32) {
	if n == 0 {
		return
	}
	end := uint32(len(cover))
	if off >= end {
		return
	}
	last := off + n
	last = min(last, end)
	for i := off; i < last; i++ {
		cover[i] = 1
	}
}

// tableFixedHoles is the complement of the unguarded dest writes. Guarded
// entries (union arms, compiled tag consts) are not always written, so they
// stay holes and keep the defaults. The write sizes match tableFixedRun.
func tableFixedHoles(plan []TableFixedEntry, count int32, dstSize uint32) []tableFixedHole {
	if dstSize == 0 {
		return nil
	}
	cover := make([]byte, dstSize)
	for i := range count {
		p := plan[i]
		if p.Guard != tableFixedNoGuard {
			continue
		}
		switch p.Op {
		case tableFixedCopy, tableFixedBool, tableFixedTag:
			tableFixedLand(cover, p.Dst, p.Size)
		case tableFixedConst:
			n := p.Size
			if p.Meta != 0 {
				n = uint32(p.Meta)
			}
			tableFixedLand(cover, p.Dst, n)
		case tableFixedCount:
			tableFixedLand(cover, p.Dst, 4)
		case tableFixedText:
			tableFixedLand(cover, p.Dst, 4)
			tableFixedLand(cover, p.Aux, p.Size)
		case tableFixedWiden:
			tableFixedLand(cover, p.Dst, uint32(p.DstSize))
		case tableFixedWidenF:
			tableFixedLand(cover, p.Dst, 8)
		case tableFixedOrdinal:
			n := uint32(4)
			if p.DstSize == 1 || p.DstSize == 2 || p.DstSize == 8 {
				n = uint32(p.DstSize)
			}
			tableFixedLand(cover, p.Dst, n)
		}
	}
	var holes []tableFixedHole
	i := uint32(0)
	for i < dstSize {
		if cover[i] != 0 {
			i++
			continue
		}
		j := i + 1
		for j < dstSize && cover[j] == 0 {
			j++
		}
		holes = append(holes, tableFixedHole{Off: i, Size: j - i})
		i = j
	}
	return holes
}

// ---- THE LINEAGE, AS STATIC DATA (docs/FIXED-FORM-ALGORITHM.md §5) ----------
//
// A fixed table reads BACKWARD and never forward. A file is matched on the
// eight bytes of its header's hash against the lineage the BUILD laid down, and
// the layout it carries is held to a BYTE COMPARISON against the bytes the lock
// recorded — never walked. A hash the lineage does not hold is layout_unknown
// (a layout this build's lineage does not hold; layout_newer is reserved until
// the lineage proves direction, SPEC-TABLES §21.3); a hash it holds below the
// floor is layout_unsupported (upgrade the client). Those are the operator's
// two distinct answers.

// TableFixedKnownLayout is one locked layout: the wire hash a file is matched
// on, the layout bytes verbatim with its byte length BESIDE the pointer, and
// the RECORD SIZE taken from the lock and never from the file. The members are
// §5.9 #19's: hash, layout, layout_bytes, record_bytes, in that order.
type TableFixedKnownLayout struct {
	Hash        uint64
	Layout      []byte
	LayoutBytes int
	Record      int64
}

// tableFixedLineagePlan is one older entry's plan, laid down once from the
// LOCK'S bytes. Unknown is the COMPILE census: a writer field no reader field
// names is counted ONCE PER ENDPOINT and never per record (§5.4), and on a
// lawful lineage it is zero.
type tableFixedLineagePlan struct {
	Entries []TableFixedEntry
	Count   int32
	Unknown int32
	Why     string
}

func tableFixedSelect(known []TableFixedKnownLayout, hash uint64) int32 {
	for i := range known {
		if known[i].Hash == hash {
			return int32(i)
		}
	}
	return -1
}

// tableFixedRefuseHash is the two refusals that report the FILE'S hash and
// nothing else (§5.3).
func tableFixedRefuseHash(report *TableReport, reason string, hash uint64) int64 {
	report.LayoutHash = hash
	return tableFixedRefuse(report, reason)
}

// tableFixedLineagePlans compiles one plan per lineage entry from THE LOCK'S
// layout bytes, at package initialization — nothing compiles on the load path,
// and there is no cache to miss (§5.2, §5.8 row 3). The identity entry keeps a
// nil plan: the baked one answers it.
func tableFixedLineagePlans(known []TableFixedKnownLayout, myLayout []byte, dst []TableFixedDst, own uint64) []tableFixedLineagePlan {
	out := make([]tableFixedLineagePlan, len(known))
	for i := range known {
		if known[i].Hash == own {
			continue
		}
		parsed, why := tableFixedParseLayout(known[i].Layout)
		if why != "" {
			// A lineage entry that is not a layout is a bug in the LOCK, not a
			// wire event; the reader still owes a name rather than a panic.
			out[i].Why = TableRefuseLayoutMalformed.Error()
			continue
		}
		for room := 256; ; room *= 4 {
			plan := make([]TableFixedEntry, room)
			var census TableReport
			made := tableFixedCompile(parsed, myLayout, dst, plan, &census)
			if made == -2 {
				out[i].Why = TableRefuseLayoutMalformed.Error()
				break
			}
			if made == -3 {
				out[i].Why = TableRefuseLayoutRecordTooLarge.Error()
				break
			}
			if made == -4 {
				out[i].Why = TableRefuseKindMismatch.Error()
				break
			}
			if made < 0 {
				if room >= 1<<18 {
					out[i].Why = TableRefusePlanTooLarge.Error()
					break
				}
				continue
			}
			out[i] = tableFixedLineagePlan{
				Entries: plan[:made],
				Count:   made,
				Unknown: census.Unknown,
			}
			break
		}
	}
	return out
}

// A REFUSAL BY NAME HAS COUNTERS ALL ZERO (§5.3's joint table). A no_layout
// found mid-batch must not carry record 0's counters out with it, and a report
// a caller reuses must not keep a refusal that is no longer true. The FILE'S
// hash survives, because the two refusals that report it set it first.
func tableFixedRefuse(report *TableReport, reason string) int64 {
	hash := report.LayoutHash
	*report = TableReport{}
	report.LayoutHash = hash
	report.Verdict = TableOpenRefused
	report.FixedRaised = true
	report.Reason = reason
	return -1
}

func tableFixedOverlay(ptr unsafe.Pointer, n uintptr) []byte {
	return unsafe.Slice((*byte)(ptr), n)
}

func tableFixedOverlayOf[T any](p *T) []byte { return tableFixedOverlay(unsafe.Pointer(p), unsafe.Sizeof(*p)) }
`
}
