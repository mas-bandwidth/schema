# js2-t06-table-by-value-pointers

tier: pro
PATHS: internal/codegen/js2/slot_t06-table-by-value-pointers.go, internal/codegen/js2/runtime/slot_t06-table-by-value-pointers.mjs, internal/codegen/js2/slot_t06-table-by-value-pointers_test.go, compiler/carries_js2_t06-table-by-value-pointers.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T06TableByValuePointers(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T06TableByValuePointers(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t06-table-by-value-pointers surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t06-table-by-value-pointers.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t06-table-by-value-pointers.mjs` — the runtime module;
- `internal/codegen/js2/slot_t06-table-by-value-pointers_test.go` — the Go test;
- `compiler/carries_js2_t06-table-by-value-pointers.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §3 (pointers); §3.1 (pointers on the wire: a flat node table). The contract this slot owes:

- References name id-table slots, never invented byte offsets.
- Dangling or wrong-kind references refuse; target decoded at its table position.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t06-table-by-value-pointers`:

- `internal/codegen/js2/slot_t06-table-by-value-pointers.go` — implement the `T06TableByValuePointers` hook `slotT06TableByValuePointers`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t06-table-by-value-pointers.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t06-table-by-value-pointers_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t06-table-by-value-pointers.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/pointers`.

Positive round-trip: Load a pointer table, dereference each field through the id-table slot, and assert the byte round trip.

Refusals: reference past id table end; wrong-kind reference.

NegativeControl: Point a reference past the id table in `t.TempDir()` copy; refused. `TestSlot_Js2_T06TableByValuePointersNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Table pointers: a reference names an id-table slot, never an invented byte offset, and the target is decoded at its table position. A dangling or wrong-kind reference refuses.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
