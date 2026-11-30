tier: pro
PATHS: internal/codegen/lobster2/slot_t02-table-floats.go, internal/codegen/lobster2/runtime/slot_t02-table-floats.lobster, internal/codegen/lobster2/slot_t02-table-floats_test.go, compiler/carries_lobster2_t02-table-floats.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_T02TableFloats(|NegativeControl)$" ./internal/codegen/lobster2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_T02TableFloats(|NegativeControl)$" ./internal/codegen/lobster2/'
TAGS: lang=lobster2 slot=t02-table-floats surface=table wave=secondary

THE REPOSITORY. In the clean-room schema workspace, the `lobster2` backend of the schema compiler emits Lobster source for the v2026.8 toolchain and runs it under the `lobster2run` harness (`docs/PORT-LOBSTER2.md`). The port is 36 pre-wired slots; this card wires slot `t02-table-floats` (surface `table`). The foundation already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing, so this slot is standalone. The slot owns four stub files, all present and red at base: the emitter hook `internal/codegen/lobster2/slot_t02-table-floats.go` (a `slotT02TableFloats` registered with `registerSlot`), the checked-in runtime `internal/codegen/lobster2/runtime/slot_t02-table-floats.lobster`, the test `internal/codegen/lobster2/slot_t02-table-floats_test.go` (`TestSlot_Lobster2_T02TableFloats` and `TestSlot_Lobster2_T02TableFloatsNegativeControl`), and the carry registration `compiler/carries_lobster2_t02-table-floats.go`. Edit exactly the files in PATHS; leave every other file alone.

THE STANDARD. The porting contract is `docs/PORT-LOBSTER2.md`. The wire law for this slot is docs/SPEC-TABLES.md §3 floats and §4, and the float row of docs/PORTING.md; elision per docs/SPEC-TABLES.md §22.2. Read `docs/lang/lobster/` (`language_reference.md`, `language_spec.md`, `type_checker.md`) for the Lobster facts the port is written against: `int` is signed 64-bit on every platform, `string` is the byte buffer, and the bitwise operators are signed, so every unsigned shift and complement is masked to width. Implement the codec from the algorithm pages and prove it against the oracles named there in their order. Never hardcode a fixture's bytes or bit counts into the emitter or the runtime: the emitter walks `ir.Unit` for exactly the constructs this slot names, the runtime implements each primitive once, and the oracle decides. A byte encoded differently is a byte that does not come back; do not re-pin a golden under an unchanged schema.

- Table float encoding with the non-finite rule: NaN, signalling NaN, each infinity refused; -0/subnormals bit-exact.
- Defaults initialize storage. Elision is per the §22.2 table: a plain float whose bit pattern equals its default is elided (-0 against a +0 default rides, bit pattern as held); a compressed float elides when its value equals the default (-0 counts as +0 there).

THE TASK. Wire the slot's codec.
- Go hook: `slotT02TableFloats` in `internal/codegen/lobster2/slot_t02-table-floats.go`, replacing the `slotUnimplemented("t02-table-floats")` return with an emitter that walks `ir.Unit` for exactly the constructs this slot names and emits the Lobster declarations and codec bodies into the unit's files.
- Runtime: `internal/codegen/lobster2/runtime/slot_t02-table-floats.lobster`, the checked-in Lobster primitives the generated `<Base>.lobster` files import.
- Carry: `compiler/carries_lobster2_t02-table-floats.go` registers the constructs this slot carries via `registerCarried("lobster2", construct)`.
- Corpus: tables/scalars float instances; conformance float report rows.
- Positive round-trip: Read the instance wire and land the verdict the conformance rows state; write accepted values back byte-identical, holding -0 and subnormals bit-exact.
- Refusals: NaN payload bits; infinity bits; each refuses by name and nothing further decodes.
- NegativeControl: Write NaN bits into a float field copy; refused as non-finite; `TestSlot_Lobster2_T02TableFloatsNegativeControl` drives this through `lobster2run` and asserts the mutation goes red, never a silent accept or a clamp.

PUBLIC TEXT. Technical description only: the constructs this slot names, their wire encoding, the oracle corpus, the named refusals, and the negative control. No process, no tooling, no people; list the edited files in PATHS.

REPORT. List the edited files in PATHS and state that `DONE-WHEN` is green: the slot's corpus accepted exactly, its refusals refused by name, and its negative control went red where the digest says. No other file changed.
