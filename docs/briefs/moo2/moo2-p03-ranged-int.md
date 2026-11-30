tier: pro
PATHS: internal/codegen/moo2/slot_p03-ranged-int.go, internal/codegen/moo2/runtime/slot_p03-ranged-int.moo, internal/codegen/moo2/slot_p03-ranged-int_test.go, compiler/carries_moo2_p03-ranged-int.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_moo2 -v -count=1 -run "^TestSlot_Moo2_P03RangedInt(|NegativeControl)$" ./internal/codegen/moo2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_moo2 -v -count=1 -run "^TestSlot_Moo2_P03RangedInt(|NegativeControl)$" ./internal/codegen/moo2/'
TAGS: lang=moo2 slot=p03-ranged-int surface=packet wave=secondary

# moo2-p03-ranged-int

## THE REPOSITORY

mas-bandwidth/schema — the `moo2` code generation target. The target is
registered as `--lang moo2` behind `//go:build schema_leg_moo2`
(compiler/target_moo2.go) and emits Moo 1.3.0 scripts (`.moo`) plus their
runtime from `internal/codegen/moo2` (see docs/PORT-MOO2.md). The generated
scripts are written in Moo 1.3.0, whose language is specified under
`docs/lang/moo/` (README.md, DESIGN.md, DETERMINISM.md, PATCHES.md): read those
four pages before you write any generated codec or any runtime code, and read
docs/PORT-MOO2.md for the target's file layout, naming, storage mapping and
harness.

The foundation (`internal/codegen/moo2/moo2.go` and
`internal/codegen/moo2/runtime.moo`) already carries `bool` and bare
`uint8..uint64` (plus `bits(N)`) on the packet wire, and `bool` plus
`uint8..uint64` scalars on the Form-1 table framing. The four files this card
edits are pre-wired and exist, returning an unimplemented verdict at base. Fill
them in place; do not add, rename or move any file outside the four named in
PATHS.

## THE STANDARD

Follow docs/PORT-MOO2.md for how a slot is built: one emitter half, one runtime
module, one test, one carry declaration, all pre-wired and filled in place. The
wire is the oracle's, not the shape's: implement the encoding exactly as the
algorithm pages state it, and let the shared oracle decide.

Read the oracle fixtures from testdata/ at test time (the `readFixture`
helper); never hardcode fixture bytes into the generated code, the runtime, or
the test. The generated codec and the runtime must be byte-deterministic
(docs/SPEC.md §6.1; docs/PACKET-WIRE-ALGORITHM.md §4), and the arithmetic runs
on Moo's number model — Q48.16 fixed point, no NaN, no infinity inside the VM
(docs/lang/moo/DESIGN.md "Boundary"; docs/lang/moo/DETERMINISM.md item 18) —
never on platform libm.

This slot's spec is docs/SPEC.md §4.3 (ranged integers) and docs/PACKET-WIRE-ALGORITHM.md §2.1 (bits_required), §2.4 (WRITE_SCALAR) and §3.2 (GET_RANGED).

The behaviour to implement, and to hold in the oracle:

- bits_required = 0 iff min==max else bitlen(max-min), in the range's own width.
- Write offset = unsigned(value)-unsigned(min) via PUT_GROUPS32, low group first.
- Read refuses iff offset > unsigned(max)-unsigned(min); reject, never clamp.
- Unsigned domain end to end (ranges crossing zero, spans > 2^31). Degenerate range: zero bits, a failed stream still refuses.

## THE TASK

Implement the slot end to end.

1. Emitter half — `internal/codegen/moo2/slot_p03-ranged-int.go`. Replace the
   `registerSlot("p03-ranged-int", ...)` hook with the `ir.Unit` walk for ranged integer fields and
   the emission of its `.moo` codec into `Generate`. Refuse every construct
   the slot does not carry, by name, so a unit that uses it answers a named
   refusal rather than a silent skip.
2. Runtime module — `internal/codegen/moo2/runtime/slot_p03-ranged-int.moo`. Provide
   the Moo 1.3.0 functions the generated codec calls (PUT_RANGED/GET_RANGED over the unsigned domain with the reject-never-clamp read), emitted
   byte-identically beside every unit, using only Moo 1.3.0's standard
   library and the foundation runtime (`runtime.moo`).
3. Test — `internal/codegen/moo2/slot_p03-ranged-int_test.go`, behind
   `//go:build schema_leg_moo2`, exposing `TestSlot_Moo2_P03RangedInt` and
   `TestSlot_Moo2_P03RangedIntNegativeControl`. Generate the corpus fixture from the
   declared schema, run it under `moo2run`, and compare the decoded bytes and
   verdict against the oracle.
4. Carry declaration — `compiler/carries_moo2_p03-ranged-int.go`. Add one
   `registerCarried("moo2", ...)` call naming the constructs this slot carries
   (compiler/carries.go), behind `//go:build schema_leg_moo2`.

Positive round-trip: testdata/wire/bench_ints.bin/.bits; examples/Types.schema; examples/Degenerate.schema.

Refusals: all-ones offset above the span; ranged count outside [Min,N].

NegativeControl: set every bit of a small ranged field (offset above span) in a temp copy; the read must refuse.

## PUBLIC TEXT

Ranged integers encode value minus min in bits_required(min,max) bits, in the unsigned domain end to end, low group first. The read rejects, never clamps, an offset above the span; a degenerate range costs zero bits and a failed stream still refuses.

## REPORT

When the slot is done, report the DONE-WHEN command exiting 0 and list the
edited files in PATHS.
