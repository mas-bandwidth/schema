tier: pro
PATHS: internal/codegen/csharp2/slot_t11-table-maps.go, internal/codegen/csharp2/runtime/slot_t11-table-maps.cs, internal/codegen/csharp2/slot_t11-table-maps_test.go, compiler/carries_csharp2_t11-table-maps.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T11TableMaps(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T11TableMaps(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=t11-table-maps surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_t11-table-maps.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_t11-table-maps.cs`, the slot's Go test
`internal/codegen/csharp2/slot_t11-table-maps_test.go`, and the compiler carry
registration `compiler/carries_csharp2_t11-table-maps.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC-TABLES.md` §2.8, §3). The normative sources are `docs/SPEC-TABLES.md` §2.8 (maps) and §3 (the wire). A map is count then key/value pairs, the count bounded before iteration; repeated keys are damage (duplicate retired): refuse, never last-wins; success fully initializes the map, refusal leaves the output unspecified.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `t11-table-maps` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_t11-table-maps.go` — its `init()` calls
  `registerSlot("t11-table-maps", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `t11-table-maps` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_t11-table-maps.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_t11-table-maps.cs`, and only there.
- **Corpus vectors.** `tables/maps`; MANIFEST map instances and report rows.
- **Positive round-trip.** round-trip a map byte-exact and read a MANIFEST map instance, asserting the verdict and report row.
- **Refusals.** a repeated map key and a count above the bound both refuse.
- **NegativeControl.** duplicate a map key in a temp copy; the read must refuse, exercised by
  `TestSlot_Csharp2_T11TableMapsNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_t11-table-maps_test.go` defines
  `TestSlot_Csharp2_T11TableMaps` and `TestSlot_Csharp2_T11TableMapsNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `t11-table-maps` emits the table wire
for count then key/value pairs, repeated keys are damage, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_T11TableMaps` and `TestSlot_Csharp2_T11TableMapsNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
