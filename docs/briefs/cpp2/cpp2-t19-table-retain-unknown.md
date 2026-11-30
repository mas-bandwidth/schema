tier: pro
PATHS: internal/codegen/cpp2/slot_t19-table-retain-unknown.go, internal/codegen/cpp2/runtime/slot_t19-table-retain-unknown.hpp, internal/codegen/cpp2/slot_t19-table-retain-unknown_test.go, compiler/carries_cpp2_t19-table-retain-unknown.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/cpp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/cpp2/'
TAGS: lang=cpp2 slot=t19-table-retain-unknown surface=table wave=secondary

# t19-table-retain-unknown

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

Exact sections: docs/SPEC-TABLES.md retain-unknown; conformance retain rows.

- Unknown content retained byte-exact for rewrite where the case says retain; LoadReport states retained/retain_lost honestly.
- Refused second read leaves the first value alone (before/after saves are the oracle).

## THE TASK

Fill the four files named in PATHS:

- `internal/codegen/cpp2/slot_t19-table-retain-unknown.go` — the Go emitter fragment, registered
  via `registerSlot("t19-table-retain-unknown", ...)` in the cpp2 slot registry.
- `internal/codegen/cpp2/runtime/slot_t19-table-retain-unknown.hpp` — the C++20 runtime header,
  header-only, compiling standalone under `c++ -std=c++20 -O1 -Wall -Werror`.
- `internal/codegen/cpp2/slot_t19-table-retain-unknown_test.go` — the Go slot test:
  `TestSlot_Cpp2_T19TableRetainUnknown` (the positive proof) and
  `TestSlot_Cpp2_T19TableRetainUnknownNegativeControl` (the named refusal control).
- `compiler/carries_cpp2_t19-table-retain-unknown.go` — the slot's construct registration via
  `registerCarried`, so the central construct gate answers for the constructs
  this slot covers.

Corpus vectors: testdata/conformance/tables retain/, retain-refusal/*.before.bin/.after.bin, retain-refusal-owed.txt.

Positive round-trip: emit a legal value through the slot's construct, compile
the emitted C++20 against the runtime under `c++ -std=c++20 -O1 -Wall -Werror`,
run it against the corpus vectors above, and match the oracle byte-for-byte
(and the `.bits` count where the corpus carries one).

Refusals: refused second read moves retained bytes; unknown bytes dropped on rewrite.

NegativeControl: apply retain-refusal and diff the save against .after.bin. `TestSlot_Cpp2_T19TableRetainUnknownNegativeControl` performs this control in a
temp copy.

## PUBLIC TEXT

This brief wires the `t19-table-retain-unknown` emission for the clean-room `cpp2` C++20 target:
table-surface work proven against the shared corpus vectors by a positive
round-trip and the slot's named refusal controls. The four files named in PATHS
are the Go emitter hook, the C++20 runtime header, the Go slot test, and the
compiler carries-registration. Nothing is hardcoded from a fixture byte; every
oracle byte is read from the shared corpus.

## REPORT

This brief is one of 36 rendered into docs/briefs/cpp2/. Its DONE-WHEN is the
slot test command above, which must exit 0. The files this brief governs are
the four named in PATHS.
