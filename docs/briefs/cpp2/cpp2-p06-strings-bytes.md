tier: pro
PATHS: internal/codegen/cpp2/slot_p06-strings-bytes.go, internal/codegen/cpp2/runtime/slot_p06-strings-bytes.hpp, internal/codegen/cpp2/slot_p06-strings-bytes_test.go, compiler/carries_cpp2_p06-strings-bytes.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/cpp2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_cpp2 -v -count=1 -run "^TestSlot_Cpp2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/cpp2/'
TAGS: lang=cpp2 slot=p06-strings-bytes surface=packet wave=secondary

# p06-strings-bytes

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

Exact sections: docs/SPEC.md §4.3, §5; docs/PACKET-WIRE-ALGORITHM.md §1.3, §2.4, §3.3, §3.6.

- string(N)/bytes(N): PUT_RANGED(length,0,N) then PUT_BYTES with ALIGN inside the primitive; length 0 still aligns.
- Bulk [N]uint8 only at a proven byte boundary; counted arrays never bulk.
- Read: length outside [0,N] refuses; string then interior-0x00 check, then UTF-8 Table 3-7 (overlongs, surrogates, >10FFFF, 0xFE/0xFF refuse). bytes: neither check.
- Tail past used length never rewritten.

## THE TASK

Fill the four files named in PATHS:

- `internal/codegen/cpp2/slot_p06-strings-bytes.go` — the Go emitter fragment, registered
  via `registerSlot("p06-strings-bytes", ...)` in the cpp2 slot registry.
- `internal/codegen/cpp2/runtime/slot_p06-strings-bytes.hpp` — the C++20 runtime header,
  header-only, compiling standalone under `c++ -std=c++20 -O1 -Wall -Werror`.
- `internal/codegen/cpp2/slot_p06-strings-bytes_test.go` — the Go slot test:
  `TestSlot_Cpp2_P06StringsBytes` (the positive proof) and
  `TestSlot_Cpp2_P06StringsBytesNegativeControl` (the named refusal control).
- `compiler/carries_cpp2_p06-strings-bytes.go` — the slot's construct registration via
  `registerCarried`, so the central construct gate answers for the constructs
  this slot covers.

Corpus vectors: examples/Wire.schema; testdata/wire/chat.bin/.bits; §6.4 string.txt (thirteen refusals) + bytes.txt.

Positive round-trip: emit a legal value through the slot's construct, compile
the emitted C++20 against the runtime under `c++ -std=c++20 -O1 -Wall -Werror`,
run it against the corpus vectors above, and match the oracle byte-for-byte
(and the `.bits` count where the corpus carries one).

Refusals: interior 0x00 in used bytes; overlong UTF-8 0xC0 0xAF; length one above N.

NegativeControl: insert 0x00 into used string bytes in a temp copy; refused as interior null. `TestSlot_Cpp2_P06StringsBytesNegativeControl` performs this control in a
temp copy.

## PUBLIC TEXT

This brief wires the `p06-strings-bytes` emission for the clean-room `cpp2` C++20 target:
packet-surface work proven against the shared corpus vectors by a positive
round-trip and the slot's named refusal controls. The four files named in PATHS
are the Go emitter hook, the C++20 runtime header, the Go slot test, and the
compiler carries-registration. Nothing is hardcoded from a fixture byte; every
oracle byte is read from the shared corpus.

## REPORT

This brief is one of 36 rendered into docs/briefs/cpp2/. Its DONE-WHEN is the
slot test command above, which must exit 0. The files this brief governs are
the four named in PATHS.
