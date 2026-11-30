# js2-t03-table-int128-fixed

tier: pro
PATHS: internal/codegen/js2/slot_t03-table-int128-fixed.go, internal/codegen/js2/runtime/slot_t03-table-int128-fixed.mjs, internal/codegen/js2/slot_t03-table-int128-fixed_test.go, compiler/carries_js2_t03-table-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T03TableInt128Fixed(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T03TableInt128Fixed(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t03-table-int128-fixed surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t03-table-int128-fixed.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t03-table-int128-fixed.mjs` — the runtime module;
- `internal/codegen/js2/slot_t03-table-int128-fixed_test.go` — the Go test;
- `compiler/carries_js2_t03-table-int128-fixed.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §3 (int128/fixed). The contract this slot owes:

- Table 128-bit and scaled encodings with the never-clamp rule.
- Evolution verdict follows the §4 report class for the case.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t03-table-int128-fixed`:

- `internal/codegen/js2/slot_t03-table-int128-fixed.go` — implement the `T03TableInt128Fixed` hook `slotT03TableInt128Fixed`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t03-table-int128-fixed.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t03-table-int128-fixed_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t03-table-int128-fixed.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/scalars`; `examples128/Ludicrous.schema` instances.

Positive round-trip: Load a table 128-bit/fixed instance and assert a byte round trip with the never-clamp rule; the evolution verdict follows the §4 report class.

Refusals: fixed offset above span; truncated 128-bit field.

NegativeControl: Raise a table fixed offset above span in `t.TempDir()` copy; refused. `TestSlot_Js2_T03TableInt128FixedNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Table 128-bit and fixed-point scalars: the 128-bit and scaled encodings follow the never-clamp rule, and a fixed offset above the raw span or a truncated 128-bit field refuses.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
