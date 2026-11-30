tier: pro
PATHS: internal/codegen/goose2/slot_p03-ranged-int.go, internal/codegen/goose2/runtime/slot_p03-ranged-int.goose, internal/codegen/goose2/slot_p03-ranged-int_test.go, compiler/carries_goose2_p03-ranged-int.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P03RangedInt(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P03RangedInt(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=p03-ranged-int surface=packet wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_p03-ranged-int.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_p03-ranged-int.goose`, the test
`internal/codegen/goose2/slot_p03-ranged-int_test.go`, and the carries registration
`compiler/carries_goose2_p03-ranged-int.go`. The foundation already carries `bool` and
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
by `docs/SPEC.md` §4.3 and `docs/PACKET-WIRE-ALGORITHM.md` §2.1, §2.4 (PUT_RANGED), §3.2 (GET_RANGED).

- bits_required = 0 iff min==max, else bitlen(max-min), in the range's own width.
- Write offset = unsigned(value)-unsigned(min) via PUT_GROUPS32, low group first.
- Read refuses iff offset > unsigned(max)-unsigned(min); reject, never clamp.
- Unsigned domain end to end (ranges crossing zero, spans > 2^31). Degenerate range: zero bits, a failed stream still refuses.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `p03-ranged-int` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_p03-ranged-int.go`: emit ranged integer fields via PUT_RANGED/PUT_GROUPS32 on write and GET_RANGED on read
- **Runtime** — `internal/codegen/goose2/runtime/slot_p03-ranged-int.goose`: carry PUT_RANGED/GET_RANGED with offset-bounds refusal and degenerate zero-bit ranges
- **Carries** — `compiler/carries_goose2_p03-ranged-int.go`: stays empty — the packet surface has no compiler carry gate
- **Corpus vectors** — `testdata/wire/bench_ints.bin/.bits`; `examples/Types.schema`; `examples/Degenerate.schema`
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — all-ones offset above the span; ranged count outside [Min,N]
- **NegativeControl** — `TestSlot_Goose2_P03RangedIntNegativeControl`: set every bit of a small ranged field (offset above the span) in a temp copy; the read must refuse
- **Test** — `internal/codegen/goose2/slot_p03-ranged-int_test.go` exposes `TestSlot_Goose2_P03RangedInt`
  and `TestSlot_Goose2_P03RangedIntNegativeControl`; both must be green under the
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
