tier: pro
PATHS: internal/codegen/java2/slot_p04-floats-compressed.go, internal/codegen/java2/runtime/slot_p04-floats-compressed.java, internal/codegen/java2/slot_p04-floats-compressed_test.go, compiler/carries_java2_p04-floats-compressed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=p04-floats-compressed surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the packet wire exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT and THE RUNTIME): the bit stream of docs/PACKET-WIRE-ALGORITHM.md §1, LSB-first, every integer wider than one byte little-endian, the primitive width [1,32] and wider values split into 32-bit groups least-significant first (§1.4). The writer and reader follow §2 and §3 step for step; reads validate everything in every build and refuse, never clamp. The oracle is docs/PACKET-WIRE-ALGORITHM.md §6, in order: the paired `.bin` fixtures and their `.bits` logical bit counts, read and rewritten byte-exactly. A golden is never re-pinned under an unchanged schema, and the generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is p04-floats-compressed, charged with docs/SPEC.md §4.3; docs/PACKET-WIRE-ALGORITHM.md §2.5 (write), §3.4 (read).
- float32/64 ride as raw IEEE-754 bits; -0 and subnormals are bit-exact; NaN and each infinity refuse as non_finite_float on read
- compressed: steps=ceil(clamp((max-min)/res,1,4294967040)); wire_bits=bits_required(0,steps)
- write: value checked finite and in [min,max] BEFORE quantizing; scaled rounds to f32 before +0.5; integer=floor(scaled+0.5) clamped to steps (quantization clamp only); no FMA
- read: integer>steps refuses; value=(integer/steps)*delta in f32, then +min

## THE TASK

Fill `internal/codegen/java2/slot_p04-floats-compressed.go` — the emission hook, registered from its `init` via `registerSlot("p04-floats-compressed", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("p04-floats-compressed")`. Land `internal/codegen/java2/runtime/slot_p04-floats-compressed.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_p04-floats-compressed.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_P04FloatsCompressed` in `internal/codegen/java2/slot_p04-floats-compressed_test.go`): read every corpus vector, then write it back and require the bytes and the .bits logical bit count to match.
- **Corpus**: testdata/wire/compressed_probe.bin/.bits; bench_packet.bin; §6.4 float.txt/double.txt/compressed_float.txt.
- **Refusals**: NaN bits; +Inf bits; compressed integer steps+1; off-range finite write.
- **NegativeControl** (`TestSlot_Java2_P04FloatsCompressedNegativeControl`): Write integer steps+1 into a compressed field copy; the read must refuse.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_P04FloatsCompressed` and `TestSlot_Java2_P04FloatsCompressedNegativeControl` verdicts (both green), and list the four edited files in PATHS.
