package gotable

// THE ROADMAP'S BOUNDS, ORDINAL AND NORMALISATION ROWS ON THE GO LEG
// (docs/roadmap.sexp node `fixed-tables`, ROADMAP.md "NEW Fixed Tables"). Law:
// docs/SPEC-TABLES.md §3.4 (the fixed form), docs/FIXED-FORM-ALGORITHM.md §5.4
// (the read-side bounds pass) and docs/FIXED-FORM-VERSIONING-TESTS.md (the
// hostile half of C1/C2/C7, the exact-once clamp counts). One subtest per task
// id, table-driven, t.Parallel() first.
//
// NOTHING HERE SHELLS OUT, so every subtest RUNS under a bare
// `go test ./internal/codegen/gotable/ -run TestFixedRoadmapGoT06Bounds` and
// under the leg gates: the read-side bounds are read off the emitted Go this
// leg lays down (TFixedBoundsBody), and the runtime ops a compiled plan runs
// (tableFixedCount, tableFixedBool, tableFixedTagAt, tableFixedOrdinal) are
// read off the emitted runtime's own case bodies.

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/ir"
)

func TestFixedRoadmapGoT06Bounds(t *testing.T) {
	t.Parallel()
	tests := []struct {
		id  string
		run func(t *testing.T)
	}{
		{"go/C7", t06GoC7},
		{"go/R30", t06GoR30},
		{"go/C9", t06GoC9},
		{"go/C10", t06GoC10},
		{"go/R31", t06GoR31},
		{"go/C12", t06GoC12},
		{"go/C13", t06GoC13},
		{"go/R17", t06GoR17},
		{"go/C1", t06GoC1},
		{"go/C2", t06GoC2},
	}
	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			t.Parallel()
			tc.run(t)
		})
	}
}

// t06ClampBody is the emitted read-side bounds body for a fixed root, the
// straight-line Go §3.4 and §5.4 lay down after the copy.
func t06ClampBody(t *testing.T, src string) string {
	t.Helper()
	body := funcSource(src, "func TFixedBoundsBody(")
	if body == "" {
		t.Fatal("the leg emitted no TFixedBoundsBody; the read-side bounds pass is absent")
	}
	return body
}

// ---- go/C7 "ranged scalar clamp" --------------------------------------------

// t06GoC7 holds C7 to the emitted bounds pass: a ranged scalar's declared min
// and max, and both ends clamp and count. docs/SPEC-TABLES.md §3.4: the fixed
// form carries a ranged scalar's min and max, and the read-side pass holds the
// landed value to them. docs/FIXED-FORM-VERSIONING-TESTS.md "the range clamp
// across versions (C7's cross-version half; the hostile half stays)": the clamp
// is straight-line over storage, so the identity plan and a compiled plan use
// the same numbers.
func t06GoC7(t *testing.T) {
	src := t02GoEmit(t, unitFrom(t, `package probe

fixed table T
{
    x int32 | min = -5, max = 5
}
`))
	body := t06ClampBody(t, src)
	t02GoHas(t, t02GoNorm(body),
		"if value.X < -5 || value.X > 5 { (*over)++ }",
		"C7 a ranged scalar past either declared end runs over, and the load refuses")
}

// ---- go/R30 "compressed float rides as the float" ---------------------------

