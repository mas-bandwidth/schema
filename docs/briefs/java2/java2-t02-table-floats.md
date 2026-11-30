tier: pro
PATHS: internal/codegen/java2/slot_t02-table-floats.go, internal/codegen/java2/runtime/slot_t02-table-floats.java, internal/codegen/java2/slot_t02-table-floats_test.go, compiler/carries_java2_t02-table-floats.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T02TableFloats(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T02TableFloats(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=t02-table-floats surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the table wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT, NAMES and THE RUNTIME): the neutral wire of docs/SPEC-TABLES.md §3 — little-endian, byte-oriented, nothing aligned, nothing padded — with the form byte read first and an unknown form refused by name. The oracle is the conformance corpus of docs/SPEC-TABLES.md §22.7 (read every input, write it back, compare the bytes) together with the MANIFEST instance and report rows. Reads validate everything in every build and refuse, never clamp, and a refusal is terminal with no partly-read value. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is t02-table-floats, charged with docs/SPEC-TABLES.md §3 (floats), §4, §22.2 (elision).
- table float encoding carries the non-finite rule: NaN, signalling NaN and each infinity refuse; -0/subnormals are bit-exact
- defaults initialize storage; elision is per the §22.2 table: a plain float whose bit pattern equals its default is elided (-0 against a +0 default rides, the bit pattern as held); a compressed float elides when its value equals the default (-0 counts as +0 there)

## THE TASK

Fill `internal/codegen/java2/slot_t02-table-floats.go` — the emission hook, registered from its `init` via `registerSlot("t02-table-floats", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("t02-table-floats")`. Land `internal/codegen/java2/runtime/slot_t02-table-floats.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_t02-table-floats.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_T02TableFloats` in `internal/codegen/java2/slot_t02-table-floats_test.go`): save each float instance to the wire and load it back; the verdict matches the conformance report row and the resaved bytes equal the pinned wire.
- **Corpus**: tables/scalars float instances; conformance float report rows.
- **Refusals**: NaN payload bits; infinity bits.
- **NegativeControl** (`TestSlot_Java2_T02TableFloatsNegativeControl`): Write NaN bits into a float field copy; refused as non-finite.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_T02TableFloats` and `TestSlot_Java2_T02TableFloatsNegativeControl` verdicts (both green), and list the four edited files in PATHS.
