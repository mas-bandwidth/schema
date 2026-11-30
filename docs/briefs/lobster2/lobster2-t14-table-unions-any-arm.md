tier: pro
PATHS: internal/codegen/lobster2/slot_t14-table-unions-any-arm.go, internal/codegen/lobster2/runtime/slot_t14-table-unions-any-arm.lobster, internal/codegen/lobster2/slot_t14-table-unions-any-arm_test.go, compiler/carries_lobster2_t14-table-unions-any-arm.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/lobster2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/lobster2/'
TAGS: lang=lobster2 slot=t14-table-unions-any-arm surface=table wave=secondary

THE REPOSITORY. In the clean-room schema workspace, the `lobster2` backend of the schema compiler emits Lobster source for the v2026.8 toolchain and runs it under the `lobster2run` harness (`docs/PORT-LOBSTER2.md`). The port is 36 pre-wired slots; this card wires slot `t14-table-unions-any-arm` (surface `table`). The foundation already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing, so this slot is standalone. The slot owns four stub files, all present and red at base: the emitter hook `internal/codegen/lobster2/slot_t14-table-unions-any-arm.go` (a `slotT14TableUnionsAnyArm` registered with `registerSlot`), the checked-in runtime `internal/codegen/lobster2/runtime/slot_t14-table-unions-any-arm.lobster`, the test `internal/codegen/lobster2/slot_t14-table-unions-any-arm_test.go` (`TestSlot_Lobster2_T14TableUnionsAnyArm` and `TestSlot_Lobster2_T14TableUnionsAnyArmNegativeControl`), and the carry registration `compiler/carries_lobster2_t14-table-unions-any-arm.go`. Edit exactly the files in PATHS; leave every other file alone.

THE STANDARD. The porting contract is `docs/PORT-LOBSTER2.md`. The wire law for this slot is docs/SPEC-TABLES.md §3 unions (any arm). Read `docs/lang/lobster/` (`language_reference.md`, `language_spec.md`, `type_checker.md`) for the Lobster facts the port is written against: `int` is signed 64-bit on every platform, `string` is the byte buffer, and the bitwise operators are signed, so every unsigned shift and complement is masked to width. Implement the codec from the algorithm pages and prove it against the oracles named there in their order. Never hardcode a fixture's bytes or bit counts into the emitter or the runtime: the emitter walks `ir.Unit` for exactly the constructs this slot names, the runtime implements each primitive once, and the oracle decides. A byte encoded differently is a byte that does not come back; do not re-pin a golden under an unchanged schema.

- Any-arm payloads decoded by their own rules at the table position.
- Unknown arms follow the case's report class (unknown retained vs refused), never a guess.

THE TASK. Wire the slot's codec.
- Go hook: `slotT14TableUnionsAnyArm` in `internal/codegen/lobster2/slot_t14-table-unions-any-arm.go`, replacing the `slotUnimplemented("t14-table-unions-any-arm")` return with an emitter that walks `ir.Unit` for exactly the constructs this slot names and emits the Lobster declarations and codec bodies into the unit's files.
- Runtime: `internal/codegen/lobster2/runtime/slot_t14-table-unions-any-arm.lobster`, the checked-in Lobster primitives the generated `<Base>.lobster` files import.
- Carry: `compiler/carries_lobster2_t14-table-unions-any-arm.go` registers the constructs this slot carries via `registerCarried("lobster2", construct)`.
- Corpus: tables/arms; conformance union report rows.
- Positive round-trip: Read the instance wire and land the verdict the conformance rows state; write accepted values back byte-identical.
- Refusals: unknown tag where the report says refused; wrong arm body under a kept tag; each refuses by name and nothing further decodes.
- NegativeControl: Swap another arm's body under a kept tag; must not accept as the named arm; `TestSlot_Lobster2_T14TableUnionsAnyArmNegativeControl` drives this through `lobster2run` and asserts the mutation goes red, never a silent accept or a clamp.

PUBLIC TEXT. Technical description only: the constructs this slot names, their wire encoding, the oracle corpus, the named refusals, and the negative control. No process, no tooling, no people; list the edited files in PATHS.

REPORT. List the edited files in PATHS and state that `DONE-WHEN` is green: the slot's corpus accepted exactly, its refusals refused by name, and its negative control went red where the digest says. No other file changed.
