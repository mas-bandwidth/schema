tier: pro
PATHS: internal/codegen/java2/slot_p02-int-bits.go, internal/codegen/java2/runtime/slot_p02-int-bits.java, internal/codegen/java2/slot_p02-int-bits_test.go, compiler/carries_java2_p02-int-bits.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P02IntBits(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P02IntBits(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=p02-int-bits surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the packet wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT and THE RUNTIME): the bit stream of docs/PACKET-WIRE-ALGORITHM.md §1, LSB-first, every integer wider than one byte little-endian, the primitive width [1,32] and wider values split into 32-bit groups least-significant first (§1.4). The writer and reader follow §2 and §3 step for step; reads validate everything in every build and refuse, never clamp. The oracle is docs/PACKET-WIRE-ALGORITHM.md §6, in order: the paired `.bin` fixtures and their `.bits` logical bit counts, read and rewritten byte-exactly. A golden is never re-pinned under an unchanged schema, and the generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is p02-int-bits, charged with docs/SPEC.md §4.3, §4.6; docs/PACKET-WIRE-ALGORITHM.md §1.1, §1.4, §2.4.
- bits(N) is PUT_VALUE(value,N), N in [1,64]; wider than 32 splits low-32 first
- bare intN/uintN is exactly N raw bits; signed casts to the same-width unsigned first (sign-extension corrupts)
- bool is one bit; exhaustion mid-field refuses (bits_read+n <= 8*num_bytes checked first)
- PUT_BITS/GET_BITS width is [1,32]; degenerate widths emit no call

## THE TASK

Fill `internal/codegen/java2/slot_p02-int-bits.go` — the emission hook, registered from its `init` via `registerSlot("p02-int-bits", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("p02-int-bits")`. Land `internal/codegen/java2/runtime/slot_p02-int-bits.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_p02-int-bits.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_P02IntBits` in `internal/codegen/java2/slot_p02-int-bits_test.go`): read every corpus vector, then write it back and require the bytes and the .bits logical bit count to match.
- **Corpus**: examples/Wire.schema (bits 9/33/64); testdata/wire/probebits.bin/.bits; bench_bits.bin/.bits.
- **Refusals**: truncated final byte; write value not fitting the declared width.
- **NegativeControl** (`TestSlot_Java2_P02IntBitsNegativeControl`): Truncate probebits by one byte in a temp copy; reads past the end must refuse.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_P02IntBits` and `TestSlot_Java2_P02IntBitsNegativeControl` verdicts (both green), and list the four edited files in PATHS.