// t06GoR30 holds R30's fixed-write, digest and clamp clauses. docs/SPEC-TABLES.md
// §3.4: "it rides as the float, not as a quantized index";
// docs/FIXED-FORM-VERSIONING-TESTS.md §cfloat_res_refine: "the resolution is in
// the DEFINITIONS DIGEST ('Q', bill §13), so the wire hash moves when the step
// does". In the fixed form the stored value is the float32 itself, min/max are
// the reader's bounds the clamp uses, and resolution is a 'Q' row of the digest.
//
// The title's three widening clauses — "finer widens", "coarser refuses by
// name", "dropping the triple widens" — are the LOCK's monotone law held by
// internal/lockfile/cfloatrange_test.go (a package this card's PATHS do not
// cover and this gate does not run), and "fp-contract off on every leg" is a
// build discipline in make/golang.mk, not a value a unit read lands; they are
// filed `unknown` on this card, not asserted here, exactly as the C leg's
// identical title is (internal/codegen/ctable/fixedroadmap_t06_test.go:236).
func t06GoR30(t *testing.T) {
	u := unitFrom(t, `package probe

fixed table T
{
    q float32 = 0.0 | min = 0.0, max = 1.0, resolution = 0.01
}
`)
	st := t02GoRoot(t, u)
	// Keep the frozen v1 byte assertion explicitly in its recorded scheme.
	legacy := ir.TableFixedDefinitionsDigestLegacy(st)
	if len(legacy) != 26 || legacy[0] != 'R' || legacy[17] != 'Q' {
		t.Errorf("R30: legacy compressed-float digest lacks its R/Q rows: % x", legacy)
	}
	// Current rows are framed and path-addressed. A resolution-only refinement
	// of the same checked writer must still move its v2 digest.
	d := ir.TableFixedDefinitionsDigest(st)
	version, err := ir.TableFixedDefinitionsDigestVersion(d)
	if err != nil || version != 2 {
		t.Fatalf("R30: current digest scheme = %d, %v", version, err)
	}
	refined := unitFrom(t, `package probe
fixed table T { q float32 = 0.0 | min = 0.0, max = 1.0, resolution = 0.005 }
`)
	if bytes.Equal(d, ir.TableFixedDefinitionsDigest(refined.Tables["T"])) {
		t.Error("R30: resolution-only refinement did not move the current digest")
	}
	src := t02GoEmit(t, u)
	// THE FIXED FORM STORES THE FLOAT'S BITS, the variable form beside it
	// quantizes the same field onto its step count — one unit, two encodings,
	// and the fixed form's is the raw float (docs/SPEC-TABLES.md §3.4: "it rides
	// as the float, not as a quantized index"). putf32 is the float's own bits;
	// the message stream's quantizing shape is the variable encoding and is
	// nowhere in this write.
	write := funcSource(src, "func TFixedWriteBody(")
	if write == "" {
		t.Fatal("R30: the leg emitted no TFixedWriteBody; the fixed form's write is absent")
	}
	t02GoHas(t, t02GoNorm(write), "tableFixedPutF32(b[0:], value.Q)",
		"R30 the fixed write stores the float32 itself with putf32, never a quantized index")
	if strings.Contains(write, "tableMessage") || strings.Contains(write, "SerializeBits") {
		t.Error("R30: the fixed write quantizes the compressed float, so it no longer rides as the float")
	}
	body := t06ClampBody(t, src)
	t02GoHas(t, t02GoNorm(body),
		"if value.Q < 0.0 || value.Q > 1.0 { (*over)++ } else if value.Q == 0 { value.Q = 0 }",
		"R30 the compressed float is held to its min/max, the bounds following the float")
}

// ---- go/C9 "union tag past arms → None" -------------------------------------

// t06GoC9 holds C9 to the emitted bounds pass over a union: a tag past the arm
// count lands the union's None and counts. docs/SPEC-TABLES.md §3.4 and
// FIXED-FORM-VERSIONING-TESTS.md (the remap of an unknown variant to None, the
// hostile half of the ordinal rows).
func t06GoC9(t *testing.T) {
	src := t02GoEmit(t, unitFrom(t, `package probe

union Pick
{
    a int32
    b int32
}

fixed table T
{
    p Pick
}
`))
	body := t06ClampBody(t, src)
	t02GoHas(t, t02GoNorm(body),
		"if uint32(value.P.Type) > 2 { (*over)++ }",
		"C9 a union tag past the arm count runs over, and the load refuses")
}

// ---- go/C10 "enum ordinal past top → None" ----------------------------------

// t06GoC10 holds C10 to the emitted bounds pass over an enum: an ordinal past
// the enum's top value lands None and counts. docs/SPEC-TABLES.md §3.4.
func t06GoC10(t *testing.T) {
	src := t02GoEmit(t, unitFrom(t, `package probe

enum Tier
{
    Bronze
    Silver
    Gold
}

fixed table T
{
    tier Tier
}
`))
	body := t06ClampBody(t, src)
	t02GoHas(t, t02GoNorm(body),
		"if uint64(value.Tier) > 3 { (*over)++ }",
		"C10 an enum ordinal past the enum's top value runs over, and the load refuses")
}

