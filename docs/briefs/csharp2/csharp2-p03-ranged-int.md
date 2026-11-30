tier: pro
PATHS: internal/codegen/csharp2/slot_p03-ranged-int.go, internal/codegen/csharp2/runtime/slot_p03-ranged-int.cs, internal/codegen/csharp2/slot_p03-ranged-int_test.go, compiler/carries_csharp2_p03-ranged-int.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P03RangedInt(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P03RangedInt(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=p03-ranged-int surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_p03-ranged-int.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_p03-ranged-int.cs`, the slot's Go test
`internal/codegen/csharp2/slot_p03-ranged-int_test.go`, and the compiler carry
registration `compiler/carries_csharp2_p03-ranged-int.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC.md` §4.3; `docs/PACKET-WIRE-ALGORITHM.md` §2.1, §2.4, §3.2). The normative sources are `docs/SPEC.md` §4.3 and `docs/PACKET-WIRE-ALGORITHM.md` §2.1 (`bits_required`), §2.4 (`PUT_RANGED`), §3.2 (`GET_RANGED`); the oracle is §6. `bits_required = 0` iff `min==max` else `bitlen(max-min)` in the range's own width; write offset is `unsigned(value)-unsigned(min)` via `PUT_GROUPS32` low group first; read refuses iff `offset > unsigned(max)-unsigned(min)` (reject, never clamp); the domain is unsigned end to end, covering ranges crossing zero and spans `> 2^31`; a degenerate range is zero bits and a failed stream still refuses.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `p03-ranged-int` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_p03-ranged-int.go` — its `init()` calls
  `registerSlot("p03-ranged-int", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `p03-ranged-int` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_p03-ranged-int.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_p03-ranged-int.cs`, and only there.
- **Corpus vectors.** `testdata/wire/bench_ints.bin`/`.bits`; `examples/Types.schema`; `examples/Degenerate.schema`.
- **Positive round-trip.** write each ranged value (including ranges crossing zero and spans above `2^31`) and read it back exactly; assert the bytes and the bit count against `bench_ints`.
- **Refusals.** an all-ones offset above the span refuses, and a ranged count outside `[Min,N]` refuses.
- **NegativeControl.** set every bit of a small ranged field (offset above the span) in a temp copy; the read must refuse, exercised by
  `TestSlot_Csharp2_P03RangedIntNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_p03-ranged-int_test.go` defines
  `TestSlot_Csharp2_P03RangedInt` and `TestSlot_Csharp2_P03RangedIntNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `p03-ranged-int` emits the packet wire
for `bits_required`, `PUT_RANGED`/`GET_RANGED`, unsigned domain, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_P03RangedInt` and `TestSlot_Csharp2_P03RangedIntNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
