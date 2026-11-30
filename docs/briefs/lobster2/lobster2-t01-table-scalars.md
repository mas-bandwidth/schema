tier: pro
PATHS: internal/codegen/lobster2/slot_t01-table-scalars.go, internal/codegen/lobster2/runtime/slot_t01-table-scalars.lobster, internal/codegen/lobster2/slot_t01-table-scalars_test.go, compiler/carries_lobster2_t01-table-scalars.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_T01TableScalars(|NegativeControl)$" ./internal/codegen/lobster2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_T01TableScalars(|NegativeControl)$" ./internal/codegen/lobster2/'
TAGS: lang=lobster2 slot=t01-table-scalars surface=table wave=secondary

THE REPOSITORY. In the clean-room schema workspace, the `lobster2` backend of the schema compiler emits Lobster source for the v2026.8 toolchain and runs it under the `lobster2run` harness (`docs/PORT-LOBSTER2.md`). The port is 36 pre-wired slots; this card wires slot `t01-table-scalars` (surface `table`). The foundation already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing, so this slot is standalone. The slot owns four stub files, all present and red at base: the emitter hook `internal/codegen/lobster2/slot_t01-table-scalars.go` (a `slotT01TableScalars` registered with `registerSlot`), the checked-in runtime `internal/codegen/lobster2/runtime/slot_t01-table-scalars.lobster`, the test `internal/codegen/lobster2/slot_t01-table-scalars_test.go` (`TestSlot_Lobster2_T01TableScalars` and `TestSlot_Lobster2_T01TableScalarsNegativeControl`), and the carry registration `compiler/carries_lobster2_t01-table-scalars.go`. Edit exactly the files in PATHS; leave every other file alone.

THE STANDARD. The porting contract is `docs/PORT-LOBSTER2.md`. The wire law for this slot is docs/SPEC-TABLES.md §3 (the table wire) and §4 (versioning, and the one read), and the conformance `testdata/conformance/tables/FORMAT.md`. Read `docs/lang/lobster/` (`language_reference.md`, `language_spec.md`, `type_checker.md`) for the Lobster facts the port is written against: `int` is signed 64-bit on every platform, `string` is the byte buffer, and the bitwise operators are signed, so every unsigned shift and complement is masked to width. Implement the codec from the algorithm pages and prove it against the oracles named there in their order. Never hardcode a fixture's bytes or bit counts into the emitter or the runtime: the emitter walks `ir.Unit` for exactly the constructs this slot names, the runtime implements each primitive once, and the oracle decides. A byte encoded differently is a byte that does not come back; do not re-pin a golden under an unchanged schema.

- Table fields carry per-field references on the table wire (never the packet layout); follow §3 exactly.
- Read produces the §4 verdict (`read`/`refused`); `reports.txt` rows are the expectation.
- A refused case decodes nothing further; no partial value.

THE TASK. Wire the slot's codec.
- Go hook: `slotT01TableScalars` in `internal/codegen/lobster2/slot_t01-table-scalars.go`, replacing the `slotUnimplemented("t01-table-scalars")` return with an emitter that walks `ir.Unit` for exactly the constructs this slot names and emits the Lobster declarations and codec bodies into the unit's files.
- Runtime: `internal/codegen/lobster2/runtime/slot_t01-table-scalars.lobster`, the checked-in Lobster primitives the generated `<Base>.lobster` files import.
- Carry: `compiler/carries_lobster2_t01-table-scalars.go` registers the constructs this slot carries via `registerCarried("lobster2", construct)`.
- Corpus: tables/scalars; testdata/conformance/tables MANIFEST instance/report rows for scalar units.
- Positive round-trip: Read the instance wire and land the verdict the conformance rows state (`read`/`refused`); write accepted values back byte-identical.
- Refusals: wire-refused instance must stay refused; accepted where the report says refused; each refuses by name and nothing further decodes.
- NegativeControl: Flip one byte of a scalars wire in a temp copy; the verdict becomes refused, never clamped; `TestSlot_Lobster2_T01TableScalarsNegativeControl` drives this through `lobster2run` and asserts the mutation goes red, never a silent accept or a clamp.

PUBLIC TEXT. Technical description only: the constructs this slot names, their wire encoding, the oracle corpus, the named refusals, and the negative control. No process, no tooling, no people; list the edited files in PATHS.

REPORT. List the edited files in PATHS and state that `DONE-WHEN` is green: the slot's corpus accepted exactly, its refusals refused by name, and its negative control went red where the digest says. No other file changed.
