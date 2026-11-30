tier: pro
PATHS: internal/codegen/java2/slot_p03-ranged-int.go, internal/codegen/java2/runtime/slot_p03-ranged-int.java, internal/codegen/java2/slot_p03-ranged-int_test.go, compiler/carries_java2_p03-ranged-int.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P03RangedInt(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P03RangedInt(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=p03-ranged-int surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the packet wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT and THE RUNTIME): the bit stream of docs/PACKET-WIRE-ALGORITHM.md §1, LSB-first, every integer wider than one byte little-endian, the primitive width [1,32] and wider values split into 32-bit groups least-significant first (§1.4). The writer and reader follow §2 and §3 step for step; reads validate everything in every build and refuse, never clamp. The oracle is docs/PACKET-WIRE-ALGORITHM.md §6, in order: the paired `.bin` fixtures and their `.bits` logical bit counts, read and rewritten byte-exactly. A golden is never re-pinned under an unchanged schema, and the generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is p03-ranged-int, charged with docs/SPEC.md §4.3; docs/PACKET-WIRE-ALGORITHM.md §2.1, §2.4 (PUT_RANGED), §3.2 (GET_RANGED).
- bits_required = 0 iff min==max else bitlen(max-min), in the range's own width
- write offset = unsigned(value)-unsigned(min) via PUT_GROUPS32, low group first
- read refuses iff offset > unsigned(max)-unsigned(min); reject, never clamp
- unsigned domain end to end (ranges crossing zero, spans > 2^31); a degenerate range costs zero bits and a failed stream still refuses

## THE TASK

Fill `internal/codegen/java2/slot_p03-ranged-int.go` — the emission hook, registered from its `init` via `registerSlot("p03-ranged-int", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("p03-ranged-int")`. Land `internal/codegen/java2/runtime/slot_p03-ranged-int.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_p03-ranged-int.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_P03RangedInt` in `internal/codegen/java2/slot_p03-ranged-int_test.go`): read every corpus vector, then write it back and require the bytes and the .bits logical bit count to match.
- **Corpus**: testdata/wire/bench_ints.bin/.bits; examples/Types.schema; examples/Degenerate.schema.
- **Refusals**: all-ones offset above the span; ranged count outside [Min,N].
- **NegativeControl** (`TestSlot_Java2_P03RangedIntNegativeControl`): Set every bit of a small ranged field (offset above the span) in a temp copy; the read must refuse.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_P03RangedInt` and `TestSlot_Java2_P03RangedIntNegativeControl` verdicts (both green), and list the four edited files in PATHS.
