# js2-t14-table-unions-any-arm

tier: pro
PATHS: internal/codegen/js2/slot_t14-table-unions-any-arm.go, internal/codegen/js2/runtime/slot_t14-table-unions-any-arm.mjs, internal/codegen/js2/slot_t14-table-unions-any-arm_test.go, compiler/carries_js2_t14-table-unions-any-arm.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t14-table-unions-any-arm surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t14-table-unions-any-arm.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t14-table-unions-any-arm.mjs` — the runtime module;
- `internal/codegen/js2/slot_t14-table-unions-any-arm_test.go` — the Go test;
- `compiler/carries_js2_t14-table-unions-any-arm.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §3 (unions, any arm). The contract this slot owes:

- Any-arm payloads decoded by their own rules at the table position.
- Unknown arms follow the case's report class (unknown retained vs refused), never a guess.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t14-table-unions-any-arm`:

- `internal/codegen/js2/slot_t14-table-unions-any-arm.go` — implement the `T14TableUnionsAnyArm` hook `slotT14TableUnionsAnyArm`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t14-table-unions-any-arm.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t14-table-unions-any-arm_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t14-table-unions-any-arm.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/arms`; conformance union report rows.

Positive round-trip: Load an any-arm union, decode each payload by its own rules at the table position, and assert the report class matches the conformance rows.

Refusals: unknown tag where report says refused; wrong arm body under kept tag.

NegativeControl: Swap another arm's body under a kept tag in `t.TempDir()`; must not accept as the named arm. `TestSlot_Js2_T14TableUnionsAnyArmNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Any-arm unions: payloads decode by their own rules at the table position, and an unknown arm follows the case's report class (unknown retained vs refused), never a guess.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
