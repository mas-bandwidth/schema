tier: pro
PATHS: internal/codegen/lobster2/slot_p04-floats-compressed.go, internal/codegen/lobster2/runtime/slot_p04-floats-compressed.lobster, internal/codegen/lobster2/slot_p04-floats-compressed_test.go, compiler/carries_lobster2_p04-floats-compressed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/lobster2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/lobster2/'
TAGS: lang=lobster2 slot=p04-floats-compressed surface=packet wave=secondary

THE REPOSITORY. In the clean-room schema workspace, the `lobster2` backend of the schema compiler emits Lobster source for the v2026.8 toolchain and runs it under the `lobster2run` harness (`docs/PORT-LOBSTER2.md`). The port is 36 pre-wired slots; this card wires slot `p04-floats-compressed` (surface `packet`). The foundation already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing, so this slot is standalone. The slot owns four stub files, all present and red at base: the emitter hook `internal/codegen/lobster2/slot_p04-floats-compressed.go` (a `slotP04FloatsCompressed` registered with `registerSlot`), the checked-in runtime `internal/codegen/lobster2/runtime/slot_p04-floats-compressed.lobster`, the test `internal/codegen/lobster2/slot_p04-floats-compressed_test.go` (`TestSlot_Lobster2_P04FloatsCompressed` and `TestSlot_Lobster2_P04FloatsCompressedNegativeControl`), and the carry registration `compiler/carries_lobster2_p04-floats-compressed.go`. Edit exactly the files in PATHS; leave every other file alone.

THE STANDARD. The porting contract is `docs/PORT-LOBSTER2.md`. The wire law for this slot is docs/SPEC.md §4.3, and docs/PACKET-WIRE-ALGORITHM.md §2.5 (compressed float, write) and §3.4 (compressed float, read). Read `docs/lang/lobster/` (`language_reference.md`, `language_spec.md`, `type_checker.md`) for the Lobster facts the port is written against: `int` is signed 64-bit on every platform, `string` is the byte buffer, and the bitwise operators are signed, so every unsigned shift and complement is masked to width. Implement the codec from the algorithm pages and prove it against the oracles named there in their order. Never hardcode a fixture's bytes or bit counts into the emitter or the runtime: the emitter walks `ir.Unit` for exactly the constructs this slot names, the runtime implements each primitive once, and the oracle decides. A byte encoded differently is a byte that does not come back; do not re-pin a golden under an unchanged schema.

- `float32`/`float64`: raw IEEE-754 bits; -0 and subnormals bit-exact; NaN and each infinity refused as `non_finite_float` on read.
- Compressed: `steps=ceil(clamp((max-min)/res,1,4294967040))`; `wire_bits=bits_required(0,steps)`.
- Write: value checked finite and in [min,max] BEFORE quantizing; scaled rounds to f32 before +0.5; `integer=floor(scaled+0.5)` clamped to steps (quantization clamp only). No FMA.
- Read: integer>steps refuses; `value=(integer/steps)*delta` in f32, then +min.

THE TASK. Wire the slot's codec.
- Go hook: `slotP04FloatsCompressed` in `internal/codegen/lobster2/slot_p04-floats-compressed.go`, replacing the `slotUnimplemented("p04-floats-compressed")` return with an emitter that walks `ir.Unit` for exactly the constructs this slot names and emits the Lobster declarations and codec bodies into the unit's files.
- Runtime: `internal/codegen/lobster2/runtime/slot_p04-floats-compressed.lobster`, the checked-in Lobster primitives the generated `<Base>.lobster` files import.
- Carry: `compiler/carries_lobster2_p04-floats-compressed.go` registers the constructs this slot carries via `registerCarried("lobster2", construct)`.
- Corpus: testdata/wire/compressed_probe.bin/.bits; bench_packet.bin; §6.4 float.txt/double.txt/compressed_float.txt.
- Positive round-trip: Read each golden, write the value back, and require the bytes and the `.bits` logical bit count to be identical.
- Refusals: NaN bits; +Inf bits; compressed integer steps+1; off-range finite write; each refuses by name and nothing further decodes.
- NegativeControl: Write integer steps+1 into a compressed field copy; read must refuse; `TestSlot_Lobster2_P04FloatsCompressedNegativeControl` drives this through `lobster2run` and asserts the mutation goes red, never a silent accept or a clamp.

PUBLIC TEXT. Technical description only: the constructs this slot names, their wire encoding, the oracle corpus, the named refusals, and the negative control. No process, no tooling, no people; list the edited files in PATHS.

REPORT. List the edited files in PATHS and state that `DONE-WHEN` is green: the slot's corpus accepted exactly, its refusals refused by name, and its negative control went red where the digest says. No other file changed.
