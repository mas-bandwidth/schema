# js2-p07-packet-arrays

tier: pro
PATHS: internal/codegen/js2/slot_p07-packet-arrays.go, internal/codegen/js2/runtime/slot_p07-packet-arrays.mjs, internal/codegen/js2/slot_p07-packet-arrays_test.go, compiler/carries_js2_p07-packet-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=p07-packet-arrays surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_p07-packet-arrays.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_p07-packet-arrays.mjs` — the runtime module;
- `internal/codegen/js2/slot_p07-packet-arrays_test.go` — the Go test;
- `compiler/carries_js2_p07-packet-arrays.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC.md` §4.6 (shape checks); `docs/PACKET-WIRE-ALGORITHM.md` §2.3 (WRITE_FIELD), §3.3 (READ_FIELD/READ_SCALAR), §6. The contract this slot owes:

- `[N]T`: `N` elements back to back, no count.
- `[Min..N]T`/`[..N]T`: count as `PUT_RANGED` over `[Min,N]`, then that many elements; count bounded before iteration in every build.
- Elements past used count not rewritten. Bulk `[N]uint8` only at proven byte boundary, else per-byte loop.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `p07-packet-arrays`:

- `internal/codegen/js2/slot_p07-packet-arrays.go` — implement the `P07PacketArrays` hook `slotP07PacketArrays`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_p07-packet-arrays.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_p07-packet-arrays_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_p07-packet-arrays.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `examples/Wire.schema` counted `[1..8]`; `testdata/wire/probearray.bin/.bits`; `bench_ints.bin`.

Positive round-trip: Emit the counted-array unit, write and read `probearray` (fixed and counted arrays), and assert byte-for-byte against the pinned `.bits`.

Refusals: count below `Min` and above `N`; array truncated mid-element.

NegativeControl: Set a counted count to `N+1` in `t.TempDir()` copy; refuse before iterating. `TestSlot_Js2_P07PacketArraysNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Packet arrays: `[N]T` is `N` elements back to back with no count; `[Min..N]T`/`[..N]T` write a ranged count then that many elements. The count is bounded before iteration in every build, and a count below `Min` or above `N` refuses.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
