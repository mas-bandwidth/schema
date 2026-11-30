tier: pro
PATHS: internal/codegen/csharp2/slot_f03-block-form.go, internal/codegen/csharp2/runtime/slot_f03-block-form.cs, internal/codegen/csharp2/slot_f03-block-form_test.go, compiler/carries_csharp2_f03-block-form.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_F03BlockForm(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_F03BlockForm(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=f03-block-form surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_f03-block-form.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_f03-block-form.cs`, the slot's Go test
`internal/codegen/csharp2/slot_f03-block-form_test.go`, and the compiler carry
registration `compiler/carries_csharp2_f03-block-form.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC-TABLES.md` §19; `docs/FIXED-FORM-ALGORITHM.md` §2). The normative sources are `docs/SPEC-TABLES.md` §19 (the block form) and `docs/FIXED-FORM-ALGORITHM.md` §2 (the framings); `block/<name>.dump` is the canonical row-dump oracle.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `f03-block-form` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_f03-block-form.go` — its `init()` calls
  `registerSlot("f03-block-form", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `f03-block-form` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_f03-block-form.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_f03-block-form.cs`, and only there.
- **Corpus vectors.** `tables/block` and `testdata/conformance/tables` block `*.dump` files.
- **Positive round-trip.** read a block of rows and reproduce the canonical `block/<name>.dump` byte-exact; row pitch and count are checked before any row read.
- **Refusals.** a row count above capacity refuses, and one byte changed inside a row refuses.
- **NegativeControl.** change one byte inside a block row in a temp copy; the dump comparison goes red, exercised by
  `TestSlot_Csharp2_F03BlockFormNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_f03-block-form_test.go` defines
  `TestSlot_Csharp2_F03BlockForm` and `TestSlot_Csharp2_F03BlockFormNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `f03-block-form` emits the fixed wire
for block rows, row pitch/count checks, `block/<name>.dump`, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_F03BlockForm` and `TestSlot_Csharp2_F03BlockFormNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
