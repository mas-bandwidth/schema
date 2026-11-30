tier: pro
PATHS: internal/codegen/lobster2/slot_p02-int-bits.go, internal/codegen/lobster2/runtime/slot_p02-int-bits.lobster, internal/codegen/lobster2/slot_p02-int-bits_test.go, compiler/carries_lobster2_p02-int-bits.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P02IntBits(|NegativeControl)$" ./internal/codegen/lobster2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P02IntBits(|NegativeControl)$" ./internal/codegen/lobster2/'
TAGS: lang=lobster2 slot=p02-int-bits surface=packet wave=secondary

THE REPOSITORY. In the clean-room schema workspace, the `lobster2` backend of the schema compiler emits Lobster source for the v2026.8 toolchain and runs it under the `lobster2run` harness (`docs/PORT-LOBSTER2.md`). The port is 36 pre-wired slots; this card wires slot `p02-int-bits` (surface `packet`). The foundation already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing, so this slot is standalone. The slot owns four stub files, all present and red at base: the emitter hook `internal/codegen/lobster2/slot_p02-int-bits.go` (a `slotP02IntBits` registered with `registerSlot`), the checked-in runtime `internal/codegen/lobster2/runtime/slot_p02-int-bits.lobster`, the test `internal/codegen/lobster2/slot_p02-int-bits_test.go` (`TestSlot_Lobster2_P02IntBits` and `TestSlot_Lobster2_P02IntBitsNegativeControl`), and the carry registration `compiler/carries_lobster2_p02-int-bits.go`. Edit exactly the files in PATHS; leave every other file alone.

THE STANDARD. The porting contract is `docs/PORT-LOBSTER2.md`. The wire law for this slot is docs/SPEC.md §4.3 (field types and their wire encodings) and §4.6 (shape checks), and docs/PACKET-WIRE-ALGORITHM.md §1.1 (PUT_BITS and GET_BITS), §1.4 (groups wider than 32) and §2.4 (WRITE_SCALAR). Read `docs/lang/lobster/` (`language_reference.md`, `language_spec.md`, `type_checker.md`) for the Lobster facts the port is written against: `int` is signed 64-bit on every platform, `string` is the byte buffer, and the bitwise operators are signed, so every unsigned shift and complement is masked to width. Implement the codec from the algorithm pages and prove it against the oracles named there in their order. Never hardcode a fixture's bytes or bit counts into the emitter or the runtime: the emitter walks `ir.Unit` for exactly the constructs this slot names, the runtime implements each primitive once, and the oracle decides. A byte encoded differently is a byte that does not come back; do not re-pin a golden under an unchanged schema.

- `bits(N)`: `PUT_VALUE(value,N)`, N in [1,64]; wider than 32 splits low-32 first.
- bare `intN`/`uintN`: exactly N raw bits; signed casts to same-width unsigned first (sign-extension corrupts).
- `bool`: one bit. Exhaustion mid-field refuses (`bits_read+n <= 8*num_bytes` checked first).
- `PUT_BITS`/`GET_BITS` width is [1,32]; degenerate widths emit no call.

THE TASK. Wire the slot's codec.
- Go hook: `slotP02IntBits` in `internal/codegen/lobster2/slot_p02-int-bits.go`, replacing the `slotUnimplemented("p02-int-bits")` return with an emitter that walks `ir.Unit` for exactly the constructs this slot names and emits the Lobster declarations and codec bodies into the unit's files.
- Runtime: `internal/codegen/lobster2/runtime/slot_p02-int-bits.lobster`, the checked-in Lobster primitives the generated `<Base>.lobster` files import.
- Carry: `compiler/carries_lobster2_p02-int-bits.go` registers the constructs this slot carries via `registerCarried("lobster2", construct)`.
- Corpus: examples/Wire.schema (bits 9/33/64); testdata/wire/probebits.bin/.bits; bench_bits.bin/.bits.
- Positive round-trip: Read each golden, write the value back, and require the bytes and the `.bits` logical bit count to be identical.
- Refusals: truncated final byte; write value not fitting declared width; each refuses by name and nothing further decodes.
- NegativeControl: Truncate probebits by one byte in a temp copy; reads past the end must refuse; `TestSlot_Lobster2_P02IntBitsNegativeControl` drives this through `lobster2run` and asserts the mutation goes red, never a silent accept or a clamp.

PUBLIC TEXT. Technical description only: the constructs this slot names, their wire encoding, the oracle corpus, the named refusals, and the negative control. No process, no tooling, no people; list the edited files in PATHS.

REPORT. List the edited files in PATHS and state that `DONE-WHEN` is green: the slot's corpus accepted exactly, its refusals refused by name, and its negative control went red where the digest says. No other file changed.
