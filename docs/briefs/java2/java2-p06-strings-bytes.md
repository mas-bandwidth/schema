tier: pro
PATHS: internal/codegen/java2/slot_p06-strings-bytes.go, internal/codegen/java2/runtime/slot_p06-strings-bytes.java, internal/codegen/java2/slot_p06-strings-bytes_test.go, compiler/carries_java2_p06-strings-bytes.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=p06-strings-bytes surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the packet wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT and THE RUNTIME): the bit stream of docs/PACKET-WIRE-ALGORITHM.md §1, LSB-first, every integer wider than one byte little-endian, the primitive width [1,32] and wider values split into 32-bit groups least-significant first (§1.4). The writer and reader follow §2 and §3 step for step; reads validate everything in every build and refuse, never clamp. The oracle is docs/PACKET-WIRE-ALGORITHM.md §6, in order: the paired `.bin` fixtures and their `.bits` logical bit counts, read and rewritten byte-exactly. A golden is never re-pinned under an unchanged schema, and the generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is p06-strings-bytes, charged with docs/SPEC.md §4.3, §5; docs/PACKET-WIRE-ALGORITHM.md §1.3, §2.4, §3.3, §3.6.
- string(N)/bytes(N): PUT_RANGED(length,0,N) then PUT_BYTES with ALIGN inside the primitive; length 0 still aligns
- bulk [N]uint8 only at a proven byte boundary; counted arrays never bulk
- read: length outside [0,N] refuses; string then the interior-0x00 check, then UTF-8 Table 3-7 (overlongs, surrogates, >10FFFF, 0xFE/0xFF refuse); bytes runs neither check
- tail past the used length is never rewritten

## THE TASK

Fill `internal/codegen/java2/slot_p06-strings-bytes.go` — the emission hook, registered from its `init` via `registerSlot("p06-strings-bytes", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("p06-strings-bytes")`. Land `internal/codegen/java2/runtime/slot_p06-strings-bytes.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_p06-strings-bytes.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_P06StringsBytes` in `internal/codegen/java2/slot_p06-strings-bytes_test.go`): read every corpus vector, then write it back and require the bytes and the .bits logical bit count to match.
- **Corpus**: examples/Wire.schema; testdata/wire/chat.bin/.bits; §6.4 string.txt (thirteen refusals) + bytes.txt.
- **Refusals**: interior 0x00 in used bytes; overlong UTF-8 0xC0 0xAF; length one above N.
- **NegativeControl** (`TestSlot_Java2_P06StringsBytesNegativeControl`): Insert 0x00 into the used string bytes in a temp copy; refused as an interior null.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_P06StringsBytes` and `TestSlot_Java2_P06StringsBytesNegativeControl` verdicts (both green), and list the four edited files in PATHS.
