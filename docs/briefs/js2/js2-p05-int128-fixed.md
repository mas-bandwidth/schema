# js2-p05-int128-fixed

tier: pro
PATHS: internal/codegen/js2/slot_p05-int128-fixed.go, internal/codegen/js2/runtime/slot_p05-int128-fixed.mjs, internal/codegen/js2/slot_p05-int128-fixed_test.go, compiler/carries_js2_p05-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=p05-int128-fixed surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_p05-int128-fixed.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_p05-int128-fixed.mjs` — the runtime module;
- `internal/codegen/js2/slot_p05-int128-fixed_test.go` — the Go test;
- `compiler/carries_js2_p05-int128-fixed.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC.md` §4.3; `docs/PACKET-WIRE-ALGORITHM.md` §2.4 (WRITE_SCALAR), §3.3 (READ_FIELD/READ_SCALAR int128/fixed), §6. The contract this slot owes:

- `uint128` bare: two 64-bit values, low first. Bare `int128` / ranged `uint128` do not compile.
- `int128` ranged via `PUT_RANGED` over 128 bits; bytes equal `int64` where the range fits 64 bits.
- `fixed(I,F)`: offset = `raw-(min<<F)` in `bitlen(max-min)+F` bits, groups from the bottom; `min==max` costs ZERO bits.
- Reader refuses offset above raw span; `raw=(min<<F)+offset`; exact round trip, never clamped.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `p05-int128-fixed`:

- `internal/codegen/js2/slot_p05-int128-fixed.go` — implement the `P05Int128Fixed` hook `slotP05Int128Fixed`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_p05-int128-fixed.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_p05-int128-fixed_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_p05-int128-fixed.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `examples128/Ludicrous.schema`; `testdata/wire/ludicrous_state.bin/.bits`; §6.4 `fixed.txt`/`int128.txt`/`uint128.txt`.

Positive round-trip: Emit `examples128/Ludicrous.schema`, write and read `ludicrous_state` (bare `uint128`, ranged `int128`, `fixed(I,F)`), and assert byte-for-byte against the pinned `.bits`.

Refusals: fixed offset above raw span; truncation mid 128-bit group.

NegativeControl: Raise a fixed offset one above span in `t.TempDir()` copy; refused. `TestSlot_Js2_P05Int128FixedNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

128-bit and fixed-point ints: bare `uint128` is two 64-bit values low first; `int128` ranges via `PUT_RANGED` over 128 bits; `fixed(I,F)` writes the offset in `bitlen(max-min)+F` bits from the bottom (zero bits when `min==max`). The read refuses an offset above the raw span and never clamps.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
