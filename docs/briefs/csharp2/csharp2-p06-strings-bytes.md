tier: pro
PATHS: internal/codegen/csharp2/slot_p06-strings-bytes.go, internal/codegen/csharp2/runtime/slot_p06-strings-bytes.cs, internal/codegen/csharp2/slot_p06-strings-bytes_test.go, compiler/carries_csharp2_p06-strings-bytes.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/csharp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_csharp2 -v -count=1 -run "^TestSlot_Csharp2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/csharp2/'

TAGS: lang=csharp2 slot=p06-strings-bytes surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace. The `csharp2` target is a Go
generator (`internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`) plus a sealed, self-contained C# runtime that
targets .NET 10. This card owns exactly the four files named in PATHS: the slot
emitter `internal/codegen/csharp2/slot_p06-strings-bytes.go`, the C# runtime helper
`internal/codegen/csharp2/runtime/slot_p06-strings-bytes.cs`, the slot's Go test
`internal/codegen/csharp2/slot_p06-strings-bytes_test.go`, and the compiler carry
registration `compiler/carries_csharp2_p06-strings-bytes.go`. The foundation emitter
already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing,
plus the shared `WriteStream`/`ReadStream` and the LEB128, UTF-8 and finite-float
primitives; this slot adds one construct family on top of that foundation.

## THE STANDARD

`docs/PORT-CSHARP2.md` names this slot in "THE SLOTS" (`docs/SPEC.md` §4.3, §5; `docs/PACKET-WIRE-ALGORITHM.md` §1.3, §2.4, §3.3, §3.6). The normative sources are `docs/SPEC.md` §4.3 and §5, and `docs/PACKET-WIRE-ALGORITHM.md` §1.3 (BYTES), §2.4, §3.3 and §3.6 (`string(N)` content); the oracle is §6 and the §6.4 string.txt (thirteen refusals) and bytes.txt rows. `string(N)`/`bytes(N)` ride `PUT_RANGED(length,0,N)` then `PUT_BYTES` with ALIGN inside the primitive; length 0 still aligns. Read: length outside `[0,N]` refuses; `string` then checks interior `0x00`, then UTF-8 Table 3-7 (overlongs, surrogates, `>10FFFF`, `0xFE/0xFF` refuse); `bytes` applies neither check. Bulk `[N]uint8` only at a proven byte boundary; the tail past the used length is never rewritten.

The emitted code must satisfy the oracle named by the fixtures above in order,
and a byte that does not come back, a bit count that differs, or a verdict that
disagrees is red. Do not hardcode the fixture bytes into the emitted code or the
runtime: the generator emits the codec from the schema unit and the standard
alone, and the test reads the fixture from `testdata/` at test time and compares.

## THE TASK

Implement the `p06-strings-bytes` construct family for the `csharp2` target.

- **Go hook.** Replace the `unimplemented` body of the hook registered in
  `internal/codegen/csharp2/slot_p06-strings-bytes.go` — its `init()` calls
  `registerSlot("p06-strings-bytes", func(u *ir.Unit) error { ... })` — with an emitter
  that walks `ir.Unit` and lays the `p06-strings-bytes` codec into the emitted `<Base>.cs`.
- **Carry registration.** Record which construct rules this slot carries for the
  `csharp2` target in `compiler/carries_csharp2_p06-strings-bytes.go`, using the
  `registerCarries` / `registerCarried` idiom.
- **Runtime file.** Put the C# helpers the emitted code calls into
  `internal/codegen/csharp2/runtime/slot_p06-strings-bytes.cs`, and only there.
- **Corpus vectors.** `examples/Wire.schema`; `testdata/wire/chat.bin`/`.bits`; §6.4 `string.txt` (thirteen refusals) and `bytes.txt`.
- **Positive round-trip.** write and read a `string(N)` and a `bytes(N)` with the length, align and used bytes; assert against `chat.bin` and the §6.4 accepted rows.
- **Refusals.** an interior `0x00` in the used bytes, the overlong UTF-8 `0xC0 0xAF`, and a length one above `N` all refuse.
- **NegativeControl.** insert `0x00` into the used string bytes in a temp copy; the read must refuse as interior null, exercised by
  `TestSlot_Csharp2_P06StringsBytesNegativeControl`.
- **Test.** `internal/codegen/csharp2/slot_p06-strings-bytes_test.go` defines
  `TestSlot_Csharp2_P06StringsBytes` and `TestSlot_Csharp2_P06StringsBytesNegativeControl`,
  both red at the base and green only when the slot emits and its emitted code is
  proved against the slot's fixture through the `csharp2run` harness.

## PUBLIC TEXT

Technical description only. The `csharp2` slot `p06-strings-bytes` emits the packet wire
for `string(N)`/`bytes(N)`, align-inside, interior null, UTF-8 Table 3-7, proved against its fixture round-trip, its named refusals
and its negative control, without hardcoding any fixture bytes.

## REPORT

List the edited files in PATHS — the Go emitter hook, the C# runtime helper, the
Go test, and the compiler carry registration — and report the green
`TestSlot_Csharp2_P06StringsBytes` and `TestSlot_Csharp2_P06StringsBytesNegativeControl` runs
under `-tags schema_leg_csharp2`, the positive round-trip against the corpus
fixture, and each named refusal returning a refusal instead of a clamped or
accepted value.
