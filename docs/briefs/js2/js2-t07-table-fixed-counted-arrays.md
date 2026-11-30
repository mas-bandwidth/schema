# js2-t07-table-fixed-counted-arrays

tier: pro
PATHS: internal/codegen/js2/slot_t07-table-fixed-counted-arrays.go, internal/codegen/js2/runtime/slot_t07-table-fixed-counted-arrays.mjs, internal/codegen/js2/slot_t07-table-fixed-counted-arrays_test.go, compiler/carries_js2_t07-table-fixed-counted-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T07TableFixedCountedArrays(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T07TableFixedCountedArrays(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t07-table-fixed-counted-arrays surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t07-table-fixed-counted-arrays.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t07-table-fixed-counted-arrays.mjs` — the runtime module;
- `internal/codegen/js2/slot_t07-table-fixed-counted-arrays_test.go` — the Go test;
- `compiler/carries_js2_t07-table-fixed-counted-arrays.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §3 (arrays). The contract this slot owes:

- Fixed arrays: no count. Counted arrays: count bounded before iteration.
- Tail past used count keeps prior storage.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t07-table-fixed-counted-arrays`:

- `internal/codegen/js2/slot_t07-table-fixed-counted-arrays.go` — implement the `T07TableFixedCountedArrays` hook `slotT07TableFixedCountedArrays`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t07-table-fixed-counted-arrays.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t07-table-fixed-counted-arrays_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t07-table-fixed-counted-arrays.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/lists`, `tables/stream`.

Positive round-trip: Load fixed and counted array tables and assert the byte round trip; the counted count is bounded before iteration.

Refusals: count max+1; fixed array truncated one element.

NegativeControl: Set count to max+1 in `t.TempDir()` copy; refused before iterating. `TestSlot_Js2_T07TableFixedCountedArraysNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Table arrays: a fixed array carries no count and a counted array's count is bounded before iteration. The tail past the used count keeps prior storage, and a count above the bound refuses.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
