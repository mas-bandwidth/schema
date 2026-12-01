tier: pro
PATHS: internal/codegen/gdscript/slot_t13-table-unions-table-arms.go, internal/codegen/gdscript/runtime/slot_t13-table-unions-table-arms.gd, internal/codegen/gdscript/slot_t13-table-unions-table-arms_test.go, compiler/carries_gdscript_t13-table-unions-table-arms.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_t13-table-unions-table-arms_test.go: TestSlot_GDScript_T13TableUnionsTableArms and TestSlot_GDScript_T13TableUnionsTableArmsNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_T13TableUnionsTableArms(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=t13-table-unions-table-arms surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (t13-table-unions-table-arms: table unions table arms).
- Spec: docs/SPEC-TABLES.md §3 unions (table arms).
- Tag, then only the selected table arm; tag above arm count refuses every build.
- Selected arm built with declared defaults on every selection.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_t13-table-unions-table-arms.go`: `slotT13TableUnionsTableArms() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_t13-table-unions-table-arms.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
  3. `compiler/carries_gdscript_t13-table-unions-table-arms.go`: lift the compiler carry gate for this construct under `//go:build schema_leg_gdscript`.
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_t13-table-unions-table-arms_test.go`:
  - Positive round-trip (`TestSlot_GDScript_T13TableUnionsTableArms` — decode -> verify fields -> re-encode byte-identical): tables/arms; examples/ArmDefaults.schema.
  - Refusal cases (`TestSlot_GDScript_T13TableUnionsTableArms`): tag arm_count+1;selected arm truncated.
  - NegativeControl (`TestSlot_GDScript_T13TableUnionsTableArmsNegativeControl`): Set tag to arm_count+1 in temp copy; refused. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
