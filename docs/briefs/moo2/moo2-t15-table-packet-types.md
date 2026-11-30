tier: pro
PATHS: internal/codegen/moo2/slot_t15-table-packet-types.go, internal/codegen/moo2/runtime/slot_t15-table-packet-types.moo, internal/codegen/moo2/slot_t15-table-packet-types_test.go, compiler/carries_moo2_t15-table-packet-types.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_moo2 -v -count=1 -run "^TestSlot_Moo2_T15TablePacketTypes(|NegativeControl)$" ./internal/codegen/moo2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_moo2 -v -count=1 -run "^TestSlot_Moo2_T15TablePacketTypes(|NegativeControl)$" ./internal/codegen/moo2/'
TAGS: lang=moo2 slot=t15-table-packet-types surface=table wave=secondary

# moo2-t15-table-packet-types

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

This slot's spec is docs/SPEC-TABLES.md §3 (the wire, packet-typed fields) and docs/PACKET-WIRE-ALGORITHM.md inside.

The behaviour to implement, and to hold in the oracle:

- Embedded packet value is bit-packed LSB-first with packet refusals unchanged.
- Following table fields resume at the table position after the packet value, never a guessed boundary.

## THE TASK

Implement the slot end to end.

1. Emitter half — `internal/codegen/moo2/slot_t15-table-packet-types.go`. Replace the
   `registerSlot("t15-table-packet-types", ...)` hook with the `ir.Unit` walk for packet-typed table fields and
   the emission of its `.moo` codec into `Generate`. Refuse every construct
   the slot does not carry, by name, so a unit that uses it answers a named
   refusal rather than a silent skip.
2. Runtime module — `internal/codegen/moo2/runtime/slot_t15-table-packet-types.moo`. Provide
   the Moo 1.3.0 functions the generated codec calls (the embedded packet bitstream inside a table body with packet refusals unchanged), emitted
   byte-identically beside every unit, using only Moo 1.3.0's standard
   library and the foundation runtime (`runtime.moo`).
3. Test — `internal/codegen/moo2/slot_t15-table-packet-types_test.go`, behind
   `//go:build schema_leg_moo2`, exposing `TestSlot_Moo2_T15TablePacketTypes` and
   `TestSlot_Moo2_T15TablePacketTypesNegativeControl`. Generate the corpus fixture from the
   declared schema, run it under `moo2run`, and compare the decoded bytes and
   verdict against the oracle.
4. Carry declaration — `compiler/carries_moo2_t15-table-packet-types.go`. Add one
   `registerCarried("moo2", ...)` call naming the constructs this slot carries
   (compiler/carries.go), behind `//go:build schema_leg_moo2`.

Positive round-trip: tables/messages and the testdata/wire goldens of the embedded type.

Refusals: NaN inside the embedded packet; packet truncated mid-value.

NegativeControl: flip a float to NaN inside the embedded packet copy; the table read refuses.

## PUBLIC TEXT

Packet-typed table fields carry an embedded packet value bit-packed LSB-first with the packet refusals unchanged; following fields resume at the table position after the value, never a guessed boundary.

## REPORT

When the slot is done, report the DONE-WHEN command exiting 0 and list the
edited files in PATHS.
