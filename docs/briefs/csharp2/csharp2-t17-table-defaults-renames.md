tier: pro
PATHS: internal/codegen/csharp2/slot_t17-table-defaults-renames.go, internal/codegen/csharp2/runtime/slot_t17-table-defaults-renames.cs, internal/codegen/csharp2/slot_t17-table-defaults-renames_test.go, compiler/carries_csharp2_t17-table-defaults-renames.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=t17-table-defaults-renames surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_t17-table-defaults-renames.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_t17-table-defaults-renames.cs`, the slot's Go test
`internal/codegen/csharp2/slot_t17-table-defaults-renames_test.go`, and the compiler carry
registration `compiler/carries_csharp2_t17-table-defaults-renames.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC-TABLES.md` defaults/renames). The normative source is `docs/SPEC-TABLES.md` defaults/renames and the §22.2 elision table. Defaults initialize storage; a field is elided exactly per the §22.2 elision table (equal to its default, empty body, absent optional, null pointer, zero count, `None` union — as the row for its kind states); anything written rides in full, and present values win over defaults. Renames read under the current name with the spec's lineage.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `t17-table-defaults-renames` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_t17-table-defaults-renames.go` — its `init()` calls
  `registerSlot("t17-table-defaults-renames", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `t17-table-defaults-renames` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_t17-table-defaults-renames.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_t17-table-defaults-renames.cs`, and only there.
- **Corpus vectors.** `testdata/conformance/tables` packet-defaults (`sample-defaults`, `sample-empty`, `sample-short`, `zero-count`, `batch-defaults`).
- **Positive round-trip.** round-trip a defaults corpus case byte-exact, with a default-valued non-optional field elided per §22.2 and a present value winning over the default.
- **Refusals.** a present field zeroed must shift later decodes (no elision), and a renamed field read at its old position refuses.
- **NegativeControl.** corrupt one present field's kind byte in a temp copy; the verdict becomes a refusal and no later field decodes at a shifted offset, exercised by
  `TestSlot_Csharp2_T17TableDefaultsRenamesNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_t17-table-defaults-renames_test.go` defines
  `TestSlot_Csharp2_T17TableDefaultsRenames` and `TestSlot_Csharp2_T17TableDefaultsRenamesNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `t17-table-defaults-renames` emits the table wire
for defaults initialize storage, elision per the §22.2 table; renames, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_T17TableDefaultsRenames` and `TestSlot_Csharp2_T17TableDefaultsRenamesNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
