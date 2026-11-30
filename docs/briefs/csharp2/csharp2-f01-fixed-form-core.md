tier: pro
PATHS: internal/codegen/csharp2/slot_f01-fixed-form-core.go, internal/codegen/csharp2/runtime/slot_f01-fixed-form-core.cs, internal/codegen/csharp2/slot_f01-fixed-form-core_test.go, compiler/carries_csharp2_f01-fixed-form-core.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=f01-fixed-form-core surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_f01-fixed-form-core.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_f01-fixed-form-core.cs`, the slot's Go test
`internal/codegen/csharp2/slot_f01-fixed-form-core_test.go`, and the compiler carry
registration `compiler/carries_csharp2_f01-fixed-form-core.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (form-3 core; `internal/fixedvector`). The normative source is `docs/FIXED-FORM-ALGORITHM.md` §1 (the layout: `u32 count, count * Entry` in pre-order, the closed kind set, the seven layout rules before a single record byte), §2 (the file and the framings: the form byte and the layout once per carrier, a record carrying only its hash), §3 (the record and the writer: fields at constant offsets in declared order, the zeroed template, the live-extent stores) and §4 (the reader: one loop over one plan — prefill, run, scatter, bounds pass — every refusal by name, nothing clamped). Layout identity comes from the unit's lock/lineage, never from wire bytes.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `f01-fixed-form-core` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_f01-fixed-form-core.go` — its `init()` calls
  `registerSlot("f01-fixed-form-core", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `f01-fixed-form-core` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_f01-fixed-form-core.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_f01-fixed-form-core.cs`, and only there.
- **Corpus vectors.** `internal/fixedvector` vectors and the `tables/block` fixed instances.
- **Positive round-trip.** read a fixed frame whose layout is held in the lock, and write it back byte-exact: fields land at their settled offsets in layout order through the fixed frame skeleton, and the record's hash matches.
- **Refusals.** a layout identity not present in the lock refuses, and a frame truncated by one byte refuses (never zero-filled).
- **NegativeControl.** truncate a fixed frame in a temp copy; the read must refuse, never zero-fill the missing byte, exercised by
  `TestSlot_Csharp2_F01FixedFormCoreNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_f01-fixed-form-core_test.go` defines
  `TestSlot_Csharp2_F01FixedFormCore` and `TestSlot_Csharp2_F01FixedFormCoreNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `f01-fixed-form-core` emits the fixed wire
for fixed layout, layout identity from the lock/lineage, unheld layouts refuse, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_F01FixedFormCore` and `TestSlot_Csharp2_F01FixedFormCoreNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
