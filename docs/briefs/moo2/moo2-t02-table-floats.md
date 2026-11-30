tier: pro
PATHS: internal/codegen/moo2/slot_t02-table-floats.go, internal/codegen/moo2/runtime/slot_t02-table-floats.moo, internal/codegen/moo2/slot_t02-table-floats_test.go, compiler/carries_moo2_t02-table-floats.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_moo2 -v -count=1 -run "^TestSlot_Moo2_T02TableFloats(|NegativeControl)$" ./internal/codegen/moo2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_moo2 -v -count=1 -run "^TestSlot_Moo2_T02TableFloats(|NegativeControl)$" ./internal/codegen/moo2/'
TAGS: lang=moo2 slot=t02-table-floats surface=table wave=secondary

# moo2-t02-table-floats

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

This slot's spec is docs/SPEC-TABLES.md §3 (the wire, floats) and §4, plus the §22.2 elision table.

Note the elision rule, stated here because older digests got it wrong: per the §22.2 elision table, a non-optional table field holding its declared default DOES elide on the Form-1 wire. A plain float elides when its bit pattern equals the default's (a -0 against a +0 default rides, bit pattern as held); a compressed float elides when its value equals the default (-0 counts as +0 there). Do not copy any stale sentence that says defaults never elide.

The behaviour to implement, and to hold in the oracle:

- Table float encoding with the non-finite rule: NaN, signalling NaN and each infinity refused; -0/subnormals bit-exact.
- Defaults initialize storage. Elision is per the §22.2 table: a plain float whose bit pattern equals its default is elided (-0 against a +0 default rides, bit pattern as held); a compressed float elides when its value equals the default (-0 counts as +0 there).

## THE TASK

Implement the slot end to end.

1. Emitter half — `internal/codegen/moo2/slot_t02-table-floats.go`. Replace the
   `registerSlot("t02-table-floats", ...)` hook with the `ir.Unit` walk for table float fields and
   the emission of its `.moo` codec into `Generate`. Refuse every construct
   the slot does not carry, by name, so a unit that uses it answers a named
   refusal rather than a silent skip.
2. Runtime module — `internal/codegen/moo2/runtime/slot_t02-table-floats.moo`. Provide
   the Moo 1.3.0 functions the generated codec calls (the finite check on the raw float pattern and the §22.2 elision test for plain and compressed floats), emitted
   byte-identically beside every unit, using only Moo 1.3.0's standard
   library and the foundation runtime (`runtime.moo`).
3. Test — `internal/codegen/moo2/slot_t02-table-floats_test.go`, behind
   `//go:build schema_leg_moo2`, exposing `TestSlot_Moo2_T02TableFloats` and
   `TestSlot_Moo2_T02TableFloatsNegativeControl`. Generate the corpus fixture from the
   declared schema, run it under `moo2run`, and compare the decoded bytes and
   verdict against the oracle.
4. Carry declaration — `compiler/carries_moo2_t02-table-floats.go`. Add one
   `registerCarried("moo2", ...)` call naming the constructs this slot carries
   (compiler/carries.go), behind `//go:build schema_leg_moo2`.

Positive round-trip: tables/scalars float instances and the conformance float report rows.

Refusals: NaN payload bits; infinity bits.

NegativeControl: write NaN bits into a float field copy; refused as non-finite.

## PUBLIC TEXT

Table floats use the non-finite rule: NaN, signalling NaN and each infinity refused; -0 and subnormals bit-exact. Elision follows the §22.2 table — a plain float elides when its bit pattern equals the default, a compressed float when its value equals the default.

## REPORT

When the slot is done, report the DONE-WHEN command exiting 0 and list the
edited files in PATHS.
