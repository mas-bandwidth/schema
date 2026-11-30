# js2-t15-table-packet-types

tier: pro
PATHS: internal/codegen/js2/slot_t15-table-packet-types.go, internal/codegen/js2/runtime/slot_t15-table-packet-types.mjs, internal/codegen/js2/slot_t15-table-packet-types_test.go, compiler/carries_js2_t15-table-packet-types.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T15TablePacketTypes(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_T15TablePacketTypes(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=t15-table-packet-types surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_t15-table-packet-types.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_t15-table-packet-types.mjs` — the runtime module;
- `internal/codegen/js2/slot_t15-table-packet-types_test.go` — the Go test;
- `compiler/carries_js2_t15-table-packet-types.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC-TABLES.md` §3 (packet-typed fields); `docs/PACKET-WIRE-ALGORITHM.md` (the embedded packet wire). The contract this slot owes:

- Embedded packet value is bit-packed LSB-first with packet refusals unchanged.
- Following table fields resume at the table position after the packet value, never a guessed boundary.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `t15-table-packet-types`:

- `internal/codegen/js2/slot_t15-table-packet-types.go` — implement the `T15TablePacketTypes` hook `slotT15TablePacketTypes`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_t15-table-packet-types.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_t15-table-packet-types_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_t15-table-packet-types.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `tables/messages`; `testdata/wire` goldens of the embedded type.

Positive round-trip: Load a packet-typed table field, decode the embedded value LSB-first, and assert the following fields resume at the correct table position (byte round trip).

Refusals: NaN inside embedded packet; packet truncated mid-value.

NegativeControl: Flip a float to NaN inside the embedded packet copy in `t.TempDir()`; table read refuses. `TestSlot_Js2_T15TablePacketTypesNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Packet-typed table fields: the embedded packet value is bit-packed LSB-first with packet refusals unchanged, and following table fields resume at the table position after the packet value, never a guessed boundary.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
