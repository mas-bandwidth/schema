# js2-f06-cards-table

tier: pro
PATHS: internal/codegen/js2/slot_f06-cards-table.go, internal/codegen/js2/runtime/slot_f06-cards-table.mjs, internal/codegen/js2/slot_f06-cards-table_test.go, compiler/carries_js2_f06-cards-table.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_F06CardsTable(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_F06CardsTable(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=f06-cards-table surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_f06-cards-table.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_f06-cards-table.mjs` — the runtime module;
- `internal/codegen/js2/slot_f06-cards-table_test.go` — the Go test;
- `compiler/carries_js2_f06-cards-table.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/FIXED-FORM-ALGORITHM.md` §1–§4 (fixed-form core); `tables/cards`. The contract this slot owes:

- Cards compose the table form for `Card.schema`; the `cards` testdata is the oracle.
- Order: fixed identity (f01) first, then the table constructs `Card.schema` uses.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `f06-cards-table`:

- `internal/codegen/js2/slot_f06-cards-table.go` — implement the `F06CardsTable` hook `slotF06CardsTable`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_f06-cards-table.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_f06-cards-table_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_f06-cards-table.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/cards`, `tables/cards/testdata`.

Positive round-trip: Compose the `Card.schema` table form — fixed identity first, then the table constructs — and assert the byte-for-byte round trip against `tables/cards/testdata`.

Refusals: composition order wrong (bytes differ); packet-typed field violating packet refusals.

NegativeControl: Flip a byte in a cards wire copy; refuse or rewrite-differ, never silently accept. `TestSlot_Js2_F06CardsTableNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

The cards table: `Card.schema` composes the table form as fixed identity first, then the table constructs it uses. A wrong composition order differs in bytes, a packet-typed field honors packet refusals, and a flipped byte refuses or rewrites differently, never silently accepted.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
