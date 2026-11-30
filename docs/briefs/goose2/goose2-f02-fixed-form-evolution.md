tier: pro
PATHS: internal/codegen/goose2/slot_f02-fixed-form-evolution.go, internal/codegen/goose2/runtime/slot_f02-fixed-form-evolution.goose, internal/codegen/goose2/slot_f02-fixed-form-evolution_test.go, compiler/carries_goose2_f02-fixed-form-evolution.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=f02-fixed-form-evolution surface=fixed wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_f02-fixed-form-evolution.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_f02-fixed-form-evolution.goose`, the test
`internal/codegen/goose2/slot_f02-fixed-form-evolution_test.go`, and the carries registration
`compiler/carries_goose2_f02-fixed-form-evolution.go`. The foundation already carries `bool` and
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
by `docs/FIXED-FORM-ALGORITHM.md` §5 (evolution: the fixed table reads backward, never forward).

- Reads layouts recorded in the lineage lock, including retired ones, under writer-range rules.
- Invented layouts refuse.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `f02-fixed-form-evolution` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_f02-fixed-form-evolution.go`: emit the evolution surface: selecting layouts recorded in the lineage lock, including retired ones, under writer-range rules
- **Runtime** — `internal/codegen/goose2/runtime/slot_f02-fixed-form-evolution.goose`: carry the lineage-locked layout selection and the retired-layout range checks
- **Carries** — `compiler/carries_goose2_f02-fixed-form-evolution.go`: stays empty — the fixed surface has no compiler carry gate
- **Corpus vectors** — `internal/fixedvector` evolution vectors; retired-layout cases
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — layout absent from the lock; retired layout past the writer range
- **NegativeControl** — `TestSlot_Goose2_F02FixedFormEvolutionNegativeControl`: present an unrecorded layout id in a temp copy; the read must refuse
- **Test** — `internal/codegen/goose2/slot_f02-fixed-form-evolution_test.go` exposes `TestSlot_Goose2_F02FixedFormEvolution`
  and `TestSlot_Goose2_F02FixedFormEvolutionNegativeControl`; both must be green under the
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
