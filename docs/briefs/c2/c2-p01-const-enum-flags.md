tier: pro
PATHS: internal/codegen/c2/slot_p01-const-enum-flags.go, internal/codegen/c2/runtime/slot_p01-const-enum-flags.h, internal/codegen/c2/slot_p01-const-enum-flags_test.go, compiler/carries_c2_p01-const-enum-flags.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=p01-const-enum-flags surface=packet wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_p01-const-enum-flags.go`, the C runtime header `runtime/slot_p01-const-enum-flags.h`, the harness test `slot_p01-const-enum-flags_test.go`, and the compiler registration `compiler/carries_c2_p01-const-enum-flags.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/SPEC.md §4.8 (unions/const/reserved in the field grammar) and §4.10 (declined constructs), and docs/PACKET-WIRE-ALGORITHM.md §2.2 (WRITE_ITEM), §2.4 (WRITE_SCALAR). This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- const(V,N): emit V in exactly N bits; reader refuses any value != V.
- reserved(N): emit 0; reader refuses any nonzero reserved bit.
- enum: PUT_RANGED(ordinal,0,Max) with Max = variant count (None=0, dense from 1); reader GET_RANGED so every value names a variant.
- flags: W raw bits (W = variant count or widened max); every pattern legal on read; writer asserts value < 2^W when W<64.
- Field-order items in the bit stream: no ids, no padding unless schema writes align.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_p01-const-enum-flags.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for `const`, `reserved`, enum ordinals and `flags` raw bits, with no ids and no padding unless the schema writes an align. The C runtime it calls is `internal/codegen/c2/runtime/slot_p01-const-enum-flags.h`: PUT_RANGED/GET_RANGED for enum ordinals, the raw flags bit write/read, and the const/reserved refusal paths (a value != V, or a nonzero reserved bit). The harness test is `internal/codegen/c2/slot_p01-const-enum-flags_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_p01-const-enum-flags.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: examples/Wire.schema; testdata/wire/probe_header.bin/.bits; probearray.bin (Weapon enum); shipcreate_flags.bin.

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): const mismatch in probe_header; nonzero reserved bits; enum ordinal above variant count in headroom.

NegativeControl: Flip one const bit in a probe_header temp copy; the read must refuse.

## PUBLIC TEXT

const, reserved, enum ordinal, flags raw bits. const(V,N): emit V in exactly N bits; reader refuses any value != V.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

