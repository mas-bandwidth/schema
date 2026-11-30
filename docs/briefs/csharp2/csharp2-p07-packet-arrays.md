tier: pro
PATHS: internal/codegen/csharp2/slot_p07-packet-arrays.go, internal/codegen/csharp2/runtime/slot_p07-packet-arrays.cs, internal/codegen/csharp2/slot_p07-packet-arrays_test.go, compiler/carries_csharp2_p07-packet-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=p07-packet-arrays surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_p07-packet-arrays.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_p07-packet-arrays.cs`, the slot's Go test
`internal/codegen/csharp2/slot_p07-packet-arrays_test.go`, and the compiler carry
registration `compiler/carries_csharp2_p07-packet-arrays.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC.md` §4.6; `docs/PACKET-WIRE-ALGORITHM.md` §2.3, §3.3). The normative sources are `docs/SPEC.md` §4.6 and `docs/PACKET-WIRE-ALGORITHM.md` §2.3 (WRITE_FIELD) and §3.3 (READ_FIELD/READ_SCALAR); the oracle is §6. `[N]T` is `N` elements back to back with no count; `[Min..N]T`/`[..N]T` is a count as `PUT_RANGED` over `[Min,N]` then that many elements, the count bounded before iteration in every build; elements past the used count are not rewritten; bulk `[N]uint8` only at a proven byte boundary, else a per-byte loop.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `p07-packet-arrays` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_p07-packet-arrays.go` — its `init()` calls
  `registerSlot("p07-packet-arrays", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `p07-packet-arrays` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_p07-packet-arrays.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_p07-packet-arrays.cs`, and only there.
- **Corpus vectors.** `examples/Wire.schema` (counted `[1..8]`); `testdata/wire/probearray.bin`/`.bits`; `testdata/wire/bench_ints.bin`.
- **Positive round-trip.** write a fixed `[N]T` and a counted `[Min..N]T`, read them back and assert the element bytes and the count against the probearray fixture.
- **Refusals.** a count below `Min` and above `N`, and an array truncated mid-element, both refuse.
- **NegativeControl.** set a counted count to `N+1` in a temp copy; the read must refuse before iterating, exercised by
  `TestSlot_Csharp2_P07PacketArraysNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_p07-packet-arrays_test.go` defines
  `TestSlot_Csharp2_P07PacketArrays` and `TestSlot_Csharp2_P07PacketArraysNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `p07-packet-arrays` emits the packet wire
for `[N]T`, `[Min..N]T`, bounded count, bulk `[N]uint8` at a proven boundary, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_P07PacketArrays` and `TestSlot_Csharp2_P07PacketArraysNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
