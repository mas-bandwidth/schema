tier: pro
PATHS: internal/codegen/java2/slot_t20-table-message-form.go, internal/codegen/java2/runtime/slot_t20-table-message-form.java, internal/codegen/java2/slot_t20-table-message-form_test.go, compiler/carries_java2_t20-table-message-form.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T20TableMessageForm(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T20TableMessageForm(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=t20-table-message-form surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the table wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT, NAMES and THE RUNTIME): the neutral wire of docs/SPEC-TABLES.md §3 — little-endian, byte-oriented, nothing aligned, nothing padded — with the form byte read first and an unknown form refused by name. The oracle is the conformance corpus of docs/SPEC-TABLES.md §22.7 (read every input, write it back, compare the bytes) together with the MANIFEST instance and report rows. Reads validate everything in every build and refuse, never clamp, and a refusal is terminal with no partly-read value. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is t20-table-message-form, charged with docs/SPEC-TABLES.md §3.3 (message form); MANIFEST message rows.
- message form resaves under its framing; the batch shape/verdict per case is the oracle
- connection identities follow the MANIFEST connection rows

## THE TASK

Fill `internal/codegen/java2/slot_t20-table-message-form.go` — the emission hook, registered from its `init` via `registerSlot("t20-table-message-form", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("t20-table-message-form")`. Land `internal/codegen/java2/runtime/slot_t20-table-message-form.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_t20-table-message-form.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_T20TableMessageForm` in `internal/codegen/java2/slot_t20-table-message-form_test.go`): save each message instance under its framing and load it back; the resaved bytes equal the pinned resave.
- **Corpus**: testdata/conformance/tables message + message-batch; tables/messages.
- **Refusals**: refused-verdict batch case; resaved bytes differ from the pinned resave.
- **NegativeControl** (`TestSlot_Java2_T20TableMessageFormNegativeControl`): Flip one byte in a message wire copy; the verdict becomes refused.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_T20TableMessageForm` and `TestSlot_Java2_T20TableMessageFormNegativeControl` verdicts (both green), and list the four edited files in PATHS.
