tier: pro
PATHS: internal/codegen/csharp2/slot_t22-table-json-write.go, internal/codegen/csharp2/runtime/slot_t22-table-json-write.cs, internal/codegen/csharp2/slot_t22-table-json-write_test.go, compiler/carries_csharp2_t22-table-json-write.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T22TableJsonWrite(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_T22TableJsonWrite(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=t22-table-json-write surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_t22-table-json-write.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_t22-table-json-write.cs`, the slot's Go test
`internal/codegen/csharp2/slot_t22-table-json-write_test.go`, and the compiler carry
registration `compiler/carries_csharp2_t22-table-json-write.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC-TABLES.md` §16). The normative source is `docs/SPEC-TABLES.md` §16 (JSON write). The canonical §16 text (member order, number spelling, escaping) is byte-exact against the pinned `json/` files; unrepresentable values refuse (`InvalidValue`), never approximate.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `t22-table-json-write` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_t22-table-json-write.go` — its `init()` calls
  `registerSlot("t22-table-json-write", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `t22-table-json-write` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_t22-table-json-write.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_t22-table-json-write.cs`, and only there.
- **Corpus vectors.** `testdata/conformance/tables` `json/<instance>.json` (write byte-compare).
- **Positive round-trip.** write a table to canonical §16 JSON and byte-compare it against the pinned `json/<instance>.json`.
- **Refusals.** a one-byte text difference and a non-finite float on write both refuse.
- **NegativeControl.** change one field and require the written text to differ (the writer is live), then byte-compare a clean write, exercised by
  `TestSlot_Csharp2_T22TableJsonWriteNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_t22-table-json-write_test.go` defines
  `TestSlot_Csharp2_T22TableJsonWrite` and `TestSlot_Csharp2_T22TableJsonWriteNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `t22-table-json-write` emits the table wire
for canonical §16 text, unrepresentable values refuse, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_T22TableJsonWrite` and `TestSlot_Csharp2_T22TableJsonWriteNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
