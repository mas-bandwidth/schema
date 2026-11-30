tier: pro
PATHS: internal/codegen/c2/slot_p03-ranged-int.go, internal/codegen/c2/runtime/slot_p03-ranged-int.h, internal/codegen/c2/slot_p03-ranged-int_test.go, compiler/carries_c2_p03-ranged-int.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P03RangedInt(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P03RangedInt(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=p03-ranged-int surface=packet wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_p03-ranged-int.go`, the C runtime header `runtime/slot_p03-ranged-int.h`, the harness test `slot_p03-ranged-int_test.go`, and the compiler registration `compiler/carries_c2_p03-ranged-int.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/SPEC.md §4.3 (field types and wire encodings), and docs/PACKET-WIRE-ALGORITHM.md §2.1 (bits_required), §2.4 PUT_RANGED (WRITE_SCALAR), §3.2 GET_RANGED. This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- bits_required = 0 iff min==max else bitlen(max-min), in the range's own width.
- Write offset = unsigned(value)-unsigned(min) via PUT_GROUPS32, low group first.
- Read refuses iff offset > unsigned(max)-unsigned(min); reject, never clamp.
- Unsigned domain end to end (ranges crossing zero, spans > 2^31). Degenerate range: zero bits, failed stream still refuses.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_p03-ranged-int.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for ranged integers, writing `unsigned(value)-unsigned(min)` through PUT_GROUPS32 (low group first) and refusing any offset above the span on read, never clamping. The C runtime it calls is `internal/codegen/c2/runtime/slot_p03-ranged-int.h`: PUT_RANGED/GET_RANGED over unsigned offsets, bits_required over the range, and the PUT_GROUPS32/GET_GROUPS32 low-32-first group path. The harness test is `internal/codegen/c2/slot_p03-ranged-int_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_p03-ranged-int.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: testdata/wire/bench_ints.bin/.bits; examples/Types.schema; examples/Degenerate.schema.

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): all-ones offset above the span; ranged count outside [Min,N].

NegativeControl: Set every bit of a small ranged field (offset above span) in a temp copy; read must refuse.

## PUBLIC TEXT

PUT_RANGED/GET_RANGED, unsigned offset, never clamp. bits_required = 0 iff min==max else bitlen(max-min), in the range's own width.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P03RangedInt(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

