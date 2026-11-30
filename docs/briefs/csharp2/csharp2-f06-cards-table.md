tier: pro
PATHS: internal/codegen/csharp2/slot_f06-cards-table.go, internal/codegen/csharp2/runtime/slot_f06-cards-table.cs, internal/codegen/csharp2/slot_f06-cards-table_test.go, compiler/carries_csharp2_f06-cards-table.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_F06CardsTable(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_F06CardsTable(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=f06-cards-table surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_f06-cards-table.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_f06-cards-table.cs`, the slot's Go test
`internal/codegen/csharp2/slot_f06-cards-table_test.go`, and the compiler carry
registration `compiler/carries_csharp2_f06-cards-table.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/FIXED-FORM-ALGORITHM.md` §1–§4; `tables/cards`). The normative sources are `docs/FIXED-FORM-ALGORITHM.md` §1–§4 (the fixed-form core) composed with the table constructs `Card.schema` uses; `tables/cards` testdata is the oracle.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `f06-cards-table` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_f06-cards-table.go` — its `init()` calls
  `registerSlot("f06-cards-table", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `f06-cards-table` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_f06-cards-table.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_f06-cards-table.cs`, and only there.
- **Corpus vectors.** `tables/cards` and `tables/cards/testdata`.
- **Positive round-trip.** compose the table form for `Card.schema` in order (fixed identity first, then the table constructs), and read/write a cards fixture byte-exact.
- **Refusals.** a composition order that differs (bytes differ) refuses, and a packet-typed field violating packet refusals refuses.
- **NegativeControl.** flip a byte in a cards wire copy; the read must refuse or rewrite differently, never silently accept, exercised by
  `TestSlot_Csharp2_F06CardsTableNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_f06-cards-table_test.go` defines
  `TestSlot_Csharp2_F06CardsTable` and `TestSlot_Csharp2_F06CardsTableNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `f06-cards-table` emits the fixed wire
for cards composition, packet-typed fields, `Card.schema`, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_F06CardsTable` and `TestSlot_Csharp2_F06CardsTableNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
