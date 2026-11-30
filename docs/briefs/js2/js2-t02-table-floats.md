# js2-t02-table-floats

tier: pro
PATHS: internal/codegen/js2/slot_t02-table-floats.go, internal/codegen/js2/runtime/slot_t02-table-floats.mjs, internal/codegen/js2/slot_t02-table-floats_test.go, compiler/carries_js2_t02-table-floats.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T02TableFloats(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T02TableFloats(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t02-table-floats surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t02-table-floats.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t02-table-floats.mjs` — the runtime module;
- `internal/codegen/js2/slot_t02-table-floats_test.go` — the Go test;
- `compiler/carries_js2_t02-table-floats.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §3 (floats), §4, §22.2 (Form `1`: a body, field by field — the elision table). The contract this slot owes:

- Table float encoding with the non-finite rule: NaN, signalling NaN, each infinity refused; `-0`/subnormals bit-exact.
- Defaults initialize storage. Elision is per the §22.2 table: a plain float whose bit pattern equals its default is elided (`-0` against a `+0` default rides, bit pattern as held); a compressed float elides when its value equals the default (`-0` counts as `+0` there). A non-optional float field holding its declared default DOES elide on the Form-1 wire.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t02-table-floats`:

- `internal/codegen/js2/slot_t02-table-floats.go` — implement the `T02TableFloats` hook `slotT02TableFloats`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t02-table-floats.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t02-table-floats_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t02-table-floats.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/scalars` float instances; conformance float report rows.

Positive round-trip: Load a float table instance, assert finite floats round-trip bit-exact (`-0`/subnormals included) and the §4 verdict matches the conformance report rows.

Refusals: NaN payload bits; infinity bits.

NegativeControl: Write NaN bits into a float field copy in `t.TempDir()`; refused as non-finite. `TestSlot_Js2_T02TableFloatsNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Table floats: the non-finite rule refuses NaN and each infinity, with `-0` and subnormals bit-exact. Elision follows the §22.2 table — a plain float whose bit pattern equals its default elides (a `-0` against a `+0` default rides, as held), and a compressed float elides when its value equals the default, so a non-optional float holding its declared default does elide on the Form-1 wire.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
