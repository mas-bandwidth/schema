tier: pro
PATHS: internal/codegen/java2/slot_t05-table-blobs.go, internal/codegen/java2/runtime/slot_t05-table-blobs.java, internal/codegen/java2/slot_t05-table-blobs_test.go, compiler/carries_java2_t05-table-blobs.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T05TableBlobs(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_T05TableBlobs(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=t05-table-blobs surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the table wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT, NAMES and THE RUNTIME): the neutral wire of docs/SPEC-TABLES.md §3 — little-endian, byte-oriented, nothing aligned, nothing padded — with the form byte read first and an unknown form refused by name. The oracle is the conformance corpus of docs/SPEC-TABLES.md §22.7 (read every input, write it back, compare the bytes) together with the MANIFEST instance and report rows. Reads validate everything in every build and refuse, never clamp, and a refusal is terminal with no partly-read value. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is t05-table-blobs, charged with docs/SPEC-TABLES.md §3 (blobs).
- blob = counted byte content under the table blob encoding (not the packet BYTES primitive)
- length above the bound refuses before the payload

## THE TASK

Fill `internal/codegen/java2/slot_t05-table-blobs.go` — the emission hook, registered from its `init` via `registerSlot("t05-table-blobs", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("t05-table-blobs")`. Land `internal/codegen/java2/runtime/slot_t05-table-blobs.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_t05-table-blobs.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_T05TableBlobs` in `internal/codegen/java2/slot_t05-table-blobs_test.go`): save each blob instance to the wire and load it back; the resaved bytes equal the pinned wire.
- **Corpus**: tables/blobs; MANIFEST blob instances.
- **Refusals**: length above the bound; truncated payload.
- **NegativeControl** (`TestSlot_Java2_T05TableBlobsNegativeControl`): Truncate the blob payload one byte in a temp copy; refused.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_T05TableBlobs` and `TestSlot_Java2_T05TableBlobsNegativeControl` verdicts (both green), and list the four edited files in PATHS.
