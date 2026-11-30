tier: pro
PATHS: internal/codegen/java2/slot_p08-packet-structs-unions.go, internal/codegen/java2/runtime/slot_p08-packet-structs-unions.java, internal/codegen/java2/slot_p08-packet-structs-unions_test.go, compiler/carries_java2_p08-packet-structs-unions.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=p08-packet-structs-unions surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the packet wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT and THE RUNTIME): the bit stream of docs/PACKET-WIRE-ALGORITHM.md §1, LSB-first, every integer wider than one byte little-endian, the primitive width [1,32] and wider values split into 32-bit groups least-significant first (§1.4). The writer and reader follow §2 and §3 step for step; reads validate everything in every build and refuse, never clamp. The oracle is docs/PACKET-WIRE-ALGORITHM.md §6, in order: the paired `.bin` fixtures and their `.bits` logical bit counts, read and rewritten byte-exactly. A golden is never re-pinned under an unchanged schema, and the generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is p08-packet-structs-unions, charged with docs/SPEC.md §4.8; docs/PACKET-WIRE-ALGORITHM.md §2.2 (if/else), §2.6, §3.1, §3.5.
- nested type reads/writes in place at the current bit offset
- if/else: the branch costs no bits; the reader reads the taken side and ZEROES the other recursively
- union: tag via PUT_RANGED in bits_required(0,variant_count) (None=0), then only the selected arm; a void arm is the tag alone; an empty union is zero bits
- read: tag above the count refuses; the selected arm is constructed with declared defaults on EVERY selection; unselected arms are not rewritten

## THE TASK

Fill `internal/codegen/java2/slot_p08-packet-structs-unions.go` — the emission hook, registered from its `init` via `registerSlot("p08-packet-structs-unions", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("p08-packet-structs-unions")`. Land `internal/codegen/java2/runtime/slot_p08-packet-structs-unions.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_p08-packet-structs-unions.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_P08PacketStructsUnions` in `internal/codegen/java2/slot_p08-packet-structs-unions_test.go`): read every corpus vector, then write it back and require the bytes and the .bits logical bit count to match.
- **Corpus**: examples/Wire.schema; testdata/wire/probecollider.bin; examples/ArmDefaults.schema (byte 0x51); rigidbody_at_rest/moving if present.
- **Refusals**: union tag variant_count+1; untaken if-side must read zeroes.
- **NegativeControl** (`TestSlot_Java2_P08PacketStructsUnionsNegativeControl`): Set a union tag one above the count in a temp copy; the read refuses.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_P08PacketStructsUnions` and `TestSlot_Java2_P08PacketStructsUnionsNegativeControl` verdicts (both green), and list the four edited files in PATHS.
