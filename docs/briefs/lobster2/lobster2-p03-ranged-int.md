tier: pro
PATHS: internal/codegen/lobster2/slot_p03-ranged-int.go, internal/codegen/lobster2/runtime/slot_p03-ranged-int.lobster, internal/codegen/lobster2/slot_p03-ranged-int_test.go, compiler/carries_lobster2_p03-ranged-int.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P03RangedInt(|NegativeControl)$" ./internal/codegen/lobster2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P03RangedInt(|NegativeControl)$" ./internal/codegen/lobster2/'
TAGS: lang=lobster2 slot=p03-ranged-int surface=packet wave=secondary

THE REPOSITORY. In the clean-room schema workspace, the `lobster2` backend of the schema compiler emits Lobster source for the v2026.8 toolchain and runs it under the `lobster2run` harness (`docs/PORT-LOBSTER2.md`). The port is 36 pre-wired slots; this card wires slot `p03-ranged-int` (surface `packet`). The foundation already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing, so this slot is standalone. The slot owns four stub files, all present and red at base: the emitter hook `internal/codegen/lobster2/slot_p03-ranged-int.go` (a `slotP03RangedInt` registered with `registerSlot`), the checked-in runtime `internal/codegen/lobster2/runtime/slot_p03-ranged-int.lobster`, the test `internal/codegen/lobster2/slot_p03-ranged-int_test.go` (`TestSlot_Lobster2_P03RangedInt` and `TestSlot_Lobster2_P03RangedIntNegativeControl`), and the carry registration `compiler/carries_lobster2_p03-ranged-int.go`. Edit exactly the files in PATHS; leave every other file alone.

THE STANDARD. The porting contract is `docs/PORT-LOBSTER2.md`. The wire law for this slot is docs/SPEC.md §4.3, and docs/PACKET-WIRE-ALGORITHM.md §2.1 (bits_required), §2.4 PUT_RANGED and §3.2 GET_RANGED. Read `docs/lang/lobster/` (`language_reference.md`, `language_spec.md`, `type_checker.md`) for the Lobster facts the port is written against: `int` is signed 64-bit on every platform, `string` is the byte buffer, and the bitwise operators are signed, so every unsigned shift and complement is masked to width. Implement the codec from the algorithm pages and prove it against the oracles named there in their order. Never hardcode a fixture's bytes or bit counts into the emitter or the runtime: the emitter walks `ir.Unit` for exactly the constructs this slot names, the runtime implements each primitive once, and the oracle decides. A byte encoded differently is a byte that does not come back; do not re-pin a golden under an unchanged schema.

- `bits_required` = 0 iff min==max else `bitlen(max-min)`, in the range's own width.
- Write offset = unsigned(value)-unsigned(min) via `PUT_GROUPS32`, low group first.
- Read refuses iff offset > unsigned(max)-unsigned(min); reject, never clamp.
- Unsigned domain end to end (ranges crossing zero, spans > 2^31). Degenerate range: zero bits, a failed stream still refuses.

THE TASK. Wire the slot's codec.
- Go hook: `slotP03RangedInt` in `internal/codegen/lobster2/slot_p03-ranged-int.go`, replacing the `slotUnimplemented("p03-ranged-int")` return with an emitter that walks `ir.Unit` for exactly the constructs this slot names and emits the Lobster declarations and codec bodies into the unit's files.
- Runtime: `internal/codegen/lobster2/runtime/slot_p03-ranged-int.lobster`, the checked-in Lobster primitives the generated `<Base>.lobster` files import.
- Carry: `compiler/carries_lobster2_p03-ranged-int.go` registers the constructs this slot carries via `registerCarried("lobster2", construct)`.
- Corpus: testdata/wire/bench_ints.bin/.bits; examples/Types.schema; examples/Degenerate.schema.
- Positive round-trip: Read each golden, write the value back, and require the bytes and the `.bits` logical bit count to be identical.
- Refusals: all-ones offset above the span; ranged count outside [Min,N]; each refuses by name and nothing further decodes.
- NegativeControl: Set every bit of a small ranged field (offset above span) in a temp copy; read must refuse; `TestSlot_Lobster2_P03RangedIntNegativeControl` drives this through `lobster2run` and asserts the mutation goes red, never a silent accept or a clamp.

PUBLIC TEXT. Technical description only: the constructs this slot names, their wire encoding, the oracle corpus, the named refusals, and the negative control. No process, no tooling, no people; list the edited files in PATHS.

REPORT. List the edited files in PATHS and state that `DONE-WHEN` is green: the slot's corpus accepted exactly, its refusals refused by name, and its negative control went red where the digest says. No other file changed.
