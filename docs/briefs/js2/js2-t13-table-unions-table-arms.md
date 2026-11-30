# js2-t13-table-unions-table-arms

tier: pro
PATHS: internal/codegen/js2/slot_t13-table-unions-table-arms.go, internal/codegen/js2/runtime/slot_t13-table-unions-table-arms.mjs, internal/codegen/js2/slot_t13-table-unions-table-arms_test.go, compiler/carries_js2_t13-table-unions-table-arms.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T13TableUnionsTableArms(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T13TableUnionsTableArms(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t13-table-unions-table-arms surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t13-table-unions-table-arms.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t13-table-unions-table-arms.mjs` — the runtime module;
- `internal/codegen/js2/slot_t13-table-unions-table-arms_test.go` — the Go test;
- `compiler/carries_js2_t13-table-unions-table-arms.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §3 (unions, table arms). The contract this slot owes:

- Tag, then only the selected table arm; tag above arm count refuses every build.
- Selected arm built with declared defaults on every selection.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t13-table-unions-table-arms`:

- `internal/codegen/js2/slot_t13-table-unions-table-arms.go` — implement the `T13TableUnionsTableArms` hook `slotT13TableUnionsTableArms`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t13-table-unions-table-arms.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t13-table-unions-table-arms_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t13-table-unions-table-arms.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/arms`; `examples/ArmDefaults.schema`.

Positive round-trip: Load a table-arm union, decode only the selected arm, and assert the round trip with declared defaults on every selection.

Refusals: tag arm_count+1; selected arm truncated.

NegativeControl: Set tag to arm_count+1 in `t.TempDir()` copy; refused. `TestSlot_Js2_T13TableUnionsTableArmsNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Table-arm unions: a tag then only the selected table arm, with declared defaults on every selection. A tag above the arm count refuses in every build.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
