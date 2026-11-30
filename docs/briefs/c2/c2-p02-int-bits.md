tier: pro
PATHS: internal/codegen/c2/slot_p02-int-bits.go, internal/codegen/c2/runtime/slot_p02-int-bits.h, internal/codegen/c2/slot_p02-int-bits_test.go, compiler/carries_c2_p02-int-bits.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P02IntBits(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P02IntBits(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=p02-int-bits surface=packet wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_p02-int-bits.go`, the C runtime header `runtime/slot_p02-int-bits.h`, the harness test `slot_p02-int-bits_test.go`, and the compiler registration `compiler/carries_c2_p02-int-bits.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/SPEC.md §4.3 (field types and wire encodings) and §4.6 (shape checks), and docs/PACKET-WIRE-ALGORITHM.md §1.1 (PUT_BITS/GET_BITS), §1.4 (groups wider than 32), §2.4 (WRITE_SCALAR). This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- bits(N): PUT_VALUE(value,N), N in [1,64]; wider than 32 splits low-32 first.
- bare intN/uintN: exactly N raw bits; signed casts to same-width unsigned first (sign-extension corrupts).
- bool: one bit. Exhaustion mid-field refuses (bits_read+n <= 8*num_bytes checked first).
- PUT_BITS/GET_BITS width is [1,32]; degenerate widths emit no call.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_p02-int-bits.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for `bits(N)`, bare `intN`/`uintN` and `bool`, splitting anything wider than 32 bits low-32-first and refusing exhaustion mid-field. The C runtime it calls is `internal/codegen/c2/runtime/slot_p02-int-bits.h`: PUT_BITS/GET_BITS (width [1,32]), PUT_VALUE/GET_VALUE and the low-32-first groups for widths to 64, with the exhaustion check before any read. The harness test is `internal/codegen/c2/slot_p02-int-bits_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_p02-int-bits.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: examples/Wire.schema (bits 9/33/64); testdata/wire/probebits.bin/.bits; bench_bits.bin/.bits.

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): truncated final byte; write value not fitting declared width.

NegativeControl: Truncate probebits by one byte in a temp copy; reads past the end must refuse.

## PUBLIC TEXT

bits(N), bare intN/uintN, bool; low-32-first past 32. bits(N): PUT_VALUE(value,N), N in [1,64]; wider than 32 splits low-32 first.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P02IntBits(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

