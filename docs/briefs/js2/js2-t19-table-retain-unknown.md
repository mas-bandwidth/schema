# js2-t19-table-retain-unknown

tier: pro
PATHS: internal/codegen/js2/slot_t19-table-retain-unknown.go, internal/codegen/js2/runtime/slot_t19-table-retain-unknown.mjs, internal/codegen/js2/slot_t19-table-retain-unknown_test.go, compiler/carries_js2_t19-table-retain-unknown.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t19-table-retain-unknown surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t19-table-retain-unknown.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t19-table-retain-unknown.mjs` — the runtime module;
- `internal/codegen/js2/slot_t19-table-retain-unknown_test.go` — the Go test;
- `compiler/carries_js2_t19-table-retain-unknown.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §6.6 (retain-unknown); conformance retain rows. The contract this slot owes:

- Unknown content retained byte-exact for rewrite where the case says retain; LoadReport states retained/retain_lost honestly.
- Refused second read leaves the first value alone (before/after saves are the oracle).

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t19-table-retain-unknown`:

- `internal/codegen/js2/slot_t19-table-retain-unknown.go` — implement the `T19TableRetainUnknown` hook `slotT19TableRetainUnknown`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t19-table-retain-unknown.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t19-table-retain-unknown_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t19-table-retain-unknown.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `testdata/conformance/tables` `retain/`, `retain-refusal/*.before.bin/.after.bin`, `retain-refusal-owed.txt`.

Positive round-trip: Rewrite a retained instance and assert unknown bytes are retained byte-exact; the LoadReport states retained/retain_lost honestly.

Refusals: refused second read moves retained bytes; unknown bytes dropped on rewrite.

NegativeControl: Apply retain-refusal and diff the save against `.after.bin`. `TestSlot_Js2_T19TableRetainUnknownNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Retain-unknown: unknown content is retained byte-exact for rewrite where the case says retain, and the LoadReport states retained/retain_lost honestly. A refused second read leaves the first value alone.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
