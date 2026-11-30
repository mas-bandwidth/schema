tier: pro
PATHS: internal/codegen/csharp2/slot_p01-const-enum-flags.go, internal/codegen/csharp2/runtime/slot_p01-const-enum-flags.cs, internal/codegen/csharp2/slot_p01-const-enum-flags_test.go, compiler/carries_csharp2_p01-const-enum-flags.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=p01-const-enum-flags surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_p01-const-enum-flags.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_p01-const-enum-flags.cs`, the slot's Go test
`internal/codegen/csharp2/slot_p01-const-enum-flags_test.go`, and the compiler carry
registration `compiler/carries_csharp2_p01-const-enum-flags.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC.md` §4.8, §4.10; `docs/PACKET-WIRE-ALGORITHM.md` §2.2, §2.4). The normative sources are `docs/SPEC.md` §4.8 and §4.10, and `docs/PACKET-WIRE-ALGORITHM.md` §2.2 (WRITE_ITEM) and §2.4 (WRITE_SCALAR); the oracle is `docs/PACKET-WIRE-ALGORITHM.md` §6. `const(V,N)` emits `V` in exactly `N` bits and the reader refuses any value `!= V`; `reserved(N)` emits 0 and the reader refuses any nonzero reserved bit; an enum rides `PUT_RANGED(ordinal,0,Max)` with `Max = variant count` (`None=0`, dense from 1); a `flags` mask rides `W` raw bits and every pattern is legal on read, with the writer asserting `value < 2^W` when `W<64`. Field-order items in the bit stream: no ids, no padding unless schema writes align.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `p01-const-enum-flags` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_p01-const-enum-flags.go` — its `init()` calls
  `registerSlot("p01-const-enum-flags", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `p01-const-enum-flags` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_p01-const-enum-flags.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_p01-const-enum-flags.cs`, and only there.
- **Corpus vectors.** `examples/Wire.schema`; `testdata/wire/probe_header.bin`/`.bits`; `testdata/wire/probearray.bin` (the `Weapon` enum); `testdata/wire/shipcreate_flags.bin`.
- **Positive round-trip.** write a `probe_header` with the const value, zero reserved bits, an in-range enum ordinal and a flags mask, then read it back and assert the bytes, the logical bit count and the read verdict against the fixture.
- **Refusals.** a const mismatch in `probe_header`, any nonzero reserved bit, and an enum ordinal above the variant count in headroom all refuse.
- **NegativeControl.** flip one const bit in a `probe_header` temp copy; the read must refuse, exercised by
  `TestSlot_Csharp2_P01ConstEnumFlagsNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_p01-const-enum-flags_test.go` defines
  `TestSlot_Csharp2_P01ConstEnumFlags` and `TestSlot_Csharp2_P01ConstEnumFlagsNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `p01-const-enum-flags` emits the packet wire
for `const(V,N)`, `reserved(N)`, enum `[0, Max]`, `flags` `W` raw bits, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_P01ConstEnumFlags` and `TestSlot_Csharp2_P01ConstEnumFlagsNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
