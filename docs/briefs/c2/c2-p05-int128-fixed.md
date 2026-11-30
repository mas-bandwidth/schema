tier: pro
PATHS: internal/codegen/c2/slot_p05-int128-fixed.go, internal/codegen/c2/runtime/slot_p05-int128-fixed.h, internal/codegen/c2/slot_p05-int128-fixed_test.go, compiler/carries_c2_p05-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=p05-int128-fixed surface=packet wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_p05-int128-fixed.go`, the C runtime header `runtime/slot_p05-int128-fixed.h`, the harness test `slot_p05-int128-fixed_test.go`, and the compiler registration `compiler/carries_c2_p05-int128-fixed.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/SPEC.md §4.3 (field types and wire encodings), and docs/PACKET-WIRE-ALGORITHM.md §2.4 (WRITE_SCALAR), §3.3 (READ_FIELD/READ_SCALAR) for int128/fixed. This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- uint128 bare: two 64-bit values, low first. Bare int128 / ranged uint128 do not compile.
- int128 ranged via PUT_RANGED over 128 bits; bytes equal int64 where the range fits 64 bits.
- fixed(I,F): offset = raw-(min<<F) in bitlen(max-min)+F bits, groups from the bottom; min==max costs ZERO bits.
- Reader refuses offset above raw span; raw=(min<<F)+offset; exact round trip, never clamped.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_p05-int128-fixed.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for bare `uint128` (low 64 first), ranged `int128` over 128 bits, and `fixed(I,F)`/`ufixed(I,F)` with groups from the bottom and zero bits when min==max. The C runtime it calls is `internal/codegen/c2/runtime/slot_p05-int128-fixed.h`: the 128-bit groups (low-32-first), PUT_RANGED/GET_RANGED over 128 bits, and the fixed-point offset arithmetic that refuses an offset above the raw span. The harness test is `internal/codegen/c2/slot_p05-int128-fixed_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_p05-int128-fixed.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: examples128/Ludicrous.schema; testdata/wire/ludicrous_state.bin/.bits; §6.4 fixed.txt/int128.txt/uint128.txt.

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): fixed offset above raw span; truncation mid 128-bit group.

NegativeControl: Raise a fixed offset one above span in a temp copy; refused.

## PUBLIC TEXT

uint128, ranged int128, fixed(I,F)/ufixed(I,F). uint128 bare: two 64-bit values, low first. Bare int128 / ranged uint128 do not compile.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

