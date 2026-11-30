# js2-t10-table-keyed-arrays

tier: pro
PATHS: internal/codegen/js2/slot_t10-table-keyed-arrays.go, internal/codegen/js2/runtime/slot_t10-table-keyed-arrays.mjs, internal/codegen/js2/slot_t10-table-keyed-arrays_test.go, compiler/carries_js2_t10-table-keyed-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t10-table-keyed-arrays surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t10-table-keyed-arrays.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t10-table-keyed-arrays.mjs` — the runtime module;
- `internal/codegen/js2/slot_t10-table-keyed-arrays_test.go` — the Go test;
- `compiler/carries_js2_t10-table-keyed-arrays.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §3.2 (enum-keyed arrays on the wire: slots by name). The contract this slot owes:

- Kind 16. `N` is the number of slots present. Each present slot is a triple: key reference (the variant's fnv1a64 name hash), `L`, then `L` bytes of element.
- Placed by that key. Wire order is not compared to the reader's enum ordinal. An unknown key is skipped by its `L`. A slot the writer did not send keeps its default.
- A repeated key refuses the load (wire_damaged). A key reference of 0 refuses the load (wire_damaged). Kind 14 read as kind 16, or the reverse, is kind_mismatch.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t10-table-keyed-arrays`:

- `internal/codegen/js2/slot_t10-table-keyed-arrays.go` — implement the `T10TableKeyedArrays` hook `slotT10TableKeyedArrays`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t10-table-keyed-arrays.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t10-table-keyed-arrays_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t10-table-keyed-arrays.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/maps`, `tables/stream`.

Positive round-trip: Load an enum-keyed array (kind 16), place each element by its key reference, and assert the byte round trip; an unsent slot keeps its default.

Refusals: key reference 0; repeated key; kind 14 where kind 16 is declared.

NegativeControl: Duplicate a key in `t.TempDir()` copy where refused; read refuses. `TestSlot_Js2_T10TableKeyedArraysNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Enum-keyed arrays: kind 16 with each present slot a key-reference/`L`/element triple placed by that key's fnv1a64 name hash. Wire order is not compared to the enum ordinal; a repeated key or a key reference of 0 refuses `wire_damaged`, and kind 14 read as kind 16 (or the reverse) is `kind_mismatch`.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
