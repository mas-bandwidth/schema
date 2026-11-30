tier: pro
PATHS: internal/codegen/java2/slot_t18-table-widening-evolution.go, internal/codegen/java2/runtime/slot_t18-table-widening-evolution.java, internal/codegen/java2/slot_t18-table-widening-evolution_test.go, compiler/carries_java2_t18-table-widening-evolution.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T18TableWideningEvolution(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T18TableWideningEvolution(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=t18-table-widening-evolution surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the table wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT, NAMES and THE RUNTIME): the neutral wire of docs/SPEC-TABLES.md §3 — little-endian, byte-oriented, nothing aligned, nothing padded — with the form byte read first and an unknown form refused by name. The oracle is the conformance corpus of docs/SPEC-TABLES.md §22.7 (read every input, write it back, compare the bytes) together with the MANIFEST instance and report rows. Reads validate everything in every build and refuse, never clamp, and a refusal is terminal with no partly-read value. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is t18-table-widening-evolution, charged with docs/SPEC-TABLES.md evolution; §4 (LoadReport).
- widening accepts older layouts and reports widened (unknown/widened/retained/retain_lost)
- unwidenable layouts refuse with the named report class

## THE TASK

Fill `internal/codegen/java2/slot_t18-table-widening-evolution.go` — the emission hook, registered from its `init` via `registerSlot("t18-table-widening-evolution", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("t18-table-widening-evolution")`. Land `internal/codegen/java2/runtime/slot_t18-table-widening-evolution.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_t18-table-widening-evolution.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_T18TableWideningEvolution` in `internal/codegen/java2/slot_t18-table-widening-evolution_test.go`): load each older-layout case and require the LoadReport class and widened values to match the report-values JSON.
- **Corpus**: conformance report-values/<case>.json + message-prior cases.
- **Refusals**: report-refused case accepted; widened value != the report-values JSON.
- **NegativeControl** (`TestSlot_Java2_T18TableWideningEvolutionNegativeControl`): Feed a report-refused case; any accepted decode fails.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_T18TableWideningEvolution` and `TestSlot_Java2_T18TableWideningEvolutionNegativeControl` verdicts (both green), and list the four edited files in PATHS.
