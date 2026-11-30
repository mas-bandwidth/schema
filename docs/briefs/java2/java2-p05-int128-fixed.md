tier: pro
PATHS: internal/codegen/java2/slot_p05-int128-fixed.go, internal/codegen/java2/runtime/slot_p05-int128-fixed.java, internal/codegen/java2/slot_p05-int128-fixed_test.go, compiler/carries_java2_p05-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=p05-int128-fixed surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the packet wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT and THE RUNTIME): the bit stream of docs/PACKET-WIRE-ALGORITHM.md §1, LSB-first, every integer wider than one byte little-endian, the primitive width [1,32] and wider values split into 32-bit groups least-significant first (§1.4). The writer and reader follow §2 and §3 step for step; reads validate everything in every build and refuse, never clamp. The oracle is docs/PACKET-WIRE-ALGORITHM.md §6, in order: the paired `.bin` fixtures and their `.bits` logical bit counts, read and rewritten byte-exactly. A golden is never re-pinned under an unchanged schema, and the generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is p05-int128-fixed, charged with docs/SPEC.md §4.3; docs/PACKET-WIRE-ALGORITHM.md §2.4, §3.3 (int128/fixed).
- uint128 bare: two 64-bit values, low first; bare int128 / ranged uint128 do not compile
- int128 ranged rides PUT_RANGED over 128 bits; bytes equal int64 where the range fits 64 bits
- fixed(I,F): offset = raw-(min<<F) in bitlen(max-min)+F bits, groups from the bottom; min==max costs ZERO bits
- reader refuses offset above the raw span; raw=(min<<F)+offset; exact round trip, never clamped

## THE TASK

Fill `internal/codegen/java2/slot_p05-int128-fixed.go` — the emission hook, registered from its `init` via `registerSlot("p05-int128-fixed", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("p05-int128-fixed")`. Land `internal/codegen/java2/runtime/slot_p05-int128-fixed.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_p05-int128-fixed.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_P05Int128Fixed` in `internal/codegen/java2/slot_p05-int128-fixed_test.go`): read every corpus vector, then write it back and require the bytes and the .bits logical bit count to match.
- **Corpus**: examples128/Ludicrous.schema; testdata/wire/ludicrous_state.bin/.bits; §6.4 fixed.txt/int128.txt/uint128.txt.
- **Refusals**: fixed offset above the raw span; truncation mid 128-bit group.
- **NegativeControl** (`TestSlot_Java2_P05Int128FixedNegativeControl`): Raise a fixed offset one above the span in a temp copy; the read refuses.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_P05Int128Fixed` and `TestSlot_Java2_P05Int128FixedNegativeControl` verdicts (both green), and list the four edited files in PATHS.
