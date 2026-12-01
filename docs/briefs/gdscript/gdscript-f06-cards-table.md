tier: pro
PATHS: internal/codegen/gdscript/slot_f06-cards-table.go, internal/codegen/gdscript/runtime/slot_f06-cards-table.gd, internal/codegen/gdscript/slot_f06-cards-table_test.go
NEEDS: gdscript-f01-fixed-form-core, gdscript-t01-table-scalars, gdscript-t06-table-by-value-pointers, gdscript-t07-table-fixed-counted-arrays, gdscript-t15-table-packet-types
TEST: internal/codegen/gdscript/slot_f06-cards-table_test.go: TestSlot_GDScript_F06CardsTable and TestSlot_GDScript_F06CardsTableNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_F06CardsTable(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=f06-cards-table surface=fixed wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (f06-cards-table: cards table).
- Spec: docs/FIXED-FORM-ALGORITHM.md §1–§4 fixed-form core; tables/cards.
- Cards compose the table form for Card.schema; cards testdata is the oracle.
- Order: fixed identity (f01), then the table constructs Card.schema uses. NEEDS: zig-f01-fixed-form-core, zig-t01-table-scalars, zig-t06-table-by-value-pointers, zig-t07-table-fixed-counted-arrays, zig-t15-table-packet-types.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_f06-cards-table.go`: `slotF06CardsTable() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_f06-cards-table.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_f06-cards-table_test.go`:
  - Positive round-trip (`TestSlot_GDScript_F06CardsTable` — decode -> verify fields -> re-encode byte-identical): tables/cards, tables/cards/testdata.
  - Refusal cases (`TestSlot_GDScript_F06CardsTable`): composition order wrong (bytes differ);packet-typed field violating packet refusals.
  - NegativeControl (`TestSlot_GDScript_F06CardsTableNegativeControl`): Flip a byte in cards wire copy; refuse or rewrite-differ, never silently accept. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
