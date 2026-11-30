# js2-f03-block-form

tier: pro
PATHS: internal/codegen/js2/slot_f03-block-form.go, internal/codegen/js2/runtime/slot_f03-block-form.mjs, internal/codegen/js2/slot_f03-block-form_test.go, compiler/carries_js2_f03-block-form.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_F03BlockForm(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_F03BlockForm(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=f03-block-form surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_f03-block-form.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_f03-block-form.mjs` — the runtime module;
- `internal/codegen/js2/slot_f03-block-form_test.go` — the Go test;
- `compiler/carries_js2_f03-block-form.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §19 (the block form, the builder, the reflective read, the layout contract); `docs/FIXED-FORM-ALGORITHM.md` §2 framings. The contract this slot owes:

- Rows in blocks; `block/<name>.dump` is the canonical row-dump oracle.
- Row pitch/count checks refuse before any row reads.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `f03-block-form`:

- `internal/codegen/js2/slot_f03-block-form.go` — implement the `F03BlockForm` hook `slotF03BlockForm`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_f03-block-form.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_f03-block-form_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_f03-block-form.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/block`; `testdata/conformance/tables` `block/*.dump`.

Positive round-trip: Emit the block-form row dump and assert it matches `block/<name>.dump` byte for byte; row pitch and count are checked before the first row read.

Refusals: row count above capacity; one byte inside a row.

NegativeControl: Change one byte inside a block row in `t.TempDir()` copy; dump comparison goes red. `TestSlot_Js2_F03BlockFormNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

The block form: rows laid out in blocks, with `block/<name>.dump` as the canonical row-dump oracle. Row pitch and count are checked before any row read, and a row count above capacity refuses.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
