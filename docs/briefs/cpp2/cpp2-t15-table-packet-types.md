tier: pro
PATHS: internal/codegen/cpp2/slot_t15-table-packet-types.go, internal/codegen/cpp2/runtime/slot_t15-table-packet-types.hpp, internal/codegen/cpp2/slot_t15-table-packet-types_test.go, compiler/carries_cpp2_t15-table-packet-types.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_T15TablePacketTypes(|NegativeControl)$" ./internal/codegen/cpp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_T15TablePacketTypes(|NegativeControl)$" ./internal/codegen/cpp2/'
TAGS: lang=cpp2 slot=t15-table-packet-types surface=table wave=secondary

# t15-table-packet-types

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

Exact sections: docs/SPEC-TABLES.md §3 (packet-typed fields); docs/PACKET-WIRE-ALGORITHM.md inside.

- Embedded packet value is bit-packed LSB-first with packet refusals unchanged.
- Following table fields resume at the table position after the packet value, never a guessed boundary.

## THE TASK

Fill the four files named in PATHS:

- `internal/codegen/cpp2/slot_t15-table-packet-types.go` — the Go emitter fragment, registered
  via `registerSlot("t15-table-packet-types", ...)` in the cpp2 slot registry.
- `internal/codegen/cpp2/runtime/slot_t15-table-packet-types.hpp` — the C++20 runtime header,
  header-only, compiling standalone under `c++ -std=c++20 -O1 -Wall -Werror`.
- `internal/codegen/cpp2/slot_t15-table-packet-types_test.go` — the Go slot test:
  `TestSlot_Cpp2_T15TablePacketTypes` (the positive proof) and
  `TestSlot_Cpp2_T15TablePacketTypesNegativeControl` (the named refusal control).
- `compiler/carries_cpp2_t15-table-packet-types.go` — the slot's construct registration via
  `registerCarried`, so the central construct gate answers for the constructs
  this slot covers.

Corpus vectors: tables/messages; testdata/wire goldens of the embedded type.

Positive round-trip: emit a legal value through the slot's construct, compile
the emitted C++20 against the runtime under `c++ -std=c++20 -O1 -Wall -Werror`,
run it against the corpus vectors above, and match the oracle byte-for-byte
(and the `.bits` count where the corpus carries one).

Refusals: NaN inside embedded packet; packet truncated mid-value.

NegativeControl: flip a float to NaN inside the embedded packet copy; table read refuses. `TestSlot_Cpp2_T15TablePacketTypesNegativeControl` performs this control in a
temp copy.

## PUBLIC TEXT

This brief wires the `t15-table-packet-types` emission for the clean-room `cpp2` C++20 target:
table-surface work proven against the shared corpus vectors by a positive
round-trip and the slot's named refusal controls. The four files named in PATHS
are the Go emitter hook, the C++20 runtime header, the Go slot test, and the
compiler carries-registration. Nothing is hardcoded from a fixture byte; every
oracle byte is read from the shared corpus.

## REPORT

This brief is one of 36 rendered into docs/briefs/cpp2/. Its DONE-WHEN is the
slot test command above, which must exit 0. The files this brief governs are
the four named in PATHS.
