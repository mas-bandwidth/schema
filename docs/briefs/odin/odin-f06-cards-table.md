tier: pro
PATHS: internal/codegen/odin/slot_f06-cards-table.go, internal/codegen/odin/runtime/slot_f06-cards-table.odin, internal/codegen/odin/slot_f06-cards-table_test.go
NEEDS: odin-f01-fixed-form-core, odin-t01-table-scalars, odin-t06-table-by-value-pointers, odin-t07-table-fixed-counted-arrays, odin-t15-table-packet-types
TEST: internal/codegen/odin/slot_f06-cards-table_test.go: TestSlot_Odin_F06CardsTable and TestSlot_Odin_F06CardsTableNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_F06CardsTable(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=f06-cards-table surface=fixed wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (f06-cards-table: cards table).
- Spec: docs/FIXED-FORM-ALGORITHM.md §1–§4 fixed-form core; tables/cards.
- Cards compose the table form for Card.schema; cards testdata is the oracle.
- Order: fixed identity (f01), then the table constructs Card.schema uses. NEEDS: odin-f01-fixed-form-core, odin-t01-table-scalars, odin-t06-table-by-value-pointers, odin-t07-table-fixed-counted-arrays, odin-t15-table-packet-types.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_f06-cards-table.go`: `emitCardsTable(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_f06-cards-table.odin`: the pre-wired entry point (`pub fn run` for zig, `run_f06` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_f06-cards-table_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): tables/cards, tables/cards/testdata.
  - Refusal cases:
  - composition order wrong (bytes differ)
  - packet-typed field violating packet refusals
  - NegativeControl (`TestSlot_Odin_F06CardsTableNegativeControl`): Flip a byte in cards wire copy; refuse or rewrite-differ, never silently accept. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
