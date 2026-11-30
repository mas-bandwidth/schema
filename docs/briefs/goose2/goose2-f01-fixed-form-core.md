tier: pro
PATHS: internal/codegen/goose2/slot_f01-fixed-form-core.go, internal/codegen/goose2/runtime/slot_f01-fixed-form-core.goose, internal/codegen/goose2/slot_f01-fixed-form-core_test.go, compiler/carries_goose2_f01-fixed-form-core.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=f01-fixed-form-core surface=fixed wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_f01-fixed-form-core.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_f01-fixed-form-core.goose`, the test
`internal/codegen/goose2/slot_f01-fixed-form-core_test.go`, and the carries registration
`compiler/carries_goose2_f01-fixed-form-core.go`. The foundation already carries `bool` and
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
by `docs/FIXED-FORM-ALGORITHM.md` §1–§4 (the layout, the file and the framings, the record and the writer, the reader's ONE path), with the form-3 core and `internal/fixedvector` as the reference corpus.

- Fixed layout: fields sit at settled offsets in layout order through the fixed frame skeleton.
- Layout identity comes from the unit's lock/lineage, never from wire bytes; unheld layouts refuse.
- This slot is the base the other fixed slots build on.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `f01-fixed-form-core` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_f01-fixed-form-core.go`: emit the fixed-form (form 3) core: the pre-order layout walk, the framing (form byte, seven reserved zero bytes, the layout hash, the layout length, the record of hash + root body), and the record store
- **Runtime** — `internal/codegen/goose2/runtime/slot_f01-fixed-form-core.goose`: carry the fixed-form plan ops and the identity-plan reader run (prefill, run, scatter, bounds pass), refusing by name
- **Carries** — `compiler/carries_goose2_f01-fixed-form-core.go`: stays empty — the fixed surface has no compiler carry gate
- **Corpus vectors** — `internal/fixedvector` vectors; `tables/block` fixed instances
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — layout identity not in the lock; frame truncated by one byte
- **NegativeControl** — `TestSlot_Goose2_F01FixedFormCoreNegativeControl`: truncate a fixed frame in a temp copy; the read must refuse and never zero-fill
- **Test** — `internal/codegen/goose2/slot_f01-fixed-form-core_test.go` exposes `TestSlot_Goose2_F01FixedFormCore`
  and `TestSlot_Goose2_F01FixedFormCoreNegativeControl`; both must be green under the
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
