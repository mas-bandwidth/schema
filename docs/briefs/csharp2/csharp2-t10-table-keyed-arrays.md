tier: pro
PATHS: internal/codegen/csharp2/slot_t10-table-keyed-arrays.go, internal/codegen/csharp2/runtime/slot_t10-table-keyed-arrays.cs, internal/codegen/csharp2/slot_t10-table-keyed-arrays_test.go, compiler/carries_csharp2_t10-table-keyed-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=t10-table-keyed-arrays surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_t10-table-keyed-arrays.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_t10-table-keyed-arrays.cs`, the slot's Go test
`internal/codegen/csharp2/slot_t10-table-keyed-arrays_test.go`, and the compiler carry
registration `compiler/carries_csharp2_t10-table-keyed-arrays.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC-TABLES.md` §3). The normative source is `docs/SPEC-TABLES.md` §3.2 (enum-keyed arrays on the wire: slots by name). Kind 16; `N` is the number of slots present; each present slot is a triple — key reference (the variant's fnv1a64 name hash), `L`, then `L` bytes of element — placed by that key; wire order is not compared to the reader's enum ordinal; an unknown key is skipped by its `L`; a slot the writer did not send keeps its default. A repeated key or a key reference of 0 refuses the load (`wire_damaged`); kind 14 read as kind 16, or the reverse, is `kind_mismatch`.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `t10-table-keyed-arrays` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_t10-table-keyed-arrays.go` — its `init()` calls
  `registerSlot("t10-table-keyed-arrays", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `t10-table-keyed-arrays` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_t10-table-keyed-arrays.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_t10-table-keyed-arrays.cs`, and only there.
- **Corpus vectors.** `tables/maps` and `tables/stream`.
- **Positive round-trip.** round-trip a keyed array byte-exact, placing each present slot by its fnv1a64 key and leaving absent slots at their defaults.
- **Refusals.** a key reference of 0, a repeated key, and kind 14 where kind 16 is declared all refuse.
- **NegativeControl.** duplicate a key in a temp copy; the read must refuse, exercised by
  `TestSlot_Csharp2_T10TableKeyedArraysNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_t10-table-keyed-arrays_test.go` defines
  `TestSlot_Csharp2_T10TableKeyedArrays` and `TestSlot_Csharp2_T10TableKeyedArraysNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `t10-table-keyed-arrays` emits the table wire
for key + element pairs, kind 16 slots keyed by the fnv1a64 name hash, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_T10TableKeyedArrays` and `TestSlot_Csharp2_T10TableKeyedArraysNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
