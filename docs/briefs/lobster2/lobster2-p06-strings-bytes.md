tier: pro
PATHS: internal/codegen/lobster2/slot_p06-strings-bytes.go, internal/codegen/lobster2/runtime/slot_p06-strings-bytes.lobster, internal/codegen/lobster2/slot_p06-strings-bytes_test.go, compiler/carries_lobster2_p06-strings-bytes.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/lobster2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/lobster2/'
TAGS: lang=lobster2 slot=p06-strings-bytes surface=packet wave=secondary

THE REPOSITORY. In the clean-room schema workspace, the `lobster2` backend of the schema compiler emits Lobster source for the v2026.8 toolchain and runs it under the `lobster2run` harness (`docs/PORT-LOBSTER2.md`). The port is 36 pre-wired slots; this card wires slot `p06-strings-bytes` (surface `packet`). The foundation already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing, so this slot is standalone. The slot owns four stub files, all present and red at base: the emitter hook `internal/codegen/lobster2/slot_p06-strings-bytes.go` (a `slotP06StringsBytes` registered with `registerSlot`), the checked-in runtime `internal/codegen/lobster2/runtime/slot_p06-strings-bytes.lobster`, the test `internal/codegen/lobster2/slot_p06-strings-bytes_test.go` (`TestSlot_Lobster2_P06StringsBytes` and `TestSlot_Lobster2_P06StringsBytesNegativeControl`), and the carry registration `compiler/carries_lobster2_p06-strings-bytes.go`. Edit exactly the files in PATHS; leave every other file alone.

THE STANDARD. The porting contract is `docs/PORT-LOBSTER2.md`. The wire law for this slot is docs/SPEC.md §4.3 and §5 (trust model), and docs/PACKET-WIRE-ALGORITHM.md §1.3 (BYTES), §2.4, §3.3 and §3.6 (string(N) content). Read `docs/lang/lobster/` (`language_reference.md`, `language_spec.md`, `type_checker.md`) for the Lobster facts the port is written against: `int` is signed 64-bit on every platform, `string` is the byte buffer, and the bitwise operators are signed, so every unsigned shift and complement is masked to width. Implement the codec from the algorithm pages and prove it against the oracles named there in their order. Never hardcode a fixture's bytes or bit counts into the emitter or the runtime: the emitter walks `ir.Unit` for exactly the constructs this slot names, the runtime implements each primitive once, and the oracle decides. A byte encoded differently is a byte that does not come back; do not re-pin a golden under an unchanged schema.

- `string(N)`/`bytes(N)`: `PUT_RANGED(length,0,N)` then `PUT_BYTES` with ALIGN inside the primitive; length 0 still aligns.
- Bulk `[N]uint8` only at a proven byte boundary; counted arrays never bulk.
- Read: length outside [0,N] refuses; string then interior-0x00 check, then UTF-8 Table 3-7 (overlongs, surrogates, >10FFFF, 0xFE/0xFF refuse). bytes: neither check.
- Tail past used length never rewritten.

THE TASK. Wire the slot's codec.
- Go hook: `slotP06StringsBytes` in `internal/codegen/lobster2/slot_p06-strings-bytes.go`, replacing the `slotUnimplemented("p06-strings-bytes")` return with an emitter that walks `ir.Unit` for exactly the constructs this slot names and emits the Lobster declarations and codec bodies into the unit's files.
- Runtime: `internal/codegen/lobster2/runtime/slot_p06-strings-bytes.lobster`, the checked-in Lobster primitives the generated `<Base>.lobster` files import.
- Carry: `compiler/carries_lobster2_p06-strings-bytes.go` registers the constructs this slot carries via `registerCarried("lobster2", construct)`.
- Corpus: examples/Wire.schema; testdata/wire/chat.bin/.bits; §6.4 string.txt (thirteen refusals) + bytes.txt.
- Positive round-trip: Read each golden, write the value back, and require the bytes and the `.bits` logical bit count to be identical.
- Refusals: interior 0x00 in used bytes; overlong UTF-8 0xC0 0xAF; length one above N; each refuses by name and nothing further decodes.
- NegativeControl: Insert 0x00 into used string bytes in a temp copy; refused as interior null; `TestSlot_Lobster2_P06StringsBytesNegativeControl` drives this through `lobster2run` and asserts the mutation goes red, never a silent accept or a clamp.

PUBLIC TEXT. Technical description only: the constructs this slot names, their wire encoding, the oracle corpus, the named refusals, and the negative control. No process, no tooling, no people; list the edited files in PATHS.

REPORT. List the edited files in PATHS and state that `DONE-WHEN` is green: the slot's corpus accepted exactly, its refusals refused by name, and its negative control went red where the digest says. No other file changed.
