tier: pro
PATHS: internal/codegen/csharp2/slot_p04-floats-compressed.go, internal/codegen/csharp2/runtime/slot_p04-floats-compressed.cs, internal/codegen/csharp2/slot_p04-floats-compressed_test.go, compiler/carries_csharp2_p04-floats-compressed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=p04-floats-compressed surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_p04-floats-compressed.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_p04-floats-compressed.cs`, the slot's Go test
`internal/codegen/csharp2/slot_p04-floats-compressed_test.go`, and the compiler carry
registration `compiler/carries_csharp2_p04-floats-compressed.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC.md` §4.3; `docs/PACKET-WIRE-ALGORITHM.md` §2.5, §3.4). The normative sources are `docs/SPEC.md` §4.3 and `docs/PACKET-WIRE-ALGORITHM.md` §2.5 (compressed float write) and §3.4 (compressed float read); the oracle is §6 and the §6.4 float/double/compressed_float rows. A bare float rides its raw IEEE-754 bits (`-0` and subnormals bit-exact; NaN and each infinity refused as `non_finite_float` on read). A compressed float: `steps=ceil(clamp((max-min)/res,1,4294967040))`, `wire_bits=bits_required(0,steps)`; the value is checked finite and in `[min,max]` before quantizing, the scaled value rounds to f32 before `+0.5`, `integer=floor(scaled+0.5)` clamped to steps (quantization clamp only), no FMA; read refuses `integer>steps` and computes `value=(integer/steps)*delta` in f32 then `+min`.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `p04-floats-compressed` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_p04-floats-compressed.go` — its `init()` calls
  `registerSlot("p04-floats-compressed", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `p04-floats-compressed` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_p04-floats-compressed.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_p04-floats-compressed.cs`, and only there.
- **Corpus vectors.** `testdata/wire/compressed_probe.bin`/`.bits`; `testdata/wire/bench_packet.bin`; §6.4 `float.txt`/`double.txt`/`compressed_float.txt`.
- **Positive round-trip.** round-trip finite floats bit-exactly (including `-0` and subnormals) and round-trip a compressed float through its two roundings; assert against the compressed probe fixture.
- **Refusals.** NaN bits, `+Inf` bits, a compressed integer `steps+1`, and an off-range finite write all refuse.
- **NegativeControl.** write integer `steps+1` into a compressed field copy; the read must refuse, exercised by
  `TestSlot_Csharp2_P04FloatsCompressedNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_p04-floats-compressed_test.go` defines
  `TestSlot_Csharp2_P04FloatsCompressed` and `TestSlot_Csharp2_P04FloatsCompressedNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `p04-floats-compressed` emits the packet wire
for finite float32/64, compressed float two-roundings, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_P04FloatsCompressed` and `TestSlot_Csharp2_P04FloatsCompressedNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
