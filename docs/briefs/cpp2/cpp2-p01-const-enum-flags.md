tier: pro
PATHS: internal/codegen/cpp2/slot_p01-const-enum-flags.go, internal/codegen/cpp2/runtime/slot_p01-const-enum-flags.hpp, internal/codegen/cpp2/slot_p01-const-enum-flags_test.go, compiler/carries_cpp2_p01-const-enum-flags.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/cpp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/cpp2/'
TAGS: lang=cpp2 slot=p01-const-enum-flags surface=packet wave=secondary

# p01-const-enum-flags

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

Exact sections: docs/SPEC.md §4.8, §4.10; docs/PACKET-WIRE-ALGORITHM.md §2.2, §2.4.

- const(V,N): emit V in exactly N bits; reader refuses any value != V.
- reserved(N): emit 0; reader refuses any nonzero reserved bit.
- enum: PUT_RANGED(ordinal,0,Max) with Max = variant count (None=0, dense from 1); reader GET_RANGED so every value names a variant.
- flags: W raw bits (W = variant count or widened max); every pattern legal on read; writer asserts value < 2^W when W<64.
- Field-order items in the bit stream: no ids, no padding unless schema writes align.

## THE TASK

Fill the four files named in PATHS:

- `internal/codegen/cpp2/slot_p01-const-enum-flags.go` — the Go emitter fragment, registered
  via `registerSlot("p01-const-enum-flags", ...)` in the cpp2 slot registry.
- `internal/codegen/cpp2/runtime/slot_p01-const-enum-flags.hpp` — the C++20 runtime header,
  header-only, compiling standalone under `c++ -std=c++20 -O1 -Wall -Werror`.
- `internal/codegen/cpp2/slot_p01-const-enum-flags_test.go` — the Go slot test:
  `TestSlot_Cpp2_P01ConstEnumFlags` (the positive proof) and
  `TestSlot_Cpp2_P01ConstEnumFlagsNegativeControl` (the named refusal control).
- `compiler/carries_cpp2_p01-const-enum-flags.go` — the slot's construct registration via
  `registerCarried`, so the central construct gate answers for the constructs
  this slot covers.

Corpus vectors: examples/Wire.schema; testdata/wire/probe_header.bin/.bits; probearray.bin (Weapon enum); shipcreate_flags.bin.

Positive round-trip: emit a legal value through the slot's construct, compile
the emitted C++20 against the runtime under `c++ -std=c++20 -O1 -Wall -Werror`,
run it against the corpus vectors above, and match the oracle byte-for-byte
(and the `.bits` count where the corpus carries one).

Refusals: const mismatch in probe_header; nonzero reserved bits; enum ordinal above variant count in headroom.

NegativeControl: flip one const bit in a probe_header temp copy; the read must refuse. `TestSlot_Cpp2_P01ConstEnumFlagsNegativeControl` performs this control in a
temp copy.

## PUBLIC TEXT

This brief wires the `p01-const-enum-flags` emission for the clean-room `cpp2` C++20 target:
packet-surface work proven against the shared corpus vectors by a positive
round-trip and the slot's named refusal controls. The four files named in PATHS
are the Go emitter hook, the C++20 runtime header, the Go slot test, and the
compiler carries-registration. Nothing is hardcoded from a fixture byte; every
oracle byte is read from the shared corpus.

## REPORT

This brief is one of 36 rendered into docs/briefs/cpp2/. Its DONE-WHEN is the
slot test command above, which must exit 0. The files this brief governs are
the four named in PATHS.
