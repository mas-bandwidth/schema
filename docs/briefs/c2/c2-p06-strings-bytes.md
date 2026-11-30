tier: pro
PATHS: internal/codegen/c2/slot_p06-strings-bytes.go, internal/codegen/c2/runtime/slot_p06-strings-bytes.h, internal/codegen/c2/slot_p06-strings-bytes_test.go, compiler/carries_c2_p06-strings-bytes.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=p06-strings-bytes surface=packet wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_p06-strings-bytes.go`, the C runtime header `runtime/slot_p06-strings-bytes.h`, the harness test `slot_p06-strings-bytes_test.go`, and the compiler registration `compiler/carries_c2_p06-strings-bytes.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/SPEC.md §4.3 and §5 (the write contract), and docs/PACKET-WIRE-ALGORITHM.md §1.3 (BYTES), §2.4 (WRITE_SCALAR), §3.3 (READ_FIELD/READ_SCALAR), §3.6 (string(N) content). This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- string(N)/bytes(N): PUT_RANGED(length,0,N) then PUT_BYTES with ALIGN inside the primitive; length 0 still aligns.
- Bulk [N]uint8 only at a proven byte boundary; counted arrays never bulk.
- Read: length outside [0,N] refuses; string then interior-0x00 check, then UTF-8 Table 3-7 (overlongs, surrogates, >10FFFF, 0xFE/0xFF refuse). bytes: neither check.
- Tail past used length never rewritten.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_p06-strings-bytes.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for `string(N)`/`bytes(N)` as PUT_RANGED length, ALIGN, then used bytes, leaving the tail past used length untouched. The C runtime it calls is `internal/codegen/c2/runtime/slot_p06-strings-bytes.h`: PUT_RANGED length, ALIGN, BYTES, and the string content rules: interior null first, then UTF-8 Table 3-7 (overlongs, surrogates, >10FFFF, 0xFE/0xFF) — bytes skips both checks. The harness test is `internal/codegen/c2/slot_p06-strings-bytes_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_p06-strings-bytes.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: examples/Wire.schema; testdata/wire/chat.bin/.bits; §6.4 string.txt (thirteen refusals) + bytes.txt.

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): interior 0x00 in used bytes; overlong UTF-8 0xC0 0xAF; length one above N.

NegativeControl: Insert 0x00 into used string bytes in a temp copy; refused as interior null.

## PUBLIC TEXT

string(N)/bytes(N) length+align+bytes; UTF-8 and interior null. string(N)/bytes(N): PUT_RANGED(length,0,N) then PUT_BYTES with ALIGN inside the primitive; length 0 still aligns.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

