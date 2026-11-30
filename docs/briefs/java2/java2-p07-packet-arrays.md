tier: pro
PATHS: internal/codegen/java2/slot_p07-packet-arrays.go, internal/codegen/java2/runtime/slot_p07-packet-arrays.java, internal/codegen/java2/slot_p07-packet-arrays_test.go, compiler/carries_java2_p07-packet-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=p07-packet-arrays surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the packet wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT and THE RUNTIME): the bit stream of docs/PACKET-WIRE-ALGORITHM.md §1, LSB-first, every integer wider than one byte little-endian, the primitive width [1,32] and wider values split into 32-bit groups least-significant first (§1.4). The writer and reader follow §2 and §3 step for step; reads validate everything in every build and refuse, never clamp. The oracle is docs/PACKET-WIRE-ALGORITHM.md §6, in order: the paired `.bin` fixtures and their `.bits` logical bit counts, read and rewritten byte-exactly. A golden is never re-pinned under an unchanged schema, and the generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is p07-packet-arrays, charged with docs/SPEC.md §4.6; docs/PACKET-WIRE-ALGORITHM.md §2.3, §3.3.
- [N]T: N elements back to back, no count
- [Min..N]T/[..N]T: count as PUT_RANGED over [Min,N], then that many elements; count bounded before iteration in every build
- elements past the used count are not rewritten; bulk [N]uint8 only at a proven byte boundary, else a per-byte loop

## THE TASK

Fill `internal/codegen/java2/slot_p07-packet-arrays.go` — the emission hook, registered from its `init` via `registerSlot("p07-packet-arrays", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("p07-packet-arrays")`. Land `internal/codegen/java2/runtime/slot_p07-packet-arrays.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_p07-packet-arrays.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_P07PacketArrays` in `internal/codegen/java2/slot_p07-packet-arrays_test.go`): read every corpus vector, then write it back and require the bytes and the .bits logical bit count to match.
- **Corpus**: examples/Wire.schema counted [1..8]; testdata/wire/probearray.bin/.bits; bench_ints.bin.
- **Refusals**: count below Min and above N; array truncated mid-element.
- **NegativeControl** (`TestSlot_Java2_P07PacketArraysNegativeControl`): Set a counted count to N+1 in a temp copy; refuse before iterating.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_P07PacketArrays` and `TestSlot_Java2_P07PacketArraysNegativeControl` verdicts (both green), and list the four edited files in PATHS.
