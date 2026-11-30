tier: pro
PATHS: internal/codegen/java2/slot_p01-const-enum-flags.go, internal/codegen/java2/runtime/slot_p01-const-enum-flags.java, internal/codegen/java2/slot_p01-const-enum-flags_test.go, compiler/carries_java2_p01-const-enum-flags.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=p01-const-enum-flags surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the packet wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT and THE RUNTIME): the bit stream of docs/PACKET-WIRE-ALGORITHM.md §1, LSB-first, every integer wider than one byte little-endian, the primitive width [1,32] and wider values split into 32-bit groups least-significant first (§1.4). The writer and reader follow §2 and §3 step for step; reads validate everything in every build and refuse, never clamp. The oracle is docs/PACKET-WIRE-ALGORITHM.md §6, in order: the paired `.bin` fixtures and their `.bits` logical bit counts, read and rewritten byte-exactly. A golden is never re-pinned under an unchanged schema, and the generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is p01-const-enum-flags, charged with docs/SPEC.md §4.8, §4.10; docs/PACKET-WIRE-ALGORITHM.md §2.2, §2.4.
- const(V,N) emits V in exactly N bits; a reader refuses any value != V
- reserved(N) emits 0; a reader refuses any nonzero reserved bit
- enum rides as PUT_RANGED(ordinal,0,Max) with Max = variant count (None=0, dense from 1); GET_RANGED so every value names a variant
- flags ride as W raw bits (W = variant count or the widened max); every pattern is legal on read; the writer asserts value < 2^W when W<64
- field-order items in the bit stream carry no ids and no padding unless the schema writes align

## THE TASK

Fill `internal/codegen/java2/slot_p01-const-enum-flags.go` — the emission hook, registered from its `init` via `registerSlot("p01-const-enum-flags", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("p01-const-enum-flags")`. Land `internal/codegen/java2/runtime/slot_p01-const-enum-flags.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_p01-const-enum-flags.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_P01ConstEnumFlags` in `internal/codegen/java2/slot_p01-const-enum-flags_test.go`): read every corpus vector, then write it back and require the bytes and the .bits logical bit count to match.
- **Corpus**: examples/Wire.schema; testdata/wire/probe_header.bin/.bits; probearray.bin (Weapon enum); shipcreate_flags.bin.
- **Refusals**: const mismatch in probe_header; nonzero reserved bits; enum ordinal above the variant count in headroom.
- **NegativeControl** (`TestSlot_Java2_P01ConstEnumFlagsNegativeControl`): Flip one const bit in a probe_header temp copy; the read must refuse.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_P01ConstEnumFlags` and `TestSlot_Java2_P01ConstEnumFlagsNegativeControl` verdicts (both green), and list the four edited files in PATHS.
