tier: pro
PATHS: internal/codegen/goose2/slot_t02-table-floats.go, internal/codegen/goose2/runtime/slot_t02-table-floats.goose, internal/codegen/goose2/slot_t02-table-floats_test.go, compiler/carries_goose2_t02-table-floats.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_T02TableFloats(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_T02TableFloats(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=t02-table-floats surface=table wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_t02-table-floats.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_t02-table-floats.goose`, the test
`internal/codegen/goose2/slot_t02-table-floats_test.go`, and the carries registration
`compiler/carries_goose2_t02-table-floats.go`. The foundation already carries `bool` and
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
by `docs/SPEC-TABLES.md` §3 (floats), §4, §22.2 (the elision table) and `docs/PORTING.md` (the float row).

- Table float encoding with the non-finite rule: NaN, signalling NaN, each infinity refused; -0/subnormals bit-exact.
- Defaults initialize storage. Elision is per the §22.2 table: a plain float whose bit pattern equals its default is elided (-0 against a +0 default rides, bit pattern as held); a compressed float elides when its value equals the default (-0 counts as +0 there).
- A non-optional table field holding its declared default DOES elide on the Form-1 wire (the §22.2 elision table), so do not write it; present values ride in full.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `t02-table-floats` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_t02-table-floats.go`: emit table float fields (plain and compressed) with the non-finite rule and the §22.2 elision decision
- **Runtime** — `internal/codegen/goose2/runtime/slot_t02-table-floats.goose`: carry the float bit-pattern elision compare, the compressed value compare, and the non-finite refusal
- **Carries** — `compiler/carries_goose2_t02-table-floats.go`: register the float construct with `registerCarried("goose2", ...)` only if it is one of the §2 carry rules; otherwise leave it empty
- **Corpus vectors** — `tables/scalars` float instances; conformance float report rows
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — NaN payload bits; infinity bits
- **NegativeControl** — `TestSlot_Goose2_T02TableFloatsNegativeControl`: write NaN bits into a float field copy; refused as non-finite
- **Test** — `internal/codegen/goose2/slot_t02-table-floats_test.go` exposes `TestSlot_Goose2_T02TableFloats`
  and `TestSlot_Goose2_T02TableFloatsNegativeControl`; both must be green under the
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
