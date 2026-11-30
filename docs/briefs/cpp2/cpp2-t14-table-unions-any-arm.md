tier: pro
PATHS: internal/codegen/cpp2/slot_t14-table-unions-any-arm.go, internal/codegen/cpp2/runtime/slot_t14-table-unions-any-arm.hpp, internal/codegen/cpp2/slot_t14-table-unions-any-arm_test.go, compiler/carries_cpp2_t14-table-unions-any-arm.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/cpp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/cpp2/'
TAGS: lang=cpp2 slot=t14-table-unions-any-arm surface=table wave=secondary

# t14-table-unions-any-arm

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

Exact sections: docs/SPEC-TABLES.md §3 (unions, any arm).

- Any-arm payloads decoded by their own rules at the table position.
- Unknown arms follow the case's report class (unknown retained vs refused), never a guess.

## THE TASK

Fill the four files named in PATHS:

- `internal/codegen/cpp2/slot_t14-table-unions-any-arm.go` — the Go emitter fragment, registered
  via `registerSlot("t14-table-unions-any-arm", ...)` in the cpp2 slot registry.
- `internal/codegen/cpp2/runtime/slot_t14-table-unions-any-arm.hpp` — the C++20 runtime header,
  header-only, compiling standalone under `c++ -std=c++20 -O1 -Wall -Werror`.
- `internal/codegen/cpp2/slot_t14-table-unions-any-arm_test.go` — the Go slot test:
  `TestSlot_Cpp2_T14TableUnionsAnyArm` (the positive proof) and
  `TestSlot_Cpp2_T14TableUnionsAnyArmNegativeControl` (the named refusal control).
- `compiler/carries_cpp2_t14-table-unions-any-arm.go` — the slot's construct registration via
  `registerCarried`, so the central construct gate answers for the constructs
  this slot covers.

Corpus vectors: tables/arms; conformance union report rows.

Positive round-trip: emit a legal value through the slot's construct, compile
the emitted C++20 against the runtime under `c++ -std=c++20 -O1 -Wall -Werror`,
run it against the corpus vectors above, and match the oracle byte-for-byte
(and the `.bits` count where the corpus carries one).

Refusals: unknown tag where report says refused; wrong arm body under kept tag.

NegativeControl: swap another arm's body under a kept tag; must not accept as the named arm. `TestSlot_Cpp2_T14TableUnionsAnyArmNegativeControl` performs this control in a
temp copy.

## PUBLIC TEXT

This brief wires the `t14-table-unions-any-arm` emission for the clean-room `cpp2` C++20 target:
table-surface work proven against the shared corpus vectors by a positive
round-trip and the slot's named refusal controls. The four files named in PATHS
are the Go emitter hook, the C++20 runtime header, the Go slot test, and the
compiler carries-registration. Nothing is hardcoded from a fixture byte; every
oracle byte is read from the shared corpus.

## REPORT

This brief is one of 36 rendered into docs/briefs/cpp2/. Its DONE-WHEN is the
slot test command above, which must exit 0. The files this brief governs are
the four named in PATHS.
