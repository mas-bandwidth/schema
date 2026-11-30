tier: pro
PATHS: internal/codegen/csharp2/slot_t19-table-retain-unknown.go, internal/codegen/csharp2/runtime/slot_t19-table-retain-unknown.cs, internal/codegen/csharp2/slot_t19-table-retain-unknown_test.go, compiler/carries_csharp2_t19-table-retain-unknown.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=t19-table-retain-unknown surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_t19-table-retain-unknown.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_t19-table-retain-unknown.cs`, the slot's Go test
`internal/codegen/csharp2/slot_t19-table-retain-unknown_test.go`, and the compiler carry
registration `compiler/carries_csharp2_t19-table-retain-unknown.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC-TABLES.md` retain-unknown). The normative source is `docs/SPEC-TABLES.md` retain-unknown. Unknown content is retained byte-exact for rewrite where the case says retain, and the LoadReport states retained/retain_lost honestly; a refused second read leaves the first value alone (before/after saves are the oracle).

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `t19-table-retain-unknown` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_t19-table-retain-unknown.go` — its `init()` calls
  `registerSlot("t19-table-retain-unknown", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `t19-table-retain-unknown` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_t19-table-retain-unknown.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_t19-table-retain-unknown.cs`, and only there.
- **Corpus vectors.** `testdata/conformance/tables` `retain/`, `retain-refusal/*.before.bin`/`.after.bin`, `retain-refusal-owed.txt`.
- **Positive round-trip.** round-trip a retain case byte-exact on rewrite, with retained unknown bytes preserved and the LoadReport honest.
- **Refusals.** a refused second read that moves retained bytes, and unknown bytes dropped on rewrite, both refuse.
- **NegativeControl.** apply retain-refusal and diff the save against `.after.bin`; the bytes must match, exercised by
  `TestSlot_Csharp2_T19TableRetainUnknownNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_t19-table-retain-unknown_test.go` defines
  `TestSlot_Csharp2_T19TableRetainUnknown` and `TestSlot_Csharp2_T19TableRetainUnknownNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `t19-table-retain-unknown` emits the table wire
for retained byte-exact, honest LoadReport, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_T19TableRetainUnknown` and `TestSlot_Csharp2_T19TableRetainUnknownNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
