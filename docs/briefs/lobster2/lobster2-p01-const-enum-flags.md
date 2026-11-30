tier: pro
PATHS: internal/codegen/lobster2/slot_p01-const-enum-flags.go, internal/codegen/lobster2/runtime/slot_p01-const-enum-flags.lobster, internal/codegen/lobster2/slot_p01-const-enum-flags_test.go, compiler/carries_lobster2_p01-const-enum-flags.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/lobster2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/lobster2/'
TAGS: lang=lobster2 slot=p01-const-enum-flags surface=packet wave=secondary

THE REPOSITORY. In the clean-room schema workspace, the `lobster2` backend of the schema compiler emits Lobster source for the v2026.8 toolchain and runs it under the `lobster2run` harness (`docs/PORT-LOBSTER2.md`). The port is 36 pre-wired slots; this card wires slot `p01-const-enum-flags` (surface `packet`). The foundation already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing, so this slot is standalone. The slot owns four stub files, all present and red at base: the emitter hook `internal/codegen/lobster2/slot_p01-const-enum-flags.go` (a `slotP01ConstEnumFlags` registered with `registerSlot`), the checked-in runtime `internal/codegen/lobster2/runtime/slot_p01-const-enum-flags.lobster`, the test `internal/codegen/lobster2/slot_p01-const-enum-flags_test.go` (`TestSlot_Lobster2_P01ConstEnumFlags` and `TestSlot_Lobster2_P01ConstEnumFlagsNegativeControl`), and the carry registration `compiler/carries_lobster2_p01-const-enum-flags.go`. Edit exactly the files in PATHS; leave every other file alone.

THE STANDARD. The porting contract is `docs/PORT-LOBSTER2.md`. The wire law for this slot is docs/SPEC.md §4.8 (unions) and §4.10 (declined constructs), and docs/PACKET-WIRE-ALGORITHM.md §2.2 (WRITE_ITEM) and §2.4 (WRITE_SCALAR). Read `docs/lang/lobster/` (`language_reference.md`, `language_spec.md`, `type_checker.md`) for the Lobster facts the port is written against: `int` is signed 64-bit on every platform, `string` is the byte buffer, and the bitwise operators are signed, so every unsigned shift and complement is masked to width. Implement the codec from the algorithm pages and prove it against the oracles named there in their order. Never hardcode a fixture's bytes or bit counts into the emitter or the runtime: the emitter walks `ir.Unit` for exactly the constructs this slot names, the runtime implements each primitive once, and the oracle decides. A byte encoded differently is a byte that does not come back; do not re-pin a golden under an unchanged schema.

- `const(V,N)`: emit V in exactly N bits; reader refuses any value != V.
- `reserved(N)`: emit 0; reader refuses any nonzero reserved bit.
- enum: `PUT_RANGED(ordinal,0,Max)` with Max = variant count (None=0, dense from 1); reader `GET_RANGED` so every value names a variant.
- flags: W raw bits (W = variant count or widened max); every pattern legal on read; writer asserts value < 2^W when W<64.
- Field-order items in the bit stream: no ids, no padding unless the schema writes `align`.

THE TASK. Wire the slot's codec.
- Go hook: `slotP01ConstEnumFlags` in `internal/codegen/lobster2/slot_p01-const-enum-flags.go`, replacing the `slotUnimplemented("p01-const-enum-flags")` return with an emitter that walks `ir.Unit` for exactly the constructs this slot names and emits the Lobster declarations and codec bodies into the unit's files.
- Runtime: `internal/codegen/lobster2/runtime/slot_p01-const-enum-flags.lobster`, the checked-in Lobster primitives the generated `<Base>.lobster` files import.
- Carry: `compiler/carries_lobster2_p01-const-enum-flags.go` registers the constructs this slot carries via `registerCarried("lobster2", construct)`.
- Corpus: examples/Wire.schema; testdata/wire/probe_header.bin/.bits; probearray.bin (Weapon enum); shipcreate_flags.bin.
- Positive round-trip: Read each golden, write the value back, and require the bytes and the `.bits` logical bit count to be identical (docs/PACKET-WIRE-ALGORITHM.md §6).
- Refusals: const mismatch in probe_header; nonzero reserved bits; enum ordinal above variant count in headroom; each refuses by name and nothing further decodes.
- NegativeControl: Flip one const bit in a probe_header temp copy; the read must refuse; `TestSlot_Lobster2_P01ConstEnumFlagsNegativeControl` drives this through `lobster2run` and asserts the mutation goes red, never a silent accept or a clamp.

PUBLIC TEXT. Technical description only: the constructs this slot names, their wire encoding, the oracle corpus, the named refusals, and the negative control. No process, no tooling, no people; list the edited files in PATHS.

REPORT. List the edited files in PATHS and state that `DONE-WHEN` is green: the slot's corpus accepted exactly, its refusals refused by name, and its negative control went red where the digest says. No other file changed.
