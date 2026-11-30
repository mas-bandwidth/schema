tier: pro
PATHS: internal/codegen/java2/slot_t01-table-scalars.go, internal/codegen/java2/runtime/slot_t01-table-scalars.java, internal/codegen/java2/slot_t01-table-scalars_test.go, compiler/carries_java2_t01-table-scalars.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T01TableScalars(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T01TableScalars(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=t01-table-scalars surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the table wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT, NAMES and THE RUNTIME): the neutral wire of docs/SPEC-TABLES.md §3 — little-endian, byte-oriented, nothing aligned, nothing padded — with the form byte read first and an unknown form refused by name. The oracle is the conformance corpus of docs/SPEC-TABLES.md §22.7 (read every input, write it back, compare the bytes) together with the MANIFEST instance and report rows. Reads validate everything in every build and refuse, never clamp, and a refusal is terminal with no partly-read value. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is t01-table-scalars, charged with docs/SPEC-TABLES.md §3 (table wire), §4 (report).
- table fields carry per-field references on the table wire (never the packet layout); follow §3 exactly
- read produces the §4 verdict (read/refused); reports.txt rows are the expectation
- a refused case decodes nothing further; no partial value

## THE TASK

Fill `internal/codegen/java2/slot_t01-table-scalars.go` — the emission hook, registered from its `init` via `registerSlot("t01-table-scalars", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("t01-table-scalars")`. Land `internal/codegen/java2/runtime/slot_t01-table-scalars.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_t01-table-scalars.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_T01TableScalars` in `internal/codegen/java2/slot_t01-table-scalars_test.go`): save each scalar instance to the wire and load it back; the verdict matches the MANIFEST report row and the resaved bytes equal the pinned wire.
- **Corpus**: tables/scalars; testdata/conformance/tables MANIFEST instance/report rows for scalar units.
- **Refusals**: wire-refused instance must stay refused; accepted where the report says refused.
- **NegativeControl** (`TestSlot_Java2_T01TableScalarsNegativeControl`): Flip one byte of a scalars wire in a temp copy; the verdict becomes refused, never clamped.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_T01TableScalars` and `TestSlot_Java2_T01TableScalarsNegativeControl` verdicts (both green), and list the four edited files in PATHS.
