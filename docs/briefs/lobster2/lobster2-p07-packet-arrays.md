tier: pro
PATHS: internal/codegen/lobster2/slot_p07-packet-arrays.go, internal/codegen/lobster2/runtime/slot_p07-packet-arrays.lobster, internal/codegen/lobster2/slot_p07-packet-arrays_test.go, compiler/carries_lobster2_p07-packet-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/lobster2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lobster2 -v -count=1 -run "^TestSlot_Lobster2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/lobster2/'
TAGS: lang=lobster2 slot=p07-packet-arrays surface=packet wave=secondary

THE REPOSITORY. In the clean-room schema workspace, the `lobster2` backend of the schema compiler emits Lobster source for the v2026.8 toolchain and runs it under the `lobster2run` harness (`docs/PORT-LOBSTER2.md`). The port is 36 pre-wired slots; this card wires slot `p07-packet-arrays` (surface `packet`). The foundation already carries `bool` and bare `uint8..uint64` packet and Form-1 table framing, so this slot is standalone. The slot owns four stub files, all present and red at base: the emitter hook `internal/codegen/lobster2/slot_p07-packet-arrays.go` (a `slotP07PacketArrays` registered with `registerSlot`), the checked-in runtime `internal/codegen/lobster2/runtime/slot_p07-packet-arrays.lobster`, the test `internal/codegen/lobster2/slot_p07-packet-arrays_test.go` (`TestSlot_Lobster2_P07PacketArrays` and `TestSlot_Lobster2_P07PacketArraysNegativeControl`), and the carry registration `compiler/carries_lobster2_p07-packet-arrays.go`. Edit exactly the files in PATHS; leave every other file alone.

THE STANDARD. The porting contract is `docs/PORT-LOBSTER2.md`. The wire law for this slot is docs/SPEC.md §4.6, and docs/PACKET-WIRE-ALGORITHM.md §2.3 (WRITE_FIELD) and §3.3 (READ_FIELD/READ_SCALAR). Read `docs/lang/lobster/` (`language_reference.md`, `language_spec.md`, `type_checker.md`) for the Lobster facts the port is written against: `int` is signed 64-bit on every platform, `string` is the byte buffer, and the bitwise operators are signed, so every unsigned shift and complement is masked to width. Implement the codec from the algorithm pages and prove it against the oracles named there in their order. Never hardcode a fixture's bytes or bit counts into the emitter or the runtime: the emitter walks `ir.Unit` for exactly the constructs this slot names, the runtime implements each primitive once, and the oracle decides. A byte encoded differently is a byte that does not come back; do not re-pin a golden under an unchanged schema.

- `[N]T`: N elements back to back, no count.
- `[Min..N]T`/`[..N]T`: count as `PUT_RANGED` over [Min,N], then that many elements; count bounded before iteration in every build.
- Elements past used count not rewritten. Bulk `[N]uint8` only at a proven byte boundary, else a per-byte loop.

THE TASK. Wire the slot's codec.
- Go hook: `slotP07PacketArrays` in `internal/codegen/lobster2/slot_p07-packet-arrays.go`, replacing the `slotUnimplemented("p07-packet-arrays")` return with an emitter that walks `ir.Unit` for exactly the constructs this slot names and emits the Lobster declarations and codec bodies into the unit's files.
- Runtime: `internal/codegen/lobster2/runtime/slot_p07-packet-arrays.lobster`, the checked-in Lobster primitives the generated `<Base>.lobster` files import.
- Carry: `compiler/carries_lobster2_p07-packet-arrays.go` registers the constructs this slot carries via `registerCarried("lobster2", construct)`.
- Corpus: examples/Wire.schema counted [1..8]; testdata/wire/probearray.bin/.bits; bench_ints.bin.
- Positive round-trip: Read each golden, write the value back, and require the bytes and the `.bits` logical bit count to be identical.
- Refusals: count below Min and above N; array truncated mid-element; each refuses by name and nothing further decodes.
- NegativeControl: Set a counted count to N+1 in a temp copy; refuse before iterating; `TestSlot_Lobster2_P07PacketArraysNegativeControl` drives this through `lobster2run` and asserts the mutation goes red, never a silent accept or a clamp.

PUBLIC TEXT. Technical description only: the constructs this slot names, their wire encoding, the oracle corpus, the named refusals, and the negative control. No process, no tooling, no people; list the edited files in PATHS.

REPORT. List the edited files in PATHS and state that `DONE-WHEN` is green: the slot's corpus accepted exactly, its refusals refused by name, and its negative control went red where the digest says. No other file changed.
