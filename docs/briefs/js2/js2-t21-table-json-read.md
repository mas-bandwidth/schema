# js2-t21-table-json-read

tier: pro
PATHS: internal/codegen/js2/slot_t21-table-json-read.go, internal/codegen/js2/runtime/slot_t21-table-json-read.mjs, internal/codegen/js2/slot_t21-table-json-read_test.go, compiler/carries_js2_t21-table-json-read.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T21TableJsonRead(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T21TableJsonRead(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t21-table-json-read surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t21-table-json-read.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t21-table-json-read.mjs` — the runtime module;
- `internal/codegen/js2/slot_t21-table-json-read_test.go` — the Go test;
- `compiler/carries_js2_t21-table-json-read.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §16 (the text form: JSON in and out of one table). The contract this slot owes:

- Member names match fields; number/text rules per §16; json-hostile verdicts are law.
- Repeated members are damage where stated; unknown members per spec, never guessed.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t21-table-json-read`:

- `internal/codegen/js2/slot_t21-table-json-read.go` — implement the `T21TableJsonRead` hook `slotT21TableJsonRead`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t21-table-json-read.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t21-table-json-read_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t21-table-json-read.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `testdata/conformance/tables` `json/<instance>.json`, `json-hostile/<case>/` + verdicts.

Positive round-trip: Read `json/<instance>.json` into a table and assert the round trip; member names match fields and json-hostile verdicts hold.

Refusals: hostile case with refused verdict; repeated member where refused.

NegativeControl: Duplicate a member in `t.TempDir()` JSON where refused; read refuses. `TestSlot_Js2_T21TableJsonReadNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

JSON read: member names match fields with number/text rules per §16; json-hostile verdicts are law, a repeated member is damage where stated, and unknown members follow the spec, never a guess.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
