tier: pro
PATHS: internal/codegen/goose2/slot_t17-table-defaults-renames.go, internal/codegen/goose2/runtime/slot_t17-table-defaults-renames.goose, internal/codegen/goose2/slot_t17-table-defaults-renames_test.go, compiler/carries_goose2_t17-table-defaults-renames.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=t17-table-defaults-renames surface=table wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_t17-table-defaults-renames.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_t17-table-defaults-renames.goose`, the test
`internal/codegen/goose2/slot_t17-table-defaults-renames_test.go`, and the carries registration
`compiler/carries_goose2_t17-table-defaults-renames.go`. The foundation already carries `bool` and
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
by `docs/SPEC-TABLES.md` (defaults/renames), §22.2 (the elision table), and the packet-defaults corpus.

- Defaults initialize storage. A field is elided exactly per the §22.2 elision table (equal to its default, empty body, absent optional, null pointer, zero count, None union, as the row for its kind states); anything written rides in full, and present values win over defaults.
- A non-optional table field holding its declared default DOES elide on the Form-1 wire (the §22.2 elision table), so do not write it; present values ride in full.
- Renames read under the current name with the spec's lineage.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `t17-table-defaults-renames` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_t17-table-defaults-renames.go`: emit default initialization, the §22.2 elision decision, and renamed-field reading under the current name
- **Runtime** — `internal/codegen/goose2/runtime/slot_t17-table-defaults-renames.goose`: carry the elision-table decision and the rename lineage
- **Carries** — `compiler/carries_goose2_t17-table-defaults-renames.go`: register the construct with `registerCarried("goose2", ...)` only if it is one of the §2 carry rules; otherwise leave it empty
- **Corpus vectors** — `testdata/conformance/tables` packet-defaults (`sample-defaults`, `sample-empty`, `sample-short`, `zero-count`, `batch-defaults`)
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — a present field zeroed must shift later decodes (no elision); a renamed field at the old position
- **NegativeControl** — `TestSlot_Goose2_T17TableDefaultsRenamesNegativeControl`: corrupt one present field's kind byte in a temp copy; the verdict becomes a refusal and no later field decodes at a shifted offset
- **Test** — `internal/codegen/goose2/slot_t17-table-defaults-renames_test.go` exposes `TestSlot_Goose2_T17TableDefaultsRenames`
  and `TestSlot_Goose2_T17TableDefaultsRenamesNegativeControl`; both must be green under the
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
