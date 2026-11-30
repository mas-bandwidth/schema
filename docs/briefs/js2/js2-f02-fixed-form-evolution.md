# js2-f02-fixed-form-evolution

tier: pro
PATHS: internal/codegen/js2/slot_f02-fixed-form-evolution.go, internal/codegen/js2/runtime/slot_f02-fixed-form-evolution.mjs, internal/codegen/js2/slot_f02-fixed-form-evolution_test.go, compiler/carries_js2_f02-fixed-form-evolution.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=f02-fixed-form-evolution surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_f02-fixed-form-evolution.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_f02-fixed-form-evolution.mjs` — the runtime module;
- `internal/codegen/js2/slot_f02-fixed-form-evolution_test.go` — the Go test;
- `compiler/carries_js2_f02-fixed-form-evolution.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/FIXED-FORM-ALGORITHM.md` §5 (evolution: the fixed table reads backward, never forward — BASELINE, COMPILE(lock, T), LOAD(R, file) by hash). The contract this slot owes:

- Reads layouts recorded in the lineage lock, including retired ones, under writer-range rules.
- Invented layouts refuse.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `f02-fixed-form-evolution`:

- `internal/codegen/js2/slot_f02-fixed-form-evolution.go` — implement the `F02FixedFormEvolution` hook `slotF02FixedFormEvolution`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_f02-fixed-form-evolution.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_f02-fixed-form-evolution_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_f02-fixed-form-evolution.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `internal/fixedvector` evolution vectors; retired-layout cases.

Positive round-trip: Load a retired layout recorded in the lineage lock, decode it under the writer-range rule, and assert the byte-for-byte round trip the evolution vector pins.

Refusals: layout absent from lock; retired layout past writer range.

NegativeControl: Present an unrecorded layout id in `t.TempDir()` copy; refused. `TestSlot_Js2_F02FixedFormEvolutionNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Fixed-form evolution: the reader selects a layout by hash from the lineage lock and never parses a stranger. Retired layouts read under writer-range rules; a layout absent from the lock, or a retired layout past its writer range, is refused by name.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
