tier: pro
PATHS: internal/codegen/goose2/slot_p05-int128-fixed.go, internal/codegen/goose2/runtime/slot_p05-int128-fixed.goose, internal/codegen/goose2/slot_p05-int128-fixed_test.go, compiler/carries_goose2_p05-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=p05-int128-fixed surface=packet wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_p05-int128-fixed.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_p05-int128-fixed.goose`, the test
`internal/codegen/goose2/slot_p05-int128-fixed_test.go`, and the carries registration
`compiler/carries_goose2_p05-int128-fixed.go`. The foundation already carries `bool` and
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
by `docs/SPEC.md` §4.3 and `docs/PACKET-WIRE-ALGORITHM.md` §2.4, §3.3 (int128/fixed).

- `uint128` bare: two 64-bit values, low first. Bare `int128` / ranged `uint128` do not compile.
- `int128` ranged via PUT_RANGED over 128 bits; bytes equal int64 where the range fits 64 bits.
- `fixed(I,F)`: offset = raw-(min<<F) in bitlen(max-min)+F bits, groups from the bottom; min==max costs ZERO bits.
- Reader refuses offset above the raw span; raw=(min<<F)+offset; exact round trip, never clamped.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `p05-int128-fixed` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_p05-int128-fixed.go`: emit `uint128`/`int128`/`fixed(I,F)` fields
- **Runtime** — `internal/codegen/goose2/runtime/slot_p05-int128-fixed.goose`: carry 128-bit groups (low first) and fixed-point offset/span math
- **Carries** — `compiler/carries_goose2_p05-int128-fixed.go`: stays empty — the packet surface has no compiler carry gate
- **Corpus vectors** — `examples128/Ludicrous.schema`; `testdata/wire/ludicrous_state.bin/.bits`; §6.4 `fixed.txt`/`int128.txt`/`uint128.txt`
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — fixed offset above the raw span; truncation mid 128-bit group
- **NegativeControl** — `TestSlot_Goose2_P05Int128FixedNegativeControl`: raise a fixed offset one above the span in a temp copy; the read must refuse
- **Test** — `internal/codegen/goose2/slot_p05-int128-fixed_test.go` exposes `TestSlot_Goose2_P05Int128Fixed`
  and `TestSlot_Goose2_P05Int128FixedNegativeControl`; both must be green under the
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
