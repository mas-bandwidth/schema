# js2-t17-table-defaults-renames

tier: pro
PATHS: internal/codegen/js2/slot_t17-table-defaults-renames.go, internal/codegen/js2/runtime/slot_t17-table-defaults-renames.mjs, internal/codegen/js2/slot_t17-table-defaults-renames_test.go, compiler/carries_js2_t17-table-defaults-renames.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t17-table-defaults-renames surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t17-table-defaults-renames.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t17-table-defaults-renames.mjs` — the runtime module;
- `internal/codegen/js2/slot_t17-table-defaults-renames_test.go` — the Go test;
- `compiler/carries_js2_t17-table-defaults-renames.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` defaults/renames; §22.2 (the elision table). The contract this slot owes:

- Defaults initialize storage. A field is elided exactly per the §22.2 elision table (equal to its default, empty body, absent optional, null pointer, zero count, None union, as the row for its kind states); anything written rides in full, and present values win over defaults.
- Renames read under current name with the spec's lineage.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t17-table-defaults-renames`:

- `internal/codegen/js2/slot_t17-table-defaults-renames.go` — implement the `T17TableDefaultsRenames` hook `slotT17TableDefaultsRenames`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t17-table-defaults-renames.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t17-table-defaults-renames_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t17-table-defaults-renames.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `testdata/conformance/tables` packet-defaults (`sample-defaults`, `sample-empty`, `sample-short`, `zero-count`, `batch-defaults`).

Positive round-trip: Load the packet-defaults instances and assert defaults initialize storage, elision follows the §22.2 table, present values win over defaults, and renames read under the current name.

Refusals: present field zeroed must shift later decodes (no elision); renamed field at old position.

NegativeControl: Corrupt one present field's kind byte in a `t.TempDir()` copy; the verdict becomes a refusal and no later field decodes at a shifted offset. `TestSlot_Js2_T17TableDefaultsRenamesNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Table defaults and renames: defaults initialize storage and a field elides exactly per the §22.2 elision table (a field equal to its default does elide on the Form-1 wire); anything written rides in full and present values win over defaults. Renames read under the current name with the spec's lineage.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
