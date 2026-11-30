tier: pro
PATHS: internal/codegen/c2/slot_p08-packet-structs-unions.go, internal/codegen/c2/runtime/slot_p08-packet-structs-unions.h, internal/codegen/c2/slot_p08-packet-structs-unions_test.go, compiler/carries_c2_p08-packet-structs-unions.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=p08-packet-structs-unions surface=packet wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_p08-packet-structs-unions.go`, the C runtime header `runtime/slot_p08-packet-structs-unions.h`, the harness test `slot_p08-packet-structs-unions_test.go`, and the compiler registration `compiler/carries_c2_p08-packet-structs-unions.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/SPEC.md §4.8 (unions, first-class one-of fields), and docs/PACKET-WIRE-ALGORITHM.md §2.2 (WRITE_ITEM, if/else), §2.6 (union, write), §3.1 (READ_ITEM), §3.5 (union, read). This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- Nested type reads/writes in place at the current bit offset.
- if/else: branch costs no bits; reader reads taken side and ZEROES the other recursively.
- Union: tag via PUT_RANGED in bits_required(0,variant_count) (None=0), then only the selected arm; void arm = tag alone; empty union zero bits.
- Read: tag above count refuses; selected arm constructed with declared defaults on EVERY selection; unselected arms not rewritten.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_p08-packet-structs-unions.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for nested types, `if`/`else` (branch costs no bits, the untaken side read as zeroes) and unions by tag with declared defaults on every selected arm. The C runtime it calls is `internal/codegen/c2/runtime/slot_p08-packet-structs-unions.h`: PUT_RANGED/GET_RANGED for the union tag, the recursive zeroing of the untaken if-side, and the selected-arm construction with declared defaults on every read. The harness test is `internal/codegen/c2/slot_p08-packet-structs-unions_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_p08-packet-structs-unions.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: examples/Wire.schema; testdata/wire/probecollider.bin; examples/ArmDefaults.schema (byte 0x51); rigidbody_at_rest/moving if present.

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): union tag variant_count+1; untaken if-side must read zeroes.

NegativeControl: Set a union tag one above the count in a temp copy; refused.

## PUBLIC TEXT

nested types, if/else, unions by tag; untaken side zeroed. Nested type reads/writes in place at the current bit offset.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

