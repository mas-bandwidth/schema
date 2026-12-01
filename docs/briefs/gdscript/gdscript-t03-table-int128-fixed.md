tier: pro
PATHS: internal/codegen/gdscript/slot_t03-table-int128-fixed.go, internal/codegen/gdscript/runtime/slot_t03-table-int128-fixed.gd, internal/codegen/gdscript/slot_t03-table-int128-fixed_test.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_t03-table-int128-fixed_test.go: TestSlot_GDScript_T03TableInt128Fixed and TestSlot_GDScript_T03TableInt128FixedNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_T03TableInt128Fixed(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=t03-table-int128-fixed surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (t03-table-int128-fixed: table int128 fixed).
- Spec: docs/SPEC-TABLES.md §3 int128/fixed.
- Table 128-bit and scaled encodings with the never-clamp rule.
- Evolution verdict follows the §4 report class for the case.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_t03-table-int128-fixed.go`: `slotT03TableInt128Fixed() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_t03-table-int128-fixed.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_t03-table-int128-fixed_test.go`:
  - Positive round-trip (`TestSlot_GDScript_T03TableInt128Fixed` — decode -> verify fields -> re-encode byte-identical): tables/scalars; examples128/Ludicrous.schema instances.
  - Refusal cases (`TestSlot_GDScript_T03TableInt128Fixed`): fixed offset above span;truncated 128-bit field.
  - NegativeControl (`TestSlot_GDScript_T03TableInt128FixedNegativeControl`): Raise a table fixed offset above span in temp copy; refused. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
