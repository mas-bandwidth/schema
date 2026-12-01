tier: pro
PATHS: internal/codegen/gdscript/slot_t11-table-maps.go, internal/codegen/gdscript/runtime/slot_t11-table-maps.gd, internal/codegen/gdscript/slot_t11-table-maps_test.go, compiler/carries_gdscript_t11-table-maps.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_t11-table-maps_test.go: TestSlot_GDScript_T11TableMaps and TestSlot_GDScript_T11TableMapsNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_T11TableMaps(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=t11-table-maps surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (t11-table-maps: table maps).
- Spec: docs/SPEC-TABLES.md §2.8 maps (wire in §3).
- Count then key/value pairs; count bounded before iteration.
- Repeated keys are damage (duplicate retired): refuse, never last-wins.
- Success fully initializes the map; refusal leaves output unspecified.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_t11-table-maps.go`: `slotT11TableMaps() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_t11-table-maps.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
  3. `compiler/carries_gdscript_t11-table-maps.go`: lift the compiler carry gate for this construct under `//go:build schema_leg_gdscript`.
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_t11-table-maps_test.go`:
  - Positive round-trip (`TestSlot_GDScript_T11TableMaps` — decode -> verify fields -> re-encode byte-identical): tables/maps; MANIFEST map instances + report rows.
  - Refusal cases (`TestSlot_GDScript_T11TableMaps`): repeated map key;count above bound.
  - NegativeControl (`TestSlot_GDScript_T11TableMapsNegativeControl`): Duplicate a map key in temp copy; refused. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
