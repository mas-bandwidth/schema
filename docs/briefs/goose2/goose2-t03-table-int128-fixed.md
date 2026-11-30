tier: pro
PATHS: internal/codegen/goose2/slot_t03-table-int128-fixed.go, internal/codegen/goose2/runtime/slot_t03-table-int128-fixed.goose, internal/codegen/goose2/slot_t03-table-int128-fixed_test.go, compiler/carries_goose2_t03-table-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_T03TableInt128Fixed(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_T03TableInt128Fixed(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=t03-table-int128-fixed surface=table wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_t03-table-int128-fixed.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_t03-table-int128-fixed.goose`, the test
`internal/codegen/goose2/slot_t03-table-int128-fixed_test.go`, and the carries registration
`compiler/carries_goose2_t03-table-int128-fixed.go`. The foundation already carries `bool` and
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
by `docs/SPEC-TABLES.md` §3 (int128/fixed).

- Table 128-bit and scaled encodings with the never-clamp rule.
- The evolution verdict follows the §4 report class for the case.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `t03-table-int128-fixed` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_t03-table-int128-fixed.go`: emit table 128-bit and fixed-point fields with the never-clamp rule
- **Runtime** — `internal/codegen/goose2/runtime/slot_t03-table-int128-fixed.goose`: carry 128-bit loads/stores and fixed-point offset/span checks
- **Carries** — `compiler/carries_goose2_t03-table-int128-fixed.go`: register the construct with `registerCarried("goose2", ...)` only if it is one of the §2 carry rules; otherwise leave it empty
- **Corpus vectors** — `tables/scalars`; `examples128/Ludicrous.schema` instances
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — fixed offset above the span; truncated 128-bit field
- **NegativeControl** — `TestSlot_Goose2_T03TableInt128FixedNegativeControl`: raise a table fixed offset above the span in a temp copy; the read must refuse
- **Test** — `internal/codegen/goose2/slot_t03-table-int128-fixed_test.go` exposes `TestSlot_Goose2_T03TableInt128Fixed`
  and `TestSlot_Goose2_T03TableInt128FixedNegativeControl`; both must be green under the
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