// ---- go/R31 "full-width lanes" ----------------------------------------------

// t06GoR31 holds R31's runtime clauses in the emitted runtime text: the guard
// compares at the tag's own width and never at its first byte, so a foreign
// 0x0101 at a two-byte tag is not arm 1 (held end-to-end by
// fixedguard_test.go's TestFixedGuardIsComparedAtItsFullWidth); the ordinal
// op's own read is the 64-bit tableFixedTagAt at p.Size, so an eight-byte
// ordinal keeps its top four bytes and never goes through a 32-bit temporary;
// and the remap pool is as long as the WRITER's variant count, refusing by name
// past its u16 length word. docs/SPEC-TABLES.md §3.4,
// docs/FIXED-FORM-ALGORITHM.md §1.2, §5.2, §5.4, §5.9 item 42.
//
// The title's "arg/arg2 full width" clause is the C leg's TWO-lane guard
// (uint64_t arg; uint64_t arg2; internal/codegen/ctable/fixedroadmap_t06_test.go:325).
// This leg's static plan has ONE ordinal lane — TableFixedEntry.Arg is a uint32
// and there is no second lane (fixedruntime.go:64-67) — so the title's shape is
// not on this leg and that clause is filed `unknown`, not asserted here. What
// the leg does carry, the compare at the tag's own width through ArgW and the
// 64-bit temporary, is asserted below and end-to-end.
func t06GoR31(t *testing.T) {
	rt := t02GoNorm(tableFixedRuntimeForFloat(true))
	t02GoHas(t, rt, "func tableFixedTagAt(src []byte, at uint32, w uint8) uint64",
		"R31 the guard load returns a 64-bit temporary")
	t02GoHas(t, rt, "n := tableFixedArgWidth(w)", "R31 the guard reads at its own width, clamped")
	// THE ORDINAL OP'S OWN READ, not a comment beside it: §1.2 has an ordinal
	// ride at 1, 2, 4 or 8 bytes, so the op loads tableFixedTagAt at p.Size (a
	// uint64) and never tableFixedGet32. Read through a 32-bit temporary an
	// eight-byte ordinal loses its top four bytes, so a forged 0x1_0000_0001
	// would land as 1 instead of past the writer's set. Asserted inside the
	// ordinal case so a width change at the op is red by name.
	ord := t02GoBlock(t, rt, "case tableFixedOrdinal:", "case tableFixedWiden:")
	t02GoHas(t, ord, "raw := tableFixedTagAt(src, p.Src, uint8(p.Size))",
		"R31 the ordinal op loads a 64-bit temporary at the ordinal's own width")
	if strings.Contains(ord, "tableFixedGet32") {
		t.Error("R31: the ordinal op goes through a 32-bit temporary, so an eight-byte ordinal loses its top four bytes")
	}
	t02GoHas(t, rt, "const tableFixedRemapMax uint32 = 0xFFFF",
		"R31 the remap pool's length word is 16 bits, so the table is as long as the writer's variant count")
	t02GoHas(t, rt, "if n > tableFixedRemapMax {", "R31 a writer's variant count past the length word refuses")
	// THE LENGTH IS THE WRITER'S VARIANT COUNT (§5.2), not the reader's and never
	// a fixed 255: the pool's n is te.Children, the WRITER's child count, and the
	// table is built and laid at that length.
	t02GoHas(t, rt, "n := te.Children", "R31 the remap table's length is the writer's variant count")
	t02GoHas(t, rt, "m := make([]uint16, n)", "R31 the remap table is built at the writer's variant count")
	t02GoHas(t, rt, "e.Aux = tableFixedLayTable(c, m, int32(n))", "R31 the writer-counted table rides the ordinal entry")
}

// ---- go/C12 "bool byte != 0" ------------------------------------------------

