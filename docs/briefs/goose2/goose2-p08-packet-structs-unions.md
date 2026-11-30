tier: pro
PATHS: internal/codegen/goose2/slot_p08-packet-structs-unions.go, internal/codegen/goose2/runtime/slot_p08-packet-structs-unions.goose, internal/codegen/goose2/slot_p08-packet-structs-unions_test.go, compiler/carries_goose2_p08-packet-structs-unions.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=p08-packet-structs-unions surface=packet wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_p08-packet-structs-unions.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_p08-packet-structs-unions.goose`, the test
`internal/codegen/goose2/slot_p08-packet-structs-unions_test.go`, and the carries registration
`compiler/carries_goose2_p08-packet-structs-unions.go`. The foundation already carries `bool` and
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
by `docs/SPEC.md` §4.8 and `docs/PACKET-WIRE-ALGORITHM.md` §2.2 (if/else), §2.6 (union write), §3.1, §3.5 (union read).

- Nested type reads/writes happen in place at the current bit offset.
- if/else: a branch costs no bits; the reader reads the taken side and ZEROES the other recursively.
- Union: tag via PUT_RANGED in bits_required(0, variant_count) (None=0), then only the selected arm; a void arm is the tag alone; an empty union is zero bits.
- Read: tag above the count refuses; the selected arm is constructed with declared defaults on EVERY selection; unselected arms are not rewritten.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `p08-packet-structs-unions` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_p08-packet-structs-unions.go`: emit nested packet types, `if`/`else` branches, and unions
- **Runtime** — `internal/codegen/goose2/runtime/slot_p08-packet-structs-unions.goose`: carry recursive zeroing of the untaken if-side and union tag selection
- **Carries** — `compiler/carries_goose2_p08-packet-structs-unions.go`: stays empty — the packet surface has no compiler carry gate
- **Corpus vectors** — `examples/Wire.schema`; `testdata/wire/probecollider.bin`; `examples/ArmDefaults.schema` (byte 0x51); rigidbody at-rest/moving if-present
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — union tag variant_count+1; the untaken if-side must read zeroes
- **NegativeControl** — `TestSlot_Goose2_P08PacketStructsUnionsNegativeControl`: set a union tag one above the count in a temp copy; the read must refuse
- **Test** — `internal/codegen/goose2/slot_p08-packet-structs-unions_test.go` exposes `TestSlot_Goose2_P08PacketStructsUnions`
  and `TestSlot_Goose2_P08PacketStructsUnionsNegativeControl`; both must be green under the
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
