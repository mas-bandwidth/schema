tier: pro
PATHS: internal/codegen/csharp2/slot_t02-table-floats.go, internal/codegen/csharp2/runtime/slot_t02-table-floats.cs, internal/codegen/csharp2/slot_t02-table-floats_test.go, compiler/carries_csharp2_t02-table-floats.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T02TableFloats(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T02TableFloats(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=t02-table-floats surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_t02-table-floats.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_t02-table-floats.cs`, the slot's Go test
`internal/codegen/csharp2/slot_t02-table-floats_test.go`, and the compiler carry
registration `compiler/carries_csharp2_t02-table-floats.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC-TABLES.md` §3; `docs/PORTING.md` float row). The normative sources are `docs/SPEC-TABLES.md` §3 (floats) and §4, and the `docs/PORTING.md` float row. The non-finite rule holds: NaN, signalling NaN and each infinity are refused, `-0` and subnormals are bit-exact. Defaults initialize storage. Elision follows the `docs/SPEC-TABLES.md` §22.2 table: a plain float whose bit pattern equals its default is elided (`-0` against a `+0` default rides, bit pattern as held); a compressed float elides when its value equals the default (`-0` counts as `+0` there).

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `t02-table-floats` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_t02-table-floats.go` — its `init()` calls
  `registerSlot("t02-table-floats", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `t02-table-floats` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_t02-table-floats.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_t02-table-floats.cs`, and only there.
- **Corpus vectors.** `tables/scalars` float instances; conformance float report rows.
- **Positive round-trip.** round-trip a plain and a compressed table float, and read a conformance float instance, asserting the verdict and the §22.2 elision of a default-valued non-optional field.
- **Refusals.** NaN payload bits and infinity bits refuse.
- **NegativeControl.** write NaN bits into a float field copy; the read must refuse as non-finite, exercised by
  `TestSlot_Csharp2_T02TableFloatsNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_t02-table-floats_test.go` defines
  `TestSlot_Csharp2_T02TableFloats` and `TestSlot_Csharp2_T02TableFloatsNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `t02-table-floats` emits the table wire
for table float encoding, the non-finite rule, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_T02TableFloats` and `TestSlot_Csharp2_T02TableFloatsNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
