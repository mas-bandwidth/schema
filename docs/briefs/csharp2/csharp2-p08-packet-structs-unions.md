tier: pro
PATHS: internal/codegen/csharp2/slot_p08-packet-structs-unions.go, internal/codegen/csharp2/runtime/slot_p08-packet-structs-unions.cs, internal/codegen/csharp2/slot_p08-packet-structs-unions_test.go, compiler/carries_csharp2_p08-packet-structs-unions.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=p08-packet-structs-unions surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_p08-packet-structs-unions.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_p08-packet-structs-unions.cs`, the slot's Go test
`internal/codegen/csharp2/slot_p08-packet-structs-unions_test.go`, and the compiler carry
registration `compiler/carries_csharp2_p08-packet-structs-unions.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC.md` §4.8; `docs/PACKET-WIRE-ALGORITHM.md` §2.2, §2.6, §3.1, §3.5). The normative sources are `docs/SPEC.md` §4.8 and `docs/PACKET-WIRE-ALGORITHM.md` §2.2 (WRITE_ITEM), §2.6 (union write), §3.1 (READ_ITEM) and §3.5 (union read); the oracle is §6. Nested types read/write in place at the current bit offset; `if`/`else` costs no bits and the reader reads the taken side and ZEROES the other recursively; a union rides its tag via `PUT_RANGED` in `bits_required(0,variant_count)` (`None=0`) then only the selected arm (void arm = tag alone, empty union = zero bits); read refuses a tag above the count and constructs the selected arm with declared defaults on every selection, unselected arms not rewritten.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `p08-packet-structs-unions` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_p08-packet-structs-unions.go` — its `init()` calls
  `registerSlot("p08-packet-structs-unions", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `p08-packet-structs-unions` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_p08-packet-structs-unions.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_p08-packet-structs-unions.cs`, and only there.
- **Corpus vectors.** `examples/Wire.schema`; `testdata/wire/probecollider.bin`; `examples/ArmDefaults.schema` (byte `0x51`); `rigidbody_at_rest`/`moving` if present.
- **Positive round-trip.** round-trip a nested struct, an `if`/`else` (untaken side reads zeroes) and a union, asserting against the probecollider and ArmDefaults fixtures.
- **Refusals.** a union tag `variant_count+1`, and an untaken `if`-side that does not read zeroes, both refuse.
- **NegativeControl.** set a union tag one above the count in a temp copy; the read must refuse, exercised by
  `TestSlot_Csharp2_P08PacketStructsUnionsNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_p08-packet-structs-unions_test.go` defines
  `TestSlot_Csharp2_P08PacketStructsUnions` and `TestSlot_Csharp2_P08PacketStructsUnionsNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `p08-packet-structs-unions` emits the packet wire
for nested types, `if`/`else` (zero the untaken side), unions, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_P08PacketStructsUnions` and `TestSlot_Csharp2_P08PacketStructsUnionsNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
