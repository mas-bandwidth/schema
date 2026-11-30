# js2-t05-table-blobs

tier: pro
PATHS: internal/codegen/js2/slot_t05-table-blobs.go, internal/codegen/js2/runtime/slot_t05-table-blobs.mjs, internal/codegen/js2/slot_t05-table-blobs_test.go, compiler/carries_js2_t05-table-blobs.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T05TableBlobs(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T05TableBlobs(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t05-table-blobs surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t05-table-blobs.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t05-table-blobs.mjs` — the runtime module;
- `internal/codegen/js2/slot_t05-table-blobs_test.go` — the Go test;
- `compiler/carries_js2_t05-table-blobs.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §3 (blobs). The contract this slot owes:

- Blob = counted byte content under the table blob encoding (not the packet `BYTES` primitive).
- Length above bound refuses before payload.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t05-table-blobs`:

- `internal/codegen/js2/slot_t05-table-blobs.go` — implement the `T05TableBlobs` hook `slotT05TableBlobs`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t05-table-blobs.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t05-table-blobs_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t05-table-blobs.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/blobs`; MANIFEST blob instances.

Positive round-trip: Load a blob instance and assert the counted byte content round-trips; a length above bound refuses before the payload.

Refusals: length above bound; truncated payload.

NegativeControl: Truncate blob payload one byte in `t.TempDir()` copy; refused. `TestSlot_Js2_T05TableBlobsNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Table blobs: a blob is counted byte content under the table blob encoding, not the packet `BYTES` primitive. A length above its bound refuses before the payload.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
