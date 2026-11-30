tier: pro
PATHS: internal/codegen/goose2/slot_p07-packet-arrays.go, internal/codegen/goose2/runtime/slot_p07-packet-arrays.goose, internal/codegen/goose2/slot_p07-packet-arrays_test.go, compiler/carries_goose2_p07-packet-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=p07-packet-arrays surface=packet wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_p07-packet-arrays.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_p07-packet-arrays.goose`, the test
`internal/codegen/goose2/slot_p07-packet-arrays_test.go`, and the carries registration
`compiler/carries_goose2_p07-packet-arrays.go`. The foundation already carries `bool` and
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
by `docs/SPEC.md` §4.6 and `docs/PACKET-WIRE-ALGORITHM.md` §2.3, §3.3.

- `[N]T`: N elements back to back, no count.
- `[Min..N]T`/`[..N]T`: count as PUT_RANGED over [Min,N], then that many elements; count bounded before iteration in every build.
- Elements past the used count are not rewritten. Bulk [N]uint8 only at a proven byte boundary, else per-byte loop.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `p07-packet-arrays` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_p07-packet-arrays.go`: emit `[N]T` and `[Min..N]T`/`[..N]T` packet arrays
- **Runtime** — `internal/codegen/goose2/runtime/slot_p07-packet-arrays.goose`: carry count-bounded element loops and the per-byte bulk rule
- **Carries** — `compiler/carries_goose2_p07-packet-arrays.go`: stays empty — the packet surface has no compiler carry gate
- **Corpus vectors** — `examples/Wire.schema` counted [1..8]; `testdata/wire/probearray.bin/.bits`; `bench_ints.bin`
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — count below Min and above N; array truncated mid-element
- **NegativeControl** — `TestSlot_Goose2_P07PacketArraysNegativeControl`: set a counted count to N+1 in a temp copy; refuse before iterating
- **Test** — `internal/codegen/goose2/slot_p07-packet-arrays_test.go` exposes `TestSlot_Goose2_P07PacketArrays`
  and `TestSlot_Goose2_P07PacketArraysNegativeControl`; both must be green under the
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
