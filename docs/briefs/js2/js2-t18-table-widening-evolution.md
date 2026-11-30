# js2-t18-table-widening-evolution

tier: pro
PATHS: internal/codegen/js2/slot_t18-table-widening-evolution.go, internal/codegen/js2/runtime/slot_t18-table-widening-evolution.mjs, internal/codegen/js2/slot_t18-table-widening-evolution_test.go, compiler/carries_js2_t18-table-widening-evolution.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T18TableWideningEvolution(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T18TableWideningEvolution(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t18-table-widening-evolution surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t18-table-widening-evolution.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t18-table-widening-evolution.mjs` — the runtime module;
- `internal/codegen/js2/slot_t18-table-widening-evolution_test.go` — the Go test;
- `compiler/carries_js2_t18-table-widening-evolution.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` evolution (§2.10, §21); §4 (versioning, the one read, the LoadReport). The contract this slot owes:

- Widening accepts older layouts and reports widened (unknown/widened/retained/retain_lost).
- Unwidenable layouts refuse with the named report class.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t18-table-widening-evolution`:

- `internal/codegen/js2/slot_t18-table-widening-evolution.go` — implement the `T18TableWideningEvolution` hook `slotT18TableWideningEvolution`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t18-table-widening-evolution.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t18-table-widening-evolution_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t18-table-widening-evolution.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: conformance `report-values/<case>.json` + message-prior cases.

Positive round-trip: Load an older layout and assert the widened value matches the `report-values/<case>.json`.

Refusals: report-refused case accepted; widened value != report-values JSON.

NegativeControl: Feed a report-refused case; any accepted decode fails. `TestSlot_Js2_T18TableWideningEvolutionNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Widening evolution: an older layout reads with a widened verdict (unknown/widened/retained/retain_lost), and an unwidenable layout refuses with its named report class.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
