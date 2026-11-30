tier: pro
PATHS: internal/codegen/java2/slot_t11-table-maps.go, internal/codegen/java2/runtime/slot_t11-table-maps.java, internal/codegen/java2/slot_t11-table-maps_test.go, compiler/carries_java2_t11-table-maps.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T11TableMaps(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T11TableMaps(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=t11-table-maps surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the table wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT, NAMES and THE RUNTIME): the neutral wire of docs/SPEC-TABLES.md §3 — little-endian, byte-oriented, nothing aligned, nothing padded — with the form byte read first and an unknown form refused by name. The oracle is the conformance corpus of docs/SPEC-TABLES.md §22.7 (read every input, write it back, compare the bytes) together with the MANIFEST instance and report rows. Reads validate everything in every build and refuse, never clamp, and a refusal is terminal with no partly-read value. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is t11-table-maps, charged with docs/SPEC-TABLES.md §2.8 (maps, wire in §3).
- count then key/value pairs; count bounded before iteration
- repeated keys are damage (duplicate retired): refuse, never last-wins
- success fully initializes the map; refusal leaves the output unspecified

## THE TASK

Fill `internal/codegen/java2/slot_t11-table-maps.go` — the emission hook, registered from its `init` via `registerSlot("t11-table-maps", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("t11-table-maps")`. Land `internal/codegen/java2/runtime/slot_t11-table-maps.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_t11-table-maps.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_T11TableMaps` in `internal/codegen/java2/slot_t11-table-maps_test.go`): save each map instance to the wire and load it back; the verdict matches the MANIFEST report row and the resaved bytes equal the pinned wire.
- **Corpus**: tables/maps; MANIFEST map instances + report rows.
- **Refusals**: repeated map key; count above the bound.
- **NegativeControl** (`TestSlot_Java2_T11TableMapsNegativeControl`): Duplicate a map key in a temp copy; refused.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_T11TableMaps` and `TestSlot_Java2_T11TableMapsNegativeControl` verdicts (both green), and list the four edited files in PATHS.
