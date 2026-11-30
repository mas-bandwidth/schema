tier: pro
PATHS: internal/codegen/java2/slot_t19-table-retain-unknown.go, internal/codegen/java2/runtime/slot_t19-table-retain-unknown.java, internal/codegen/java2/slot_t19-table-retain-unknown_test.go, compiler/carries_java2_t19-table-retain-unknown.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=t19-table-retain-unknown surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the table wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT, NAMES and THE RUNTIME): the neutral wire of docs/SPEC-TABLES.md §3 — little-endian, byte-oriented, nothing aligned, nothing padded — with the form byte read first and an unknown form refused by name. The oracle is the conformance corpus of docs/SPEC-TABLES.md §22.7 (read every input, write it back, compare the bytes) together with the MANIFEST instance and report rows. Reads validate everything in every build and refuse, never clamp, and a refusal is terminal with no partly-read value. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is t19-table-retain-unknown, charged with docs/SPEC-TABLES.md §6.6 (retain-unknown); conformance retain rows.
- unknown content is retained byte-exact for rewrite where the case says retain; LoadReport states retained/retain_lost honestly
- a refused second read leaves the first value alone (before/after saves are the oracle)

## THE TASK

Fill `internal/codegen/java2/slot_t19-table-retain-unknown.go` — the emission hook, registered from its `init` via `registerSlot("t19-table-retain-unknown", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("t19-table-retain-unknown")`. Land `internal/codegen/java2/runtime/slot_t19-table-retain-unknown.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_t19-table-retain-unknown.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_T19TableRetainUnknown` in `internal/codegen/java2/slot_t19-table-retain-unknown_test.go`): load each retain case and rewrite it, comparing against the pinned .after.bin; the before/after saves agree.
- **Corpus**: testdata/conformance/tables retain/, retain-refusal/*.before.bin/.after.bin, retain-refusal-owed.txt.
- **Refusals**: a refused second read moves retained bytes; unknown bytes dropped on rewrite.
- **NegativeControl** (`TestSlot_Java2_T19TableRetainUnknownNegativeControl`): Apply retain-refusal and diff the save against .after.bin.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_T19TableRetainUnknown` and `TestSlot_Java2_T19TableRetainUnknownNegativeControl` verdicts (both green), and list the four edited files in PATHS.
