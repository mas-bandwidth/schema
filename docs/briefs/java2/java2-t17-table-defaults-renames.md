tier: pro
PATHS: internal/codegen/java2/slot_t17-table-defaults-renames.go, internal/codegen/java2/runtime/slot_t17-table-defaults-renames.java, internal/codegen/java2/slot_t17-table-defaults-renames_test.go, compiler/carries_java2_t17-table-defaults-renames.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=t17-table-defaults-renames surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the table wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT, NAMES and THE RUNTIME): the neutral wire of docs/SPEC-TABLES.md §3 — little-endian, byte-oriented, nothing aligned, nothing padded — with the form byte read first and an unknown form refused by name. The oracle is the conformance corpus of docs/SPEC-TABLES.md §22.7 (read every input, write it back, compare the bytes) together with the MANIFEST instance and report rows. Reads validate everything in every build and refuse, never clamp, and a refusal is terminal with no partly-read value. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is t17-table-defaults-renames, charged with docs/SPEC-TABLES.md §22.2 (defaults and elision), renames; packet-defaults corpus.
- defaults initialize storage; a field is elided exactly per the §22.2 elision table (equal to its default, empty body, absent optional, null pointer, zero count, None union, as the row for its kind states); anything written rides in full, and present values win over defaults
- renames read under the current name with the spec's lineage

## THE TASK

Fill `internal/codegen/java2/slot_t17-table-defaults-renames.go` — the emission hook, registered from its `init` via `registerSlot("t17-table-defaults-renames", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("t17-table-defaults-renames")`. Land `internal/codegen/java2/runtime/slot_t17-table-defaults-renames.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_t17-table-defaults-renames.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_T17TableDefaultsRenames` in `internal/codegen/java2/slot_t17-table-defaults-renames_test.go`): save each packet-defaults instance to the wire and load it back; the resaved bytes equal the pinned wire and the defaults/elision verdicts match.
- **Corpus**: testdata/conformance/tables packet-defaults (sample-defaults, sample-empty, sample-short, zero-count, batch-defaults).
- **Refusals**: a present field zeroed must shift later decodes (no elision); a renamed field read at its old position.
- **NegativeControl** (`TestSlot_Java2_T17TableDefaultsRenamesNegativeControl`): Corrupt one present field's kind byte in a temp copy; the verdict becomes a refusal and no later field decodes at a shifted offset.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_T17TableDefaultsRenames` and `TestSlot_Java2_T17TableDefaultsRenamesNegativeControl` verdicts (both green), and list the four edited files in PATHS.
