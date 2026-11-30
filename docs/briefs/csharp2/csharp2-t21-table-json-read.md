tier: pro
PATHS: internal/codegen/csharp2/slot_t21-table-json-read.go, internal/codegen/csharp2/runtime/slot_t21-table-json-read.cs, internal/codegen/csharp2/slot_t21-table-json-read_test.go, compiler/carries_csharp2_t21-table-json-read.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T21TableJsonRead(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T21TableJsonRead(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=t21-table-json-read surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_t21-table-json-read.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_t21-table-json-read.cs`, the slot's Go test
`internal/codegen/csharp2/slot_t21-table-json-read_test.go`, and the compiler carry
registration `compiler/carries_csharp2_t21-table-json-read.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC-TABLES.md` §16). The normative source is `docs/SPEC-TABLES.md` §16 (JSON read). Member names match fields; number/text rules follow §16; json-hostile verdicts are law; repeated members are damage where stated; unknown members follow the spec, never guessed.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `t21-table-json-read` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_t21-table-json-read.go` — its `init()` calls
  `registerSlot("t21-table-json-read", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `t21-table-json-read` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_t21-table-json-read.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_t21-table-json-read.cs`, and only there.
- **Corpus vectors.** `testdata/conformance/tables` `json/<instance>.json`, `json-hostile/<case>/` and their verdicts.
- **Positive round-trip.** read a `json/<instance>.json` and land the field values, asserting against the pinned verdict.
- **Refusals.** a hostile case with a refused verdict and a repeated member where refused both refuse.
- **NegativeControl.** duplicate a member in a temp JSON where refused; the read must refuse, exercised by
  `TestSlot_Csharp2_T21TableJsonReadNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_t21-table-json-read_test.go` defines
  `TestSlot_Csharp2_T21TableJsonRead` and `TestSlot_Csharp2_T21TableJsonReadNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `t21-table-json-read` emits the table wire
for member names, number/text rules, json-hostile verdicts, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_T21TableJsonRead` and `TestSlot_Csharp2_T21TableJsonReadNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
