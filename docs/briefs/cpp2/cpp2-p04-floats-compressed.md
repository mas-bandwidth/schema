tier: pro
PATHS: internal/codegen/cpp2/slot_p04-floats-compressed.go, internal/codegen/cpp2/runtime/slot_p04-floats-compressed.hpp, internal/codegen/cpp2/slot_p04-floats-compressed_test.go, compiler/carries_cpp2_p04-floats-compressed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/cpp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/cpp2/'
TAGS: lang=cpp2 slot=p04-floats-compressed surface=packet wave=secondary

# p04-floats-compressed

## THE REPOSITORY

mas-bandwidth/schema — the schema compiler and its clean-room C++20 port target,
`cpp2` (docs/PORT-CPP2.md). In the clean-room schema workspace the four files
named in PATHS already exist as pre-wired stubs: the Go emitter hook, the C++20
runtime header, the Go slot test, and the compiler carries-registration. This
brief fills them in.

## THE STANDARD

The standard for this slot is docs/PORT-CPP2.md (the clean-room C++20 target
contract) together with the shared slot digest in docs/briefs/SLOT-DIGESTS.md
and the exact sections named below. The slot implements the wire from the
standard pages only; it must not hardcode fixture bytes — every oracle byte
comes from the shared fixtures under testdata/ and examples/, read and
compared, never embedded as a literal in the emitter or the runtime.

Exact sections: docs/SPEC.md §4.3; docs/PACKET-WIRE-ALGORITHM.md §2.5 (write), §3.4 (read).

- float32/64: raw IEEE-754 bits; -0 and subnormals bit-exact; NaN and each infinity refused as non_finite_float on read.
- Compressed: steps=ceil(clamp((max-min)/res,1,4294967040)); wire_bits=bits_required(0,steps).
- Write: value checked finite and in [min,max] BEFORE quantizing; scaled rounds to f32 before +0.5; integer=floor(scaled+0.5) clamped to steps (quantization clamp only). No FMA.
- Read: integer>steps refuses; value=(integer/steps)*delta in f32, then +min.

## THE TASK

Fill the four files named in PATHS:

- `internal/codegen/cpp2/slot_p04-floats-compressed.go` — the Go emitter fragment, registered
  via `registerSlot("p04-floats-compressed", ...)` in the cpp2 slot registry.
- `internal/codegen/cpp2/runtime/slot_p04-floats-compressed.hpp` — the C++20 runtime header,
  header-only, compiling standalone under `c++ -std=c++20 -O1 -Wall -Werror`.
- `internal/codegen/cpp2/slot_p04-floats-compressed_test.go` — the Go slot test:
  `TestSlot_Cpp2_P04FloatsCompressed` (the positive proof) and
  `TestSlot_Cpp2_P04FloatsCompressedNegativeControl` (the named refusal control).
- `compiler/carries_cpp2_p04-floats-compressed.go` — the slot's construct registration via
  `registerCarried`, so the central construct gate answers for the constructs
  this slot covers.

Corpus vectors: testdata/wire/compressed_probe.bin/.bits; bench_packet.bin; §6.4 float.txt/double.txt/compressed_float.txt.

Positive round-trip: emit a legal value through the slot's construct, compile
the emitted C++20 against the runtime under `c++ -std=c++20 -O1 -Wall -Werror`,
run it against the corpus vectors above, and match the oracle byte-for-byte
(and the `.bits` count where the corpus carries one).

Refusals: NaN bits; +Inf bits; compressed integer steps+1; off-range finite write.

NegativeControl: write integer steps+1 into a compressed field copy; read must refuse. `TestSlot_Cpp2_P04FloatsCompressedNegativeControl` performs this control in a
temp copy.

## PUBLIC TEXT

This brief wires the `p04-floats-compressed` emission for the clean-room `cpp2` C++20 target:
packet-surface work proven against the shared corpus vectors by a positive
round-trip and the slot's named refusal controls. The four files named in PATHS
are the Go emitter hook, the C++20 runtime header, the Go slot test, and the
compiler carries-registration. Nothing is hardcoded from a fixture byte; every
oracle byte is read from the shared corpus.

## REPORT

This brief is one of 36 rendered into docs/briefs/cpp2/. Its DONE-WHEN is the
slot test command above, which must exit 0. The files this brief governs are
the four named in PATHS.
