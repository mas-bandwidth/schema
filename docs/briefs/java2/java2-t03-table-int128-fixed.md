tier: pro
PATHS: internal/codegen/java2/slot_t03-table-int128-fixed.go, internal/codegen/java2/runtime/slot_t03-table-int128-fixed.java, internal/codegen/java2/slot_t03-table-int128-fixed_test.go, compiler/carries_java2_t03-table-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T03TableInt128Fixed(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T03TableInt128Fixed(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=t03-table-int128-fixed surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the table wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT, NAMES and THE RUNTIME): the neutral wire of docs/SPEC-TABLES.md §3 — little-endian, byte-oriented, nothing aligned, nothing padded — with the form byte read first and an unknown form refused by name. The oracle is the conformance corpus of docs/SPEC-TABLES.md §22.7 (read every input, write it back, compare the bytes) together with the MANIFEST instance and report rows. Reads validate everything in every build and refuse, never clamp, and a refusal is terminal with no partly-read value. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is t03-table-int128-fixed, charged with docs/SPEC-TABLES.md §3 (int128/fixed).
- table 128-bit and scaled encodings carry the never-clamp rule
- the evolution verdict follows the §4 report class for the case

## THE TASK

Fill `internal/codegen/java2/slot_t03-table-int128-fixed.go` — the emission hook, registered from its `init` via `registerSlot("t03-table-int128-fixed", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("t03-table-int128-fixed")`. Land `internal/codegen/java2/runtime/slot_t03-table-int128-fixed.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_t03-table-int128-fixed.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_T03TableInt128Fixed` in `internal/codegen/java2/slot_t03-table-int128-fixed_test.go`): save each instance to the wire and load it back; the verdict matches the §4 report class and the resaved bytes equal the pinned wire.
- **Corpus**: tables/scalars; examples128/Ludicrous.schema instances.
- **Refusals**: fixed offset above the span; truncated 128-bit field.
- **NegativeControl** (`TestSlot_Java2_T03TableInt128FixedNegativeControl`): Raise a table fixed offset above the span in a temp copy; the read refuses.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_T03TableInt128Fixed` and `TestSlot_Java2_T03TableInt128FixedNegativeControl` verdicts (both green), and list the four edited files in PATHS.
