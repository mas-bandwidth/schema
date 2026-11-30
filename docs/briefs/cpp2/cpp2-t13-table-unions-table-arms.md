tier: pro
PATHS: internal/codegen/cpp2/slot_t13-table-unions-table-arms.go, internal/codegen/cpp2/runtime/slot_t13-table-unions-table-arms.hpp, internal/codegen/cpp2/slot_t13-table-unions-table-arms_test.go, compiler/carries_cpp2_t13-table-unions-table-arms.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_T13TableUnionsTableArms(|NegativeControl)$" ./internal/codegen/cpp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_T13TableUnionsTableArms(|NegativeControl)$" ./internal/codegen/cpp2/'
TAGS: lang=cpp2 slot=t13-table-unions-table-arms surface=table wave=secondary

# t13-table-unions-table-arms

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

Exact sections: docs/SPEC-TABLES.md §3 (unions, table arms).

- Tag, then only the selected table arm; tag above arm count refuses every build.
- Selected arm built with declared defaults on every selection.

## THE TASK

Fill the four files named in PATHS:

- `internal/codegen/cpp2/slot_t13-table-unions-table-arms.go` — the Go emitter fragment, registered
  via `registerSlot("t13-table-unions-table-arms", ...)` in the cpp2 slot registry.
- `internal/codegen/cpp2/runtime/slot_t13-table-unions-table-arms.hpp` — the C++20 runtime header,
  header-only, compiling standalone under `c++ -std=c++20 -O1 -Wall -Werror`.
- `internal/codegen/cpp2/slot_t13-table-unions-table-arms_test.go` — the Go slot test:
  `TestSlot_Cpp2_T13TableUnionsTableArms` (the positive proof) and
  `TestSlot_Cpp2_T13TableUnionsTableArmsNegativeControl` (the named refusal control).
- `compiler/carries_cpp2_t13-table-unions-table-arms.go` — the slot's construct registration via
  `registerCarried`, so the central construct gate answers for the constructs
  this slot covers.

Corpus vectors: tables/arms; examples/ArmDefaults.schema.

Positive round-trip: emit a legal value through the slot's construct, compile
the emitted C++20 against the runtime under `c++ -std=c++20 -O1 -Wall -Werror`,
run it against the corpus vectors above, and match the oracle byte-for-byte
(and the `.bits` count where the corpus carries one).

Refusals: tag arm_count+1; selected arm truncated.

NegativeControl: set tag to arm_count+1 in a temp copy; refused. `TestSlot_Cpp2_T13TableUnionsTableArmsNegativeControl` performs this control in a
temp copy.

## PUBLIC TEXT

This brief wires the `t13-table-unions-table-arms` emission for the clean-room `cpp2` C++20 target:
table-surface work proven against the shared corpus vectors by a positive
round-trip and the slot's named refusal controls. The four files named in PATHS
are the Go emitter hook, the C++20 runtime header, the Go slot test, and the
compiler carries-registration. Nothing is hardcoded from a fixture byte; every
oracle byte is read from the shared corpus.

## REPORT

This brief is one of 36 rendered into docs/briefs/cpp2/. Its DONE-WHEN is the
slot test command above, which must exit 0. The files this brief governs are
the four named in PATHS.
