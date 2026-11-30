tier: pro
PATHS: internal/codegen/cpp2/slot_p08-packet-structs-unions.go, internal/codegen/cpp2/runtime/slot_p08-packet-structs-unions.hpp, internal/codegen/cpp2/slot_p08-packet-structs-unions_test.go, compiler/carries_cpp2_p08-packet-structs-unions.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/cpp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/cpp2/'
TAGS: lang=cpp2 slot=p08-packet-structs-unions surface=packet wave=secondary

# p08-packet-structs-unions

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

Exact sections: docs/SPEC.md §4.8; docs/PACKET-WIRE-ALGORITHM.md §2.2 (if/else), §2.6, §3.1, §3.5.

- Nested type reads/writes in place at the current bit offset.
- if/else: branch costs no bits; reader reads taken side and ZEROES the other recursively.
- Union: tag via PUT_RANGED in bits_required(0,variant_count) (None=0), then only the selected arm; void arm = tag alone; empty union zero bits.
- Read: tag above count refuses; selected arm constructed with declared defaults on EVERY selection; unselected arms not rewritten.

## THE TASK

Fill the four files named in PATHS:

- `internal/codegen/cpp2/slot_p08-packet-structs-unions.go` — the Go emitter fragment, registered
  via `registerSlot("p08-packet-structs-unions", ...)` in the cpp2 slot registry.
- `internal/codegen/cpp2/runtime/slot_p08-packet-structs-unions.hpp` — the C++20 runtime header,
  header-only, compiling standalone under `c++ -std=c++20 -O1 -Wall -Werror`.
- `internal/codegen/cpp2/slot_p08-packet-structs-unions_test.go` — the Go slot test:
  `TestSlot_Cpp2_P08PacketStructsUnions` (the positive proof) and
  `TestSlot_Cpp2_P08PacketStructsUnionsNegativeControl` (the named refusal control).
- `compiler/carries_cpp2_p08-packet-structs-unions.go` — the slot's construct registration via
  `registerCarried`, so the central construct gate answers for the constructs
  this slot covers.

Corpus vectors: examples/Wire.schema; testdata/wire/probecollider.bin; examples/ArmDefaults.schema (byte 0x51); rigidbody_at_rest/moving if present.

Positive round-trip: emit a legal value through the slot's construct, compile
the emitted C++20 against the runtime under `c++ -std=c++20 -O1 -Wall -Werror`,
run it against the corpus vectors above, and match the oracle byte-for-byte
(and the `.bits` count where the corpus carries one).

Refusals: union tag variant_count+1; untaken if-side must read zeroes.

NegativeControl: set a union tag one above the count in a temp copy; refused. `TestSlot_Cpp2_P08PacketStructsUnionsNegativeControl` performs this control in a
temp copy.

## PUBLIC TEXT

This brief wires the `p08-packet-structs-unions` emission for the clean-room `cpp2` C++20 target:
packet-surface work proven against the shared corpus vectors by a positive
round-trip and the slot's named refusal controls. The four files named in PATHS
are the Go emitter hook, the C++20 runtime header, the Go slot test, and the
compiler carries-registration. Nothing is hardcoded from a fixture byte; every
oracle byte is read from the shared corpus.

## REPORT

This brief is one of 36 rendered into docs/briefs/cpp2/. Its DONE-WHEN is the
slot test command above, which must exit 0. The files this brief governs are
the four named in PATHS.
