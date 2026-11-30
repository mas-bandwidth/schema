# js2-p04-floats-compressed

tier: pro
PATHS: internal/codegen/js2/slot_p04-floats-compressed.go, internal/codegen/js2/runtime/slot_p04-floats-compressed.mjs, internal/codegen/js2/slot_p04-floats-compressed_test.go, compiler/carries_js2_p04-floats-compressed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/js2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_js2 -v -count=1 -run "^TestSlot_Js2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/js2/'
TAGS: lang=js2 slot=p04-floats-compressed surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema in the clean-room schema workspace, after the js2 documentation
(`docs/PORT-JS2.md`) and the slot-stub scaffold. This card edits only the four pre-wired
stubs laid down for this slot (list the edited files in PATHS):

- `internal/codegen/js2/slot_p04-floats-compressed.go` — the emitter hook;
- `internal/codegen/js2/runtime/slot_p04-floats-compressed.mjs` — the runtime module;
- `internal/codegen/js2/slot_p04-floats-compressed_test.go` — the Go test;
- `compiler/carries_js2_p04-floats-compressed.go` — the carried-construct gate.

## THE STANDARD

The js2 target is `docs/PORT-JS2.md` (THE OVERVIEW, THE WIRE CONTRACT, NAMES, THE RUNTIME,
THE SLOTS, THE HARNESS): plain ES2024 `.mjs`, zero TypeScript, one ES module per schema
file, proved under `node` (Node v26) through the js2run harness in `t.TempDir()`. The wire
for this slot is `docs/SPEC.md` §4.3; `docs/PACKET-WIRE-ALGORITHM.md` §2.5 (compressed float, write), §3.4 (compressed float, read), §6. The contract this slot owes:

- `float32/64`: raw IEEE-754 bits; `-0` and subnormals bit-exact; NaN and each infinity refused as `non_finite_float` on read.
- Compressed: `steps=ceil(clamp((max-min)/res,1,4294967040))`; `wire_bits=bits_required(0,steps)`.
- Write: value checked finite and in `[min,max]` BEFORE quantizing; scaled rounds to f32 before `+0.5`; `integer=floor(scaled+0.5)` clamped to steps (quantization clamp only). No FMA.
- Read: `integer>steps` refuses; `value=(integer/steps)*delta` in f32, then `+min`.

The emitter and the test read the corpus files below at test time and never hardcode the
fixture bytes into the generated `.mjs` or the Go test; the oracle is the file, not a hex
literal.

## THE TASK

Fill the four stubs for `p04-floats-compressed`:

- `internal/codegen/js2/slot_p04-floats-compressed.go` — implement the `P04FloatsCompressed` hook `slotP04FloatsCompressed`:
  walk `ir.Unit` for this slot's constructs and emit their `.mjs`.
- `internal/codegen/js2/runtime/slot_p04-floats-compressed.mjs` — the ES2024 runtime the emitted module imports.
- `internal/codegen/js2/slot_p04-floats-compressed_test.go` — generate a minimal unit, emit it, and run it
  under `node` through the js2run harness in `t.TempDir()`, asserting the corpus verdict and the
  negative control.
- `compiler/carries_js2_p04-floats-compressed.go` — the `registerCarried("js2", ...)` call that adds the
  slot's carried construct, so the compiler refuses a unit whose constructs the leg does not carry.

Corpus vectors: `testdata/wire/compressed_probe.bin/.bits`; `bench_packet.bin`; §6.4 `float.txt`/`double.txt`/`compressed_float.txt`.

Positive round-trip: Emit the compressed-float unit, write and read `compressed_probe`, and assert byte-for-byte against the pinned `.bits`; plain float/double round-trip bit-exact including `-0` and subnormals.

Refusals: NaN bits; +Inf bits; compressed integer steps+1; off-range finite write.

NegativeControl: Write integer `steps+1` into a compressed field copy in `t.TempDir()`; read must refuse. `TestSlot_Js2_P04FloatsCompressedNegativeControl`
runs the same harness on the corrupted copy in `t.TempDir()` and must see it refuse.

## PUBLIC TEXT

Floats and compressed floats: plain float32/64 are raw IEEE-754 bits with `-0` and subnormals bit-exact; NaN and every infinity are refused `non_finite_float`. A compressed float quantizes `steps` from the declared range, checks finiteness and bounds before quantizing, and refuses an integer above `steps` on read.

## REPORT

36 briefs rendered under `docs/briefs/js2/` (one per slot in `docs/briefs/SLOT-DIGESTS.md`);
the `DONE-WHEN` command exits 0; the four files named in PATHS are the edited files.
