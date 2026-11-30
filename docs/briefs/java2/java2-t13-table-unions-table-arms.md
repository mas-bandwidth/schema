tier: pro
PATHS: internal/codegen/java2/slot_t13-table-unions-table-arms.go, internal/codegen/java2/runtime/slot_t13-table-unions-table-arms.java, internal/codegen/java2/slot_t13-table-unions-table-arms_test.go, compiler/carries_java2_t13-table-unions-table-arms.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T13TableUnionsTableArms(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T13TableUnionsTableArms(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=t13-table-unions-table-arms surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the table wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT, NAMES and THE RUNTIME): the neutral wire of docs/SPEC-TABLES.md §3 — little-endian, byte-oriented, nothing aligned, nothing padded — with the form byte read first and an unknown form refused by name. The oracle is the conformance corpus of docs/SPEC-TABLES.md §22.7 (read every input, write it back, compare the bytes) together with the MANIFEST instance and report rows. Reads validate everything in every build and refuse, never clamp, and a refusal is terminal with no partly-read value. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is t13-table-unions-table-arms, charged with docs/SPEC-TABLES.md §3 (unions, table arms).
- tag, then only the selected table arm; a tag above the arm count refuses every build
- the selected arm is built with declared defaults on every selection

## THE TASK

Fill `internal/codegen/java2/slot_t13-table-unions-table-arms.go` — the emission hook, registered from its `init` via `registerSlot("t13-table-unions-table-arms", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("t13-table-unions-table-arms")`. Land `internal/codegen/java2/runtime/slot_t13-table-unions-table-arms.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_t13-table-unions-table-arms.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_T13TableUnionsTableArms` in `internal/codegen/java2/slot_t13-table-unions-table-arms_test.go`): save each table-arm union instance to the wire and load it back; the resaved bytes equal the pinned wire.
- **Corpus**: tables/arms; examples/ArmDefaults.schema.
- **Refusals**: tag arm_count+1; selected arm truncated.
- **NegativeControl** (`TestSlot_Java2_T13TableUnionsTableArmsNegativeControl`): Set the tag to arm_count+1 in a temp copy; refused.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_T13TableUnionsTableArms` and `TestSlot_Java2_T13TableUnionsTableArmsNegativeControl` verdicts (both green), and list the four edited files in PATHS.
