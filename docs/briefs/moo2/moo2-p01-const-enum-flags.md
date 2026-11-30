tier: pro
PATHS: internal/codegen/moo2/slot_p01-const-enum-flags.go, internal/codegen/moo2/runtime/slot_p01-const-enum-flags.moo, internal/codegen/moo2/slot_p01-const-enum-flags_test.go, compiler/carries_moo2_p01-const-enum-flags.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_moo2 -v -count=1 -run "^TestSlot_Moo2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/moo2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_moo2 -v -count=1 -run "^TestSlot_Moo2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/moo2/'
TAGS: lang=moo2 slot=p01-const-enum-flags surface=packet wave=secondary

# moo2-p01-const-enum-flags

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

This slot's spec is docs/SPEC.md §4.3 (field types and their wire encodings: const, reserved, enum, flags) and docs/PACKET-WIRE-ALGORITHM.md §2.2 (WRITE_ITEM) and §2.4 (WRITE_SCALAR).

The behaviour to implement, and to hold in the oracle:

- const(V,N): emit V in exactly N bits; the reader refuses any value != V.
- reserved(N): emit 0; the reader refuses any nonzero reserved bit.
- enum: PUT_RANGED(ordinal,0,Max) with Max = variant count (None=0, dense from 1); the reader GET_RANGED so every value names a variant.
- flags: W raw bits (W = variant count or widened max); every pattern legal on read; the writer asserts value < 2^W when W<64.
- Field-order items in the bit stream: no ids, no padding unless the schema writes align.

## THE TASK

Implement the slot end to end.

1. Emitter half — `internal/codegen/moo2/slot_p01-const-enum-flags.go`. Replace the
   `registerSlot("p01-const-enum-flags", ...)` hook with the `ir.Unit` walk for const, reserved, enum and flags items and
   the emission of its `.moo` codec into `Generate`. Refuse every construct
   the slot does not carry, by name, so a unit that uses it answers a named
   refusal rather than a silent skip.
2. Runtime module — `internal/codegen/moo2/runtime/slot_p01-const-enum-flags.moo`. Provide
   the Moo 1.3.0 functions the generated codec calls (the const/reserved compare and the ranged enum ordinal over [0, Max]), emitted
   byte-identically beside every unit, using only Moo 1.3.0's standard
   library and the foundation runtime (`runtime.moo`).
3. Test — `internal/codegen/moo2/slot_p01-const-enum-flags_test.go`, behind
   `//go:build schema_leg_moo2`, exposing `TestSlot_Moo2_P01ConstEnumFlags` and
   `TestSlot_Moo2_P01ConstEnumFlagsNegativeControl`. Generate the corpus fixture from the
   declared schema, run it under `moo2run`, and compare the decoded bytes and
   verdict against the oracle.
4. Carry declaration — `compiler/carries_moo2_p01-const-enum-flags.go`. Add one
   `registerCarried("moo2", ...)` call naming the constructs this slot carries
   (compiler/carries.go), behind `//go:build schema_leg_moo2`.

Positive round-trip: examples/Wire.schema; testdata/wire/probe_header.bin/.bits; probearray.bin (Weapon enum); shipcreate_flags.bin.

Refusals: const mismatch in probe_header; nonzero reserved bits; enum ordinal above variant count in headroom.

NegativeControl: flip one const bit in a probe_header temp copy; the read must refuse.

## PUBLIC TEXT

Const, reserved, enum and flags: const emits its value in exactly N bits and refuses any other; reserved emits zero and refuses any nonzero bit; an enum rides a ranged ordinal over [0, variant count]; flags ride raw bits with every pattern legal on read. No ids and no padding in the bit stream unless align is written.

## REPORT

When the slot is done, report the DONE-WHEN command exiting 0 and list the
edited files in PATHS.
