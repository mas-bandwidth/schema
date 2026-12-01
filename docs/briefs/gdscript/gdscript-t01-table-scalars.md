tier: pro
PATHS: internal/codegen/gdscript/slot_t01-table-scalars.go, internal/codegen/gdscript/runtime/slot_t01-table-scalars.gd, internal/codegen/gdscript/slot_t01-table-scalars_test.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_t01-table-scalars_test.go: TestSlot_GDScript_T01TableScalars and TestSlot_GDScript_T01TableScalarsNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_T01TableScalars(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=t01-table-scalars surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (t01-table-scalars: table scalars).
- Spec: docs/SPEC-TABLES.md §3 table wire, §4 report; FORMAT.md.
- Table fields carry per-field references on the table wire (never the packet layout); follow §3 exactly.
- Read produces the §4 verdict (read/refused); reports.txt rows are the expectation.
- A refused case decodes nothing further; no partial value.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_t01-table-scalars.go`: `slotT01TableScalars() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_t01-table-scalars.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_t01-table-scalars_test.go`:
  - Positive round-trip (`TestSlot_GDScript_T01TableScalars` — decode -> verify fields -> re-encode byte-identical): tables/scalars; testdata/conformance/tables MANIFEST instance/report rows for scalar units.
  - Refusal cases (`TestSlot_GDScript_T01TableScalars`): wire-refused instance must stay refused;accepted where report says refused.
  - NegativeControl (`TestSlot_GDScript_T01TableScalarsNegativeControl`): Flip one byte of a scalars wire in temp copy; verdict becomes refused, never clamped. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
