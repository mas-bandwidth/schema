tier: pro
PATHS: internal/codegen/lobster2/slot_p05-int128-fixed.go, internal/codegen/lobster2/runtime/slot_p05-int128-fixed.lobster, internal/codegen/lobster2/slot_p05-int128-fixed_test.go, compiler/carries_lobster2_p05-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/lobster2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/lobster2/'
TAGS: lang=lobster2 slot=p05-int128-fixed surface=packet wave=secondary

THE REPOSITORY. In the clean-room schema workspace, the `lobster2` backend of the schema compiler emits Lobster source for the v2026.8 toolchain and runs it under the `lobster2run` harness (`docs/PORT-LOBSTER2.md`). The port is 36 pre-wired slots; this card wires slot `p05-int128-fixed` (surface `packet`). The foundation already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing, so this slot is standalone. The slot owns four stub files, all present and red at base: the emitter hook `internal/codegen/lobster2/slot_p05-int128-fixed.go` (a `slotP05Int128Fixed` registered with `registerSlot`), the checked-in runtime `internal/codegen/lobster2/runtime/slot_p05-int128-fixed.lobster`, the test `internal/codegen/lobster2/slot_p05-int128-fixed_test.go` (`TestSlot_Lobster2_P05Int128Fixed` and `TestSlot_Lobster2_P05Int128FixedNegativeControl`), and the carry registration `compiler/carries_lobster2_p05-int128-fixed.go`. Edit exactly the files in PATHS; leave every other file alone.

THE STANDARD. The porting contract is `docs/PORT-LOBSTER2.md`. The wire law for this slot is docs/SPEC.md §4.3, and docs/PACKET-WIRE-ALGORITHM.md §2.4 and §3.3 (int128/fixed). Read `docs/lang/lobster/` (`language_reference.md`, `language_spec.md`, `type_checker.md`) for the Lobster facts the port is written against: `int` is signed 64-bit on every platform, `string` is the byte buffer, and the bitwise operators are signed, so every unsigned shift and complement is masked to width. Implement the codec from the algorithm pages and prove it against the oracles named there in their order. Never hardcode a fixture's bytes or bit counts into the emitter or the runtime: the emitter walks `ir.Unit` for exactly the constructs this slot names, the runtime implements each primitive once, and the oracle decides. A byte encoded differently is a byte that does not come back; do not re-pin a golden under an unchanged schema.

- `uint128` bare: two 64-bit values, low first. Bare `int128` / ranged `uint128` do not compile.
- `int128` ranged via `PUT_RANGED` over 128 bits; bytes equal int64 where the range fits 64 bits.
- `fixed(I,F)`: offset = raw-(min<<F) in `bitlen(max-min)+F` bits, groups from the bottom; min==max costs ZERO bits.
- Reader refuses offset above raw span; raw=(min<<F)+offset; exact round trip, never clamped.

THE TASK. Wire the slot's codec.
- Go hook: `slotP05Int128Fixed` in `internal/codegen/lobster2/slot_p05-int128-fixed.go`, replacing the `slotUnimplemented("p05-int128-fixed")` return with an emitter that walks `ir.Unit` for exactly the constructs this slot names and emits the Lobster declarations and codec bodies into the unit's files.
- Runtime: `internal/codegen/lobster2/runtime/slot_p05-int128-fixed.lobster`, the checked-in Lobster primitives the generated `<Base>.lobster` files import.
- Carry: `compiler/carries_lobster2_p05-int128-fixed.go` registers the constructs this slot carries via `registerCarried("lobster2", construct)`.
- Corpus: examples128/Ludicrous.schema; testdata/wire/ludicrous_state.bin/.bits; §6.4 fixed.txt/int128.txt/uint128.txt.
- Positive round-trip: Read each golden, write the value back, and require the bytes and the `.bits` logical bit count to be identical.
- Refusals: fixed offset above raw span; truncation mid 128-bit group; each refuses by name and nothing further decodes.
- NegativeControl: Raise a fixed offset one above span in a temp copy; refused; `TestSlot_Lobster2_P05Int128FixedNegativeControl` drives this through `lobster2run` and asserts the mutation goes red, never a silent accept or a clamp.

PUBLIC TEXT. Technical description only: the constructs this slot names, their wire encoding, the oracle corpus, the named refusals, and the negative control. No process, no tooling, no people; list the edited files in PATHS.

REPORT. List the edited files in PATHS and state that `DONE-WHEN` is green: the slot's corpus accepted exactly, its refusals refused by name, and its negative control went red where the digest says. No other file changed.
