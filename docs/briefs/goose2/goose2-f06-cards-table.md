tier: pro
PATHS: internal/codegen/goose2/slot_f06-cards-table.go, internal/codegen/goose2/runtime/slot_f06-cards-table.goose, internal/codegen/goose2/slot_f06-cards-table_test.go, compiler/carries_goose2_f06-cards-table.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_F06CardsTable(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_F06CardsTable(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=f06-cards-table surface=fixed wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_f06-cards-table.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_f06-cards-table.goose`, the test
`internal/codegen/goose2/slot_f06-cards-table_test.go`, and the carries registration
`compiler/carries_goose2_f06-cards-table.go`. The foundation already carries `bool` and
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
by `docs/FIXED-FORM-ALGORITHM.md` §1–§4 (the fixed-form core) and `tables/cards`.

- Cards compose the table form for `Card.schema`; the `cards` testdata is the oracle.
- Order: fixed identity (f01), then the table constructs `Card.schema` uses.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `f06-cards-table` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_f06-cards-table.go`: emit the `Card.schema` table composition, ordering fixed identity (f01) before the table constructs the card uses
- **Runtime** — `internal/codegen/goose2/runtime/slot_f06-cards-table.goose`: carry the `Card.schema` table plan and its packet-typed field refusals
- **Carries** — `compiler/carries_goose2_f06-cards-table.go`: stays empty — the fixed surface has no compiler carry gate
- **Corpus vectors** — `tables/cards`, `tables/cards/testdata`
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — composition order wrong (bytes differ); a packet-typed field violating the packet refusals
- **NegativeControl** — `TestSlot_Goose2_F06CardsTableNegativeControl`: flip a byte in a cards wire copy; the read must refuse or rewrite-differ, never silently accept
- **Test** — `internal/codegen/goose2/slot_f06-cards-table_test.go` exposes `TestSlot_Goose2_F06CardsTable`
  and `TestSlot_Goose2_F06CardsTableNegativeControl`; both must be green under the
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
