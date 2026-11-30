tier: pro
PATHS: internal/codegen/java2/slot_t14-table-unions-any-arm.go, internal/codegen/java2/runtime/slot_t14-table-unions-any-arm.java, internal/codegen/java2/slot_t14-table-unions-any-arm_test.go, compiler/carries_java2_t14-table-unions-any-arm.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=t14-table-unions-any-arm surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the table wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT, NAMES and THE RUNTIME): the neutral wire of docs/SPEC-TABLES.md §3 — little-endian, byte-oriented, nothing aligned, nothing padded — with the form byte read first and an unknown form refused by name. The oracle is the conformance corpus of docs/SPEC-TABLES.md §22.7 (read every input, write it back, compare the bytes) together with the MANIFEST instance and report rows. Reads validate everything in every build and refuse, never clamp, and a refusal is terminal with no partly-read value. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is t14-table-unions-any-arm, charged with docs/SPEC-TABLES.md §3 (unions, any arm).
- any-arm payloads decode by their own rules at the table position
- unknown arms follow the case's report class (unknown retained vs refused), never a guess

## THE TASK

Fill `internal/codegen/java2/slot_t14-table-unions-any-arm.go` — the emission hook, registered from its `init` via `registerSlot("t14-table-unions-any-arm", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("t14-table-unions-any-arm")`. Land `internal/codegen/java2/runtime/slot_t14-table-unions-any-arm.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_t14-table-unions-any-arm.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_T14TableUnionsAnyArm` in `internal/codegen/java2/slot_t14-table-unions-any-arm_test.go`): save each any-arm union instance to the wire and load it back; the verdict matches the conformance report row and the resaved bytes equal the pinned wire.
- **Corpus**: tables/arms; conformance union report rows.
- **Refusals**: unknown tag where the report says refused; wrong arm body under a kept tag.
- **NegativeControl** (`TestSlot_Java2_T14TableUnionsAnyArmNegativeControl`): Swap another arm's body under a kept tag in a temp copy; must not accept it as the named arm.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_T14TableUnionsAnyArm` and `TestSlot_Java2_T14TableUnionsAnyArmNegativeControl` verdicts (both green), and list the four edited files in PATHS.
