tier: pro
PATHS: internal/codegen/odin/slot_p04-floats-compressed.go, internal/codegen/odin/runtime/slot_p04-floats-compressed.odin, internal/codegen/odin/slot_p04-floats-compressed_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_p04-floats-compressed_test.go: TestSlot_Odin_P04FloatsCompressed and TestSlot_Odin_P04FloatsCompressedNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=p04-floats-compressed surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (p04-floats-compressed: floats compressed).
- Spec: docs/SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.5 write, §3.4 read.
- float32/64: raw IEEE-754 bits; -0 and subnormals bit-exact; NaN and each infinity refused as non_finite_float on read.
- Compressed: steps=ceil(clamp((max-min)/res,1,4294967040)); wire_bits=bits_required(0,steps).
- Write: value checked finite and in [min,max] BEFORE quantizing; scaled rounds to f32 before +0.5; integer=floor(scaled+0.5) clamped to steps (quantization clamp only). No FMA.
- Read: integer>steps refuses; value=(integer/steps)*delta in f32, then +min.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_p04-floats-compressed.go`: `emitFloatsCompressed(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_p04-floats-compressed.odin`: the pre-wired entry point (`pub fn run` for zig, `run_p04` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_p04-floats-compressed_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): testdata/wire/compressed_probe.bin/.bits; bench_packet.bin; §6.4 float.txt/double.txt/compressed_float.txt.
  - Refusal cases:
  - NaN bits
  - +Inf bits
  - compressed integer steps+1
  - off-range finite write
  - NegativeControl (`TestSlot_Odin_P04FloatsCompressedNegativeControl`): Write integer steps+1 into a compressed field copy; read must refuse. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
