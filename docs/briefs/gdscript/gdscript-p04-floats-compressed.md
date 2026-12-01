tier: pro
PATHS: internal/codegen/gdscript/slot_p04-floats-compressed.go, internal/codegen/gdscript/runtime/slot_p04-floats-compressed.gd, internal/codegen/gdscript/slot_p04-floats-compressed_test.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_p04-floats-compressed_test.go: TestSlot_GDScript_P04FloatsCompressed and TestSlot_GDScript_P04FloatsCompressedNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=p04-floats-compressed surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (p04-floats-compressed: floats compressed).
- Spec: docs/SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.5 write, §3.4 read.
- float32/64: raw IEEE-754 bits; -0 and subnormals bit-exact; NaN and each infinity refused as non_finite_float on read.
- Compressed: steps=ceil(clamp((max-min)/res,1,4294967040)); wire_bits=bits_required(0,steps).
- Write: value checked finite and in [min,max] BEFORE quantizing; scaled rounds to f32 before +0.5; integer=floor(scaled+0.5) clamped to steps (quantization clamp only). No FMA.
- Read: integer>steps refuses; value=(integer/steps)*delta in f32, then +min.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_p04-floats-compressed.go`: `slotP04FloatsCompressed() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_p04-floats-compressed.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_p04-floats-compressed_test.go`:
  - Positive round-trip (`TestSlot_GDScript_P04FloatsCompressed` — decode -> verify fields -> re-encode byte-identical): testdata/wire/compressed_probe.bin/.bits; bench_packet.bin; §6.4 float.txt/double.txt/compressed_float.txt.
  - Refusal cases (`TestSlot_GDScript_P04FloatsCompressed`): NaN bits;+Inf bits;compressed integer steps+1;off-range finite write.
  - NegativeControl (`TestSlot_GDScript_P04FloatsCompressedNegativeControl`): Write integer steps+1 into a compressed field copy; read must refuse. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