// t06GoC12 holds C12 to the bool rule in the emitted runtime: a bool byte
// other than 0 or 1 refuses wire_damaged before any destination byte
// (docs/FIXED-FORM-ALGORITHM.md §4.5). (Also held end-to-end by
// TestFixedFormHostileBoolByte.)
func t06GoC12(t *testing.T) {
	t02GoHas(t, t02GoNorm(tableFixedRuntimeForFloat(true)),
		"if src[p.Src+k] > 1 { return TableRefuseWireDamaged.Error() }",
		"C12 a bool byte other than 0 or 1 refuses")
}

// ---- go/C13 "present flag byte != 0" ----------------------------------------

// t06GoC13 holds C13 to the present byte: an optional field's present flag is
// emitted as a tableFixedBool op, so the same nonzero-is-true normalisation
// applies to it. docs/SPEC-TABLES.md §3.4, §3.
func t06GoC13(t *testing.T) {
	src := t02GoEmit(t, unitFrom(t, `package probe

fixed table T
{
    v ?int32
}
`))
	t02GoHas(t, src, "Op: tableFixedBool} // v present",
		"C13 the present flag rides the bool op, so a byte other than 0 or 1 refuses")
}

// ---- go/R17 "normalises and counts nothing" ---------------------------------

// t06GoR17 holds R17: a bool or present byte that is not 0/1 refuses in the
// pre-scan, and the run's bool op moves no counter.
func t06GoR17(t *testing.T) {
	scan := t02GoNorm(funcSource(tableFixedRuntimeForFloat(true), "func tableFixedTextRefusal("))
	if !strings.Contains(scan, "case tableFixedBool:") || !strings.Contains(scan, "return TableRefuseWireDamaged.Error()") {
		t.Error("R17: the pre-scan does not refuse a bool byte other than 0 or 1")
	}
	run := t02GoNorm(funcSource(tableFixedRuntimeForFloat(true), "func tableFixedRun("))
	if strings.Contains(t02GoBlock(t, run, "case tableFixedTag, tableFixedBool:", "case tableFixedCount:"), "report.") {
		t.Error("R17: the bool op moves a counter")
	}
}

// ---- go/C1 "count clamp v<0", rewritten to the refusal -----------------------

// t06GoC1 holds C1's hostile half: a count word below zero REFUSES
// `count_over_bound`. The OWNER RULE (2026-10-15) replaced the count clamp with
// a named refusal (docs/SPEC-TABLES.md §3.4, docs/FIXED-FORM-ALGORITHM.md
// §4.5). The count op reads a 32-bit word and refuses a value past the plan's
// bound before any destination byte is written.
func t06GoC1(t *testing.T) {
	rt := t02GoNorm(tableFixedRuntimeForFloat(true))
	countCase := funcSource(rt, "func tableFixedTextRefusal(")
	if countCase == "" {
		t.Fatal("C1: total pre-scan is not emitted")
	}
	t02GoHas(t, countCase, "if v < 0 || int64(v) < int64(p.Min) || v > int32(p.Size)", "C1 a count below zero or past the bound refuses")
	t02GoHas(t, countCase, "return TableRefuseCountOverBound.Error()", "C1 the refusal is named count_over_bound")
}

// ---- go/C2 "count clamp v>Max", rewritten to the refusal ---------------------

// t06GoC2 holds C2's hostile half: a count word above the declared maximum
// REFUSES `count_over_bound`. docs/SPEC-TABLES.md §3.4: a counted array's bound
// is the declared maximum and a count past it is refused by name.
func t06GoC2(t *testing.T) {
	rt := t02GoNorm(tableFixedRuntimeForFloat(true))
	countCase := funcSource(rt, "func tableFixedTextRefusal(")
	if countCase == "" {
		t.Fatal("C: total pre-scan is not emitted")
	}
	t02GoHas(t, countCase, "if v < 0 || int64(v) < int64(p.Min) || v > int32(p.Size)", "C2 a count past the max refuses")
	t02GoHas(t, countCase, "return TableRefuseCountOverBound.Error()", "C2 the refusal is named count_over_bound")
}
