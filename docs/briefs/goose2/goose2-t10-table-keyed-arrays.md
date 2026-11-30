tier: pro
PATHS: internal/codegen/goose2/slot_t10-table-keyed-arrays.go, internal/codegen/goose2/runtime/slot_t10-table-keyed-arrays.goose, internal/codegen/goose2/slot_t10-table-keyed-arrays_test.go, compiler/carries_goose2_t10-table-keyed-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=t10-table-keyed-arrays surface=table wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_t10-table-keyed-arrays.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_t10-table-keyed-arrays.goose`, the test
`internal/codegen/goose2/slot_t10-table-keyed-arrays_test.go`, and the carries registration
`compiler/carries_goose2_t10-table-keyed-arrays.go`. The foundation already carries `bool` and
bare `uint8..uint64` packet wire and Form-1 (variable-form) table framing, so
this card is standalone. The Goose language reference is `docs/lang/goose/`
(`goose_spec.md`, `stdlib.md`, `packages.md`, `testing.md`); read it before
writing any Goose. Work only in the clean-room schema workspace; list the
edited files in PATHS.

## THE STANDARD

Work only from the specification, never from an existing port. The port
plan is `docs/PORT-GOOSE2.md`; the Goose language reference is
`docs/lang/goose/` (`goose_spec.md`, `stdlib.md`, `packages.md`,
`testing.md`) — read it before writing any Goose. This slot is governed
by `docs/SPEC-TABLES.md` §3.2 (enum-keyed arrays on the wire: slots by name).

- Kind 16. N is the number of slots present. Each present slot is a triple: key reference (the variant's fnv1a64 name hash), L, then L bytes of element.
- Placed by that key. Wire order is not compared to the reader's enum ordinal. An unknown key is skipped by its L. A slot the writer did not send keeps its default.
- A repeated key refuses the load (wire_damaged). A key reference of 0 refuses the load (wire_damaged). Kind 14 read as kind 16, or the reverse, is kind_mismatch.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `t10-table-keyed-arrays` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_t10-table-keyed-arrays.go`: emit enum-keyed array (`[E]T`) fields as kind 16 slots
- **Runtime** — `internal/codegen/goose2/runtime/slot_t10-table-keyed-arrays.goose`: carry the key-hash placement, the by-L unknown-key skip, and the repeated-key/key-0/kind-mismatch refusals
- **Carries** — `compiler/carries_goose2_t10-table-keyed-arrays.go`: register the construct with `registerCarried("goose2", ...)` only if it is one of the §2 carry rules; otherwise leave it empty
- **Corpus vectors** — `tables/maps`, `tables/stream`
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — key reference 0; repeated key; kind 14 where kind 16 is declared
- **NegativeControl** — `TestSlot_Goose2_T10TableKeyedArraysNegativeControl`: duplicate a key in a temp copy where refused; the read refuses
- **Test** — `internal/codegen/goose2/slot_t10-table-keyed-arrays_test.go` exposes `TestSlot_Goose2_T10TableKeyedArrays`
  and `TestSlot_Goose2_T10TableKeyedArraysNegativeControl`; both must be green under the
  DONE-WHEN command.

## PUBLIC TEXT

Technical description only: the wire contract this slot implements, the Goose
surface it emits, and the oracle it proves against. Publish no change request;
never rewrite history already shared.

## REPORT

Report the slot's result: the DONE-WHEN test run (green, including the
NegativeControl), the files created in PATHS, and the corpus oracles the test
proved against. Never hardcode fixture bytes — the test reads the fixtures
from the workspace and compares the emitted codec's output against them.
