tier: pro
PATHS: internal/codegen/goose2/slot_p01-const-enum-flags.go, internal/codegen/goose2/runtime/slot_p01-const-enum-flags.goose, internal/codegen/goose2/slot_p01-const-enum-flags_test.go, compiler/carries_goose2_p01-const-enum-flags.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=p01-const-enum-flags surface=packet wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_p01-const-enum-flags.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_p01-const-enum-flags.goose`, the test
`internal/codegen/goose2/slot_p01-const-enum-flags_test.go`, and the carries registration
`compiler/carries_goose2_p01-const-enum-flags.go`. The foundation already carries `bool` and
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
by `docs/SPEC.md` §4.8, §4.10 and `docs/PACKET-WIRE-ALGORITHM.md` §2.2, §2.4.

- `const(V,N)`: emit `V` in exactly `N` bits; the reader refuses any value != `V`.
- `reserved(N)`: emit 0; the reader refuses any nonzero reserved bit.
- `enum`: PUT_RANGED(ordinal, 0, Max) with Max = variant count (None=0, dense from 1); the reader uses GET_RANGED so every value names a variant.
- `flags`: W raw bits (W = variant count or widened max); every pattern is legal on read; the writer asserts value < 2^W when W<64.
- Field-order items in the bit stream: no ids, no padding unless the schema writes align.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `p01-const-enum-flags` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_p01-const-enum-flags.go`: emit `const(V,N)`, `reserved(N)`, `enum`, and `flags` packet items
- **Runtime** — `internal/codegen/goose2/runtime/slot_p01-const-enum-flags.goose`: carry PUT_RANGED over enum ordinals, raw flag bits, and the const/reserved refusal checks
- **Carries** — `compiler/carries_goose2_p01-const-enum-flags.go`: stays empty — the packet surface has no compiler carry gate
- **Corpus vectors** — `examples/Wire.schema`; `testdata/wire/probe_header.bin/.bits`; `probearray.bin` (Weapon enum); `shipcreate_flags.bin`
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — const mismatch in `probe_header`; nonzero reserved bits; enum ordinal above the variant count in headroom
- **NegativeControl** — `TestSlot_Goose2_P01ConstEnumFlagsNegativeControl`: flip one const bit in a `probe_header` temp copy; the read must refuse
- **Test** — `internal/codegen/goose2/slot_p01-const-enum-flags_test.go` exposes `TestSlot_Goose2_P01ConstEnumFlags`
  and `TestSlot_Goose2_P01ConstEnumFlagsNegativeControl`; both must be green under the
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
