# js2-t11-table-maps

tier: pro
PATHS: internal/codegen/js2/slot_t11-table-maps.go, internal/codegen/js2/runtime/slot_t11-table-maps.mjs, internal/codegen/js2/slot_t11-table-maps_test.go, compiler/carries_js2_t11-table-maps.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T11TableMaps(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T11TableMaps(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t11-table-maps surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t11-table-maps.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t11-table-maps.mjs` — the runtime module;
- `internal/codegen/js2/slot_t11-table-maps_test.go` — the Go test;
- `compiler/carries_js2_t11-table-maps.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §2.8 (maps; wire in §3), §22.2.1 (arrays, unions and maps). The contract this slot owes:

- Count then key/value pairs; count bounded before iteration.
- Repeated keys are damage (duplicate retired): refuse, never last-wins.
- Success fully initializes the map; refusal leaves output unspecified.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t11-table-maps`:

- `internal/codegen/js2/slot_t11-table-maps.go` — implement the `T11TableMaps` hook `slotT11TableMaps`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t11-table-maps.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t11-table-maps_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t11-table-maps.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/maps`; MANIFEST map instances + report rows.

Positive round-trip: Load a map table and assert the key/value pairs round-trip (ascending key order); a repeated key refuses, never last-wins.

Refusals: repeated map key; count above bound.

NegativeControl: Duplicate a map key in `t.TempDir()` copy; refused. `TestSlot_Js2_T11TableMapsNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Table maps: count then key/value pairs, with the count bounded before iteration. A repeated key is damage and refuses, never last-wins; success fully initializes the map.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
