# js2-t01-table-scalars

tier: pro
PATHS: internal/codegen/js2/slot_t01-table-scalars.go, internal/codegen/js2/runtime/slot_t01-table-scalars.mjs, internal/codegen/js2/slot_t01-table-scalars_test.go, compiler/carries_js2_t01-table-scalars.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T01TableScalars(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T01TableScalars(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t01-table-scalars surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t01-table-scalars.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t01-table-scalars.mjs` — the runtime module;
- `internal/codegen/js2/slot_t01-table-scalars_test.go` — the Go test;
- `compiler/carries_js2_t01-table-scalars.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §3 (the wire), §4 (versioning and the one read — the read report), §22 (the write algorithm). The contract this slot owes:

- Table fields carry per-field references on the table wire (never the packet layout); follow §3 exactly.
- Read produces the §4 verdict (read/refused); `reports.txt` rows are the expectation.
- A refused case decodes nothing further; no partial value.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t01-table-scalars`:

- `internal/codegen/js2/slot_t01-table-scalars.go` — implement the `T01TableScalars` hook `slotT01TableScalars`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t01-table-scalars.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t01-table-scalars_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t01-table-scalars.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/scalars`; `testdata/conformance/tables` MANIFEST instance/report rows for scalar units.

Positive round-trip: Load a scalar table instance, produce the §4 verdict, and assert the `reports.txt` row matches the expectation.

Refusals: wire-refused instance must stay refused; accepted where report says refused.

NegativeControl: Flip one byte of a scalars wire in `t.TempDir()` copy; verdict becomes refused, never clamped. `TestSlot_Js2_T01TableScalarsNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Table scalars: a table field carries a per-field reference and kind on the table wire, never the packet layout. The read produces the §4 verdict, `reports.txt` rows are the expectation, and a refused case decodes nothing further.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
