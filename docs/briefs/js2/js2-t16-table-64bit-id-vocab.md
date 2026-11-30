# js2-t16-table-64bit-id-vocab

tier: pro
PATHS: internal/codegen/js2/slot_t16-table-64bit-id-vocab.go, internal/codegen/js2/runtime/slot_t16-table-64bit-id-vocab.mjs, internal/codegen/js2/slot_t16-table-64bit-id-vocab_test.go, compiler/carries_js2_t16-table-64bit-id-vocab.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T16Table64BitIdVocab(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T16Table64BitIdVocab(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t16-table-64bit-id-vocab surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t16-table-64bit-id-vocab.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t16-table-64bit-id-vocab.mjs` — the runtime module;
- `internal/codegen/js2/slot_t16-table-64bit-id-vocab_test.go` — the Go test;
- `compiler/carries_js2_t16-table-64bit-id-vocab.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §3 (64-bit id vocabulary). The contract this slot owes:

- Ids are full 64-bit vocabulary values resolved only via the id table.
- Never truncate ids to 32 bits anywhere.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t16-table-64bit-id-vocab`:

- `internal/codegen/js2/slot_t16-table-64bit-id-vocab.go` — implement the `T16Table64BitIdVocab` hook `slotT16Table64BitIdVocab`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t16-table-64bit-id-vocab.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t16-table-64bit-id-vocab_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t16-table-64bit-id-vocab.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/vocab`, `tables/vocab9`.

Positive round-trip: Load a 64-bit id vocabulary table and assert full-64-bit resolution round-trips, never truncating to 32 bits.

Refusals: id past vocabulary end; id colliding only in low 32 bits.

NegativeControl: Use a nonexistent id sharing a valid low half in `t.TempDir()`; refused. `TestSlot_Js2_T16Table64BitIdVocabNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

64-bit id vocabulary: ids are full 64-bit vocabulary values resolved only via the id table, never truncated to 32 bits anywhere. An id past the vocabulary end, or one colliding only in its low 32 bits, refuses.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
