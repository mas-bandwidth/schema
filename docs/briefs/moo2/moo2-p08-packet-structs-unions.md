tier: pro
PATHS: internal/codegen/moo2/slot_p08-packet-structs-unions.go, internal/codegen/moo2/runtime/slot_p08-packet-structs-unions.moo, internal/codegen/moo2/slot_p08-packet-structs-unions_test.go, compiler/carries_moo2_p08-packet-structs-unions.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_moo2 -v -count=1 -run "^TestSlot_Moo2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/moo2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_moo2 -v -count=1 -run "^TestSlot_Moo2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/moo2/'
TAGS: lang=moo2 slot=p08-packet-structs-unions surface=packet wave=secondary

# moo2-p08-packet-structs-unions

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

This slot's spec is docs/SPEC.md §4.8 (unions) and docs/PACKET-WIRE-ALGORITHM.md §2.2 (WRITE_ITEM, if/else), §2.6 (union, write), §3.1 (READ_ITEM) and §3.5 (union, read).

The behaviour to implement, and to hold in the oracle:

- Nested type reads/writes in place at the current bit offset.
- if/else: branch costs no bits; reader reads the taken side and ZEROES the other recursively.
- Union: tag via PUT_RANGED in bits_required(0,variant_count) (None=0), then only the selected arm; void arm = tag alone; empty union zero bits.
- Read: tag above count refuses; selected arm constructed with declared defaults on EVERY selection; unselected arms not rewritten.

## THE TASK

Implement the slot end to end.

1. Emitter half — `internal/codegen/moo2/slot_p08-packet-structs-unions.go`. Replace the
   `registerSlot("p08-packet-structs-unions", ...)` hook with the `ir.Unit` walk for nested types, if/else branches and unions and
   the emission of its `.moo` codec into `Generate`. Refuse every construct
   the slot does not carry, by name, so a unit that uses it answers a named
   refusal rather than a silent skip.
2. Runtime module — `internal/codegen/moo2/runtime/slot_p08-packet-structs-unions.moo`. Provide
   the Moo 1.3.0 functions the generated codec calls (in-place nested reads/writes, the recursive zero-fill of the untaken branch, and the tagged union selection), emitted
   byte-identically beside every unit, using only Moo 1.3.0's standard
   library and the foundation runtime (`runtime.moo`).
3. Test — `internal/codegen/moo2/slot_p08-packet-structs-unions_test.go`, behind
   `//go:build schema_leg_moo2`, exposing `TestSlot_Moo2_P08PacketStructsUnions` and
   `TestSlot_Moo2_P08PacketStructsUnionsNegativeControl`. Generate the corpus fixture from the
   declared schema, run it under `moo2run`, and compare the decoded bytes and
   verdict against the oracle.
4. Carry declaration — `compiler/carries_moo2_p08-packet-structs-unions.go`. Add one
   `registerCarried("moo2", ...)` call naming the constructs this slot carries
   (compiler/carries.go), behind `//go:build schema_leg_moo2`.

Positive round-trip: examples/Wire.schema; testdata/wire/probecollider.bin; examples/ArmDefaults.schema (byte 0x51); rigidbody_at_rest/moving if present.

Refusals: union tag variant_count+1; untaken if-side must read zeroes.

NegativeControl: set a union tag one above the count in a temp copy; refused.

## PUBLIC TEXT

Structs and unions: nested types read and write in place at the current bit offset; an if/else branch costs no bits and zeroes the untaken side; a union rides a ranged tag (None=0) then only the selected arm, with declared defaults on every selection and a tag above the count refused.

## REPORT

When the slot is done, report the DONE-WHEN command exiting 0 and list the
edited files in PATHS.
