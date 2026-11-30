tier: pro
PATHS: internal/codegen/c2/slot_p04-floats-compressed.go, internal/codegen/c2/runtime/slot_p04-floats-compressed.h, internal/codegen/c2/slot_p04-floats-compressed_test.go, compiler/carries_c2_p04-floats-compressed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=p04-floats-compressed surface=packet wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_p04-floats-compressed.go`, the C runtime header `runtime/slot_p04-floats-compressed.h`, the harness test `slot_p04-floats-compressed_test.go`, and the compiler registration `compiler/carries_c2_p04-floats-compressed.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/SPEC.md §4.3 (field types and wire encodings), and docs/PACKET-WIRE-ALGORITHM.md §2.5 (compressed float, write), §3.4 (compressed float, read). This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- float32/64: raw IEEE-754 bits; -0 and subnormals bit-exact; NaN and each infinity refused as non_finite_float on read.
- Compressed: steps=ceil(clamp((max-min)/res,1,4294967040)); wire_bits=bits_required(0,steps).
- Write: value checked finite and in [min,max] BEFORE quantizing; scaled rounds to f32 before +0.5; integer=floor(scaled+0.5) clamped to steps (quantization clamp only). No FMA.
- Read: integer>steps refuses; value=(integer/steps)*delta in f32, then +min.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_p04-floats-compressed.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for float32/64 as raw IEEE-754 bits and for compressed floats through the two-rounding quantize path, with no FMA. The C runtime it calls is `internal/codegen/c2/runtime/slot_p04-floats-compressed.h`: the float bit write/read with the non-finite refusal, and the compressed path: steps, wire_bits, the finite/in-range check before quantizing, and the value reconstruct. The harness test is `internal/codegen/c2/slot_p04-floats-compressed_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_p04-floats-compressed.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: testdata/wire/compressed_probe.bin/.bits; bench_packet.bin; §6.4 float.txt/double.txt/compressed_float.txt.

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): NaN bits; +Inf bits; compressed integer steps+1; off-range finite write.

NegativeControl: Write integer steps+1 into a compressed field copy; read must refuse.

## PUBLIC TEXT

IEEE-754 finite floats; the two-rounding compressed path. float32/64: raw IEEE-754 bits; -0 and subnormals bit-exact; NaN and each infinity refused as non_finite_float on read.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

