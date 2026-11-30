# js2-p02-int-bits

tier: pro
PATHS: internal/codegen/js2/slot_p02-int-bits.go, internal/codegen/js2/runtime/slot_p02-int-bits.mjs, internal/codegen/js2/slot_p02-int-bits_test.go, compiler/carries_js2_p02-int-bits.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P02IntBits(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P02IntBits(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=p02-int-bits surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_p02-int-bits.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_p02-int-bits.mjs` — the runtime module;
- `internal/codegen/js2/slot_p02-int-bits_test.go` — the Go test;
- `compiler/carries_js2_p02-int-bits.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC.md` §4.3 (field types and their wire encodings), §4.6 (shape checks); `docs/PACKET-WIRE-ALGORITHM.md` §1.1 (PUT_BITS/GET_BITS), §1.4 (groups wider than 32), §2.4 (WRITE_SCALAR), §6. The contract this slot owes:

- `bits(N)`: `PUT_VALUE(value,N)`, `N` in `[1,64]`; wider than 32 splits low-32 first.
- bare `intN`/`uintN`: exactly `N` raw bits; signed casts to same-width unsigned first (sign-extension corrupts).
- `bool`: one bit. Exhaustion mid-field refuses (`bits_read+n <= 8*num_bytes` checked first).
- `PUT_BITS`/`GET_BITS` width is `[1,32]`; degenerate widths emit no call.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `p02-int-bits`:

- `internal/codegen/js2/slot_p02-int-bits.go` — implement the `P02IntBits` hook `slotP02IntBits`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_p02-int-bits.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_p02-int-bits_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_p02-int-bits.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `examples/Wire.schema` (bits 9/33/64); `testdata/wire/probebits.bin/.bits`; `bench_bits.bin/.bits`.

Positive round-trip: Emit the bits 9/33/64 unit, write and read `probebits` and `bench_bits`, and assert byte-for-byte against the pinned `.bits` (low-32-first for wide values).

Refusals: truncated final byte; write value not fitting declared width.

NegativeControl: Truncate `probebits` by one byte in `t.TempDir()` copy; reads past the end must refuse. `TestSlot_Js2_P02IntBitsNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Integer bits: `bits(N)` writes `N` bits in `[1,64]`, splitting low-32 first past 32; bare `intN`/`uintN` are exactly `N` raw bits with signed cast to same-width unsigned first; `bool` is one bit. Exhaustion mid-field refuses before the read.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
