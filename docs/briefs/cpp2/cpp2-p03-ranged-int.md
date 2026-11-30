tier: pro
PATHS: internal/codegen/cpp2/slot_p03-ranged-int.go, internal/codegen/cpp2/runtime/slot_p03-ranged-int.hpp, internal/codegen/cpp2/slot_p03-ranged-int_test.go, compiler/carries_cpp2_p03-ranged-int.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_P03RangedInt(|NegativeControl)$" ./internal/codegen/cpp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_P03RangedInt(|NegativeControl)$" ./internal/codegen/cpp2/'
TAGS: lang=cpp2 slot=p03-ranged-int surface=packet wave=secondary

# p03-ranged-int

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

Exact sections: docs/SPEC.md §4.3; docs/PACKET-WIRE-ALGORITHM.md §2.1, §2.4 (PUT_RANGED), §3.2 (GET_RANGED).

- bits_required = 0 iff min==max else bitlen(max-min), in the range's own width.
- Write offset = unsigned(value)-unsigned(min) via PUT_GROUPS32, low group first.
- Read refuses iff offset > unsigned(max)-unsigned(min); reject, never clamp.
- Unsigned domain end to end (ranges crossing zero, spans > 2^31). Degenerate range: zero bits, failed stream still refuses.

## THE TASK

Fill the four files named in PATHS:

- `internal/codegen/cpp2/slot_p03-ranged-int.go` — the Go emitter fragment, registered
  via `registerSlot("p03-ranged-int", ...)` in the cpp2 slot registry.
- `internal/codegen/cpp2/runtime/slot_p03-ranged-int.hpp` — the C++20 runtime header,
  header-only, compiling standalone under `c++ -std=c++20 -O1 -Wall -Werror`.
- `internal/codegen/cpp2/slot_p03-ranged-int_test.go` — the Go slot test:
  `TestSlot_Cpp2_P03RangedInt` (the positive proof) and
  `TestSlot_Cpp2_P03RangedIntNegativeControl` (the named refusal control).
- `compiler/carries_cpp2_p03-ranged-int.go` — the slot's construct registration via
  `registerCarried`, so the central construct gate answers for the constructs
  this slot covers.

Corpus vectors: testdata/wire/bench_ints.bin/.bits; examples/Types.schema; examples/Degenerate.schema.

Positive round-trip: emit a legal value through the slot's construct, compile
the emitted C++20 against the runtime under `c++ -std=c++20 -O1 -Wall -Werror`,
run it against the corpus vectors above, and match the oracle byte-for-byte
(and the `.bits` count where the corpus carries one).

Refusals: all-ones offset above the span; ranged count outside [Min,N].

NegativeControl: set every bit of a small ranged field (offset above span) in a temp copy; read must refuse. `TestSlot_Cpp2_P03RangedIntNegativeControl` performs this control in a
temp copy.

## PUBLIC TEXT

This brief wires the `p03-ranged-int` emission for the clean-room `cpp2` C++20 target:
packet-surface work proven against the shared corpus vectors by a positive
round-trip and the slot's named refusal controls. The four files named in PATHS
are the Go emitter hook, the C++20 runtime header, the Go slot test, and the
compiler carries-registration. Nothing is hardcoded from a fixture byte; every
oracle byte is read from the shared corpus.

## REPORT

This brief is one of 36 rendered into docs/briefs/cpp2/. Its DONE-WHEN is the
slot test command above, which must exit 0. The files this brief governs are
the four named in PATHS.
