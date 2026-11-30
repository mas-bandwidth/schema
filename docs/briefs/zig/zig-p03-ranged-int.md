tier: pro
PATHS: internal/codegen/zig/slot_p03-ranged-int.go, internal/codegen/zig/runtime/slot_p03-ranged-int.zig, internal/codegen/zig/slot_p03-ranged-int_test.go
NEEDS: none
TEST: internal/codegen/zig/slot_p03-ranged-int_test.go: TestSlot_Zig_P03RangedInt and TestSlot_Zig_P03RangedIntNegativeControl fail at base and pass at head under zig's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_zig -v -count=1 -run "^TestSlot_Zig_P03RangedInt(|NegativeControl)$" ./internal/codegen/zig/'

TAGS: lang=zig slot=p03-ranged-int surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (p03-ranged-int: ranged int).
- Spec: docs/SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.1, §2.4 PUT_RANGED, §3.2 GET_RANGED.
- bits_required = 0 iff min==max else bitlen(max-min), in the range's own width.
- Write offset = unsigned(value)-unsigned(min) via PUT_GROUPS32, low group first.
- Read refuses iff offset > unsigned(max)-unsigned(min); reject, never clamp.
- Unsigned domain end to end (ranges crossing zero, spans > 2^31). Degenerate range: zero bits, failed stream still refuses.
- Hooks to fill in:
  1. `internal/codegen/zig/slot_p03-ranged-int.go`: `emitRangedInt(u *ir.Unit) error` — emit this construct for the generated Zig surface.
  2. `internal/codegen/zig/runtime/slot_p03-ranged-int.zig`: the pre-wired entry point (`pub fn run`, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/zig/runtime. The trusted referee driver calls the typed entrypoints the stub declares — `decode(min, max, bytes)` and `encode(min, max, value)` — with parameters from its private cases; keep those signatures.
- Shared corpus vectors to execute via `Run` (zig test) in `slot_p03-ranged-int_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): testdata/wire/bench_ints.bin/.bits; examples/Types.schema; examples/Degenerate.schema.
  - Refusal cases:
  - all-ones offset above the span
  - ranged count outside [Min,N]
  - NegativeControl (`TestSlot_Zig_P03RangedIntNegativeControl`): Set every bit of a small ranged field (offset above span) in temp copy; read must refuse. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.

TRUSTED-DRIVER ABI (p03). The referee-owned driver starts a fresh candidate process per observation: stdin is one UTF-8 JSON object + LF, stdout must be exactly one JSON object + LF, exit zero for both success and refusal. Decode: `{"v":1,"slot":"p03-ranged-int","op":"decode","params":{"min":"0","max":"5"},"input":{"bytes":"03"}}` -> `{"ok":true,"value":{"integer":"3","bits":3}}` via `decode(min, max, bytes)`. Encode: `"op":"encode","input":{"integer":"3"}` -> `{"ok":true,"value":{"bytes":"03","bits":3}}` via `encode(min, max, value)`. Decimal strings for values/bounds, lowercase hex bytes, bits are the logical bit count before final padding. Refusals: `{"ok":false,"reason":"wire"}` (decode) and `{"ok":false,"reason":"range"}` (encode). A singleton range consumes zero bits.
