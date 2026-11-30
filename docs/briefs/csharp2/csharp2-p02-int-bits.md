tier: pro
PATHS: internal/codegen/csharp2/slot_p02-int-bits.go, internal/codegen/csharp2/runtime/slot_p02-int-bits.cs, internal/codegen/csharp2/slot_p02-int-bits_test.go, compiler/carries_csharp2_p02-int-bits.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P02IntBits(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P02IntBits(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=p02-int-bits surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_p02-int-bits.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_p02-int-bits.cs`, the slot's Go test
`internal/codegen/csharp2/slot_p02-int-bits_test.go`, and the compiler carry
registration `compiler/carries_csharp2_p02-int-bits.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC.md` §4.3, §4.6; `docs/PACKET-WIRE-ALGORITHM.md` §1.1, §1.4, §2.4). The normative sources are `docs/SPEC.md` §4.3 and §4.6, and `docs/PACKET-WIRE-ALGORITHM.md` §1.1 (PUT_BITS/GET_BITS), §1.4 (groups wider than 32) and §2.4 (WRITE_SCALAR); the oracle is §6. `bits(N)` is `PUT_VALUE(value,N)` with `N` in `[1,64]`, wider than 32 splits low-32 first; a bare `intN`/`uintN` is exactly `N` raw bits with signed casts to the same-width unsigned first (so sign-extension cannot corrupt); `bool` is one bit; exhaustion mid-field refuses (`bits_read+n <= 8*num_bytes` checked first); degenerate widths emit no call.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `p02-int-bits` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_p02-int-bits.go` — its `init()` calls
  `registerSlot("p02-int-bits", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `p02-int-bits` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_p02-int-bits.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_p02-int-bits.cs`, and only there.
- **Corpus vectors.** `examples/Wire.schema` (bits 9/33/64); `testdata/wire/probebits.bin`/`.bits`; `testdata/wire/bench_bits.bin`/`.bits`.
- **Positive round-trip.** write `probebits` (the 9/33/64-bit and following fields) and read it back, asserting the byte stream and the logical bit count match the fixture.
- **Refusals.** a truncated final byte refuses, and a write value that does not fit the declared width refuses.
- **NegativeControl.** truncate `probebits` by one byte in a temp copy; reads past the end must refuse, exercised by
  `TestSlot_Csharp2_P02IntBitsNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_p02-int-bits_test.go` defines
  `TestSlot_Csharp2_P02IntBits` and `TestSlot_Csharp2_P02IntBitsNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `p02-int-bits` emits the packet wire
for `bits(N)`, bare `intN`/`uintN`, `bool`, width `[1,32]`, low-32-first, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_P02IntBits` and `TestSlot_Csharp2_P02IntBitsNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
