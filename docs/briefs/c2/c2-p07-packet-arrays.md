tier: pro
PATHS: internal/codegen/c2/slot_p07-packet-arrays.go, internal/codegen/c2/runtime/slot_p07-packet-arrays.h, internal/codegen/c2/slot_p07-packet-arrays_test.go, compiler/carries_c2_p07-packet-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=p07-packet-arrays surface=packet wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_p07-packet-arrays.go`, the C runtime header `runtime/slot_p07-packet-arrays.h`, the harness test `slot_p07-packet-arrays_test.go`, and the compiler registration `compiler/carries_c2_p07-packet-arrays.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/SPEC.md §4.6 (shape checks), and docs/PACKET-WIRE-ALGORITHM.md §2.3 (WRITE_FIELD), §3.3 (READ_FIELD/READ_SCALAR). This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- [N]T: N elements back to back, no count.
- [Min..N]T/[..N]T: count as PUT_RANGED over [Min,N], then that many elements; count bounded before iteration in every build.
- Elements past used count not rewritten. Bulk [N]uint8 only at proven byte boundary, else per-byte loop.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_p07-packet-arrays.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for fixed `[N]T` (no count) and counted `[Min..N]T`/`[..N]T` (PUT_RANGED count then elements), bounding the count before any iteration. The C runtime it calls is `internal/codegen/c2/runtime/slot_p07-packet-arrays.h`: the array element loop with the count bounded by PUT_RANGED before iteration, and the bulk-vs-per-byte `[N]uint8` decision at a proven byte boundary. The harness test is `internal/codegen/c2/slot_p07-packet-arrays_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_p07-packet-arrays.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: examples/Wire.schema counted [1..8]; testdata/wire/probearray.bin/.bits; bench_ints.bin.

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): count below Min and above N; array truncated mid-element.

NegativeControl: Set a counted count to N+1 in a temp copy; refuse before iterating.

## PUBLIC TEXT

[N]T, [Min..N]T/[..N]T; count bounded before iteration. [N]T: N elements back to back, no count.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

