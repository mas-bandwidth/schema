tier: pro
PATHS: internal/codegen/goose2/slot_p02-int-bits.go, internal/codegen/goose2/runtime/slot_p02-int-bits.goose, internal/codegen/goose2/slot_p02-int-bits_test.go, compiler/carries_goose2_p02-int-bits.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P02IntBits(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P02IntBits(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=p02-int-bits surface=packet wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_p02-int-bits.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_p02-int-bits.goose`, the test
`internal/codegen/goose2/slot_p02-int-bits_test.go`, and the carries registration
`compiler/carries_goose2_p02-int-bits.go`. The foundation already carries `bool` and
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
by `docs/SPEC.md` §4.3, §4.6 and `docs/PACKET-WIRE-ALGORITHM.md` §1.1, §1.4, §2.4.

- `bits(N)`: PUT_VALUE(value, N), N in [1,64]; wider than 32 splits low-32 first.
- bare `intN`/`uintN`: exactly N raw bits; signed casts to the same-width unsigned first (sign-extension corrupts).
- `bool`: one bit. Exhaustion mid-field refuses (bits_read+n <= 8*num_bytes checked first).
- PUT_BITS/GET_BITS width is [1,32]; degenerate widths emit no call.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `p02-int-bits` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_p02-int-bits.go`: emit `bits(N)`, bare `intN`/`uintN`, and `bool` packet fields with the low-32-first split for wide quantities
- **Runtime** — `internal/codegen/goose2/runtime/slot_p02-int-bits.goose`: carry PUT_BITS/GET_BITS over [1,32] and PUT_VALUE/GET_VALUE over [1,64], with the exhaustion check
- **Carries** — `compiler/carries_goose2_p02-int-bits.go`: stays empty — the packet surface has no compiler carry gate
- **Corpus vectors** — `examples/Wire.schema` (bits 9/33/64); `testdata/wire/probebits.bin/.bits`; `bench_bits.bin/.bits`
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — truncated final byte; write value not fitting the declared width
- **NegativeControl** — `TestSlot_Goose2_P02IntBitsNegativeControl`: truncate `probebits` by one byte in a temp copy; reads past the end must refuse
- **Test** — `internal/codegen/goose2/slot_p02-int-bits_test.go` exposes `TestSlot_Goose2_P02IntBits`
  and `TestSlot_Goose2_P02IntBitsNegativeControl`; both must be green under the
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
