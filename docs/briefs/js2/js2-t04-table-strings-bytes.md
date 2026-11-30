# js2-t04-table-strings-bytes

tier: pro
PATHS: internal/codegen/js2/slot_t04-table-strings-bytes.go, internal/codegen/js2/runtime/slot_t04-table-strings-bytes.mjs, internal/codegen/js2/slot_t04-table-strings-bytes_test.go, compiler/carries_js2_t04-table-strings-bytes.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T04TableStringsBytes(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T04TableStringsBytes(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t04-table-strings-bytes surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t04-table-strings-bytes.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t04-table-strings-bytes.mjs` — the runtime module;
- `internal/codegen/js2/slot_t04-table-strings-bytes_test.go` — the Go test;
- `compiler/carries_js2_t04-table-strings-bytes.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §3 (strings/bytes). The contract this slot owes:

- String: interior-null then UTF-8 over used bytes only. Bytes: neither check.
- Length outside bound refuses before payload.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t04-table-strings-bytes`:

- `internal/codegen/js2/slot_t04-table-strings-bytes.go` — implement the `T04TableStringsBytes` hook `slotT04TableStringsBytes`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t04-table-strings-bytes.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t04-table-strings-bytes_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t04-table-strings-bytes.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/stream`, `tables/blobs` instances.

Positive round-trip: Load a string/bytes table instance and assert the used bytes round-trip; a length outside bound refuses before the payload.

Refusals: interior 0x00; overlong UTF-8.

NegativeControl: Insert `0x00` into used string bytes in `t.TempDir()` copy; refused. `TestSlot_Js2_T04TableStringsBytesNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Table strings and bytes: a string checks interior `0x00` then UTF-8 over the used bytes only; `bytes` gets neither check. A length outside its bound refuses before the payload.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
