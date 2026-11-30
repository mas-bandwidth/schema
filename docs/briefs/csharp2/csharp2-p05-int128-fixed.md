tier: pro
PATHS: internal/codegen/csharp2/slot_p05-int128-fixed.go, internal/codegen/csharp2/runtime/slot_p05-int128-fixed.cs, internal/codegen/csharp2/slot_p05-int128-fixed_test.go, compiler/carries_csharp2_p05-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=p05-int128-fixed surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_p05-int128-fixed.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_p05-int128-fixed.cs`, the slot's Go test
`internal/codegen/csharp2/slot_p05-int128-fixed_test.go`, and the compiler carry
registration `compiler/carries_csharp2_p05-int128-fixed.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC.md` §4.3; `docs/PACKET-WIRE-ALGORITHM.md` §2.4, §3.3). The normative sources are `docs/SPEC.md` §4.3 and `docs/PACKET-WIRE-ALGORITHM.md` §2.4 and §3.3 (int128/fixed); the oracle is §6 and the §6.4 fixed/int128/uint128 rows. A bare `uint128` is two 64-bit values low first; bare `int128`/ranged `uint128` do not compile. A ranged `int128` rides `PUT_RANGED` over 128 bits and its bytes equal `int64` where the range fits 64 bits. `fixed(I,F)`: `offset = raw-(min<<F)` in `bitlen(max-min)+F` bits, groups from the bottom, `min==max` costs ZERO bits; the reader refuses `offset` above the raw span and computes `raw=(min<<F)+offset` — exact round trip, never clamped.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `p05-int128-fixed` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_p05-int128-fixed.go` — its `init()` calls
  `registerSlot("p05-int128-fixed", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `p05-int128-fixed` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_p05-int128-fixed.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_p05-int128-fixed.cs`, and only there.
- **Corpus vectors.** `examples128/Ludicrous.schema`; `testdata/wire/ludicrous_state.bin`/`.bits`; §6.4 `fixed.txt`/`int128.txt`/`uint128.txt`.
- **Positive round-trip.** round-trip a bare `uint128` (low half first), a ranged `int128`, and a `fixed`/`ufixed` value byte-exact, asserting against the ludicrous fixture.
- **Refusals.** a fixed offset above the raw span refuses, and truncation mid 128-bit group refuses.
- **NegativeControl.** raise a fixed offset one above the span in a temp copy; the read must refuse, exercised by
  `TestSlot_Csharp2_P05Int128FixedNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_p05-int128-fixed_test.go` defines
  `TestSlot_Csharp2_P05Int128Fixed` and `TestSlot_Csharp2_P05Int128FixedNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `p05-int128-fixed` emits the packet wire
for `uint128` low-half-first, ranged `int128`, `fixed`/`ufixed` zero-bit degenerate, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_P05Int128Fixed` and `TestSlot_Csharp2_P05Int128FixedNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
