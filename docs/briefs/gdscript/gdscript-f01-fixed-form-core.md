tier: pro
PATHS: internal/codegen/gdscript/slot_f01-fixed-form-core.go, internal/codegen/gdscript/runtime/slot_f01-fixed-form-core.gd, internal/codegen/gdscript/slot_f01-fixed-form-core_test.go, compiler/carries_gdscript_f01-fixed-form-core.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_f01-fixed-form-core_test.go: TestSlot_GDScript_F01FixedFormCore and TestSlot_GDScript_F01FixedFormCoreNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=f01-fixed-form-core surface=fixed wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (f01-fixed-form-core: fixed form core).
- Spec: docs/FIXED-FORM-ALGORITHM.md form-3 core; internal/fixedvector.
- Fixed layout: fields at settled offsets in layout order through the fixed frame skeleton.
- Layout identity from the unit's lock/lineage, never from wire bytes; unheld layouts refuse.
- This slot is the base the other fixed slots NEED.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_f01-fixed-form-core.go`: `slotF01FixedFormCore() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_f01-fixed-form-core.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
  3. `compiler/carries_gdscript_f01-fixed-form-core.go`: lift the compiler carry gate for this construct under `//go:build schema_leg_gdscript`.
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_f01-fixed-form-core_test.go`:
  - Positive round-trip (`TestSlot_GDScript_F01FixedFormCore` — decode -> verify fields -> re-encode byte-identical): internal/fixedvector vectors; tables/block fixed instances.
  - Refusal cases (`TestSlot_GDScript_F01FixedFormCore`): layout identity not in lock;frame truncated one byte.
  - NegativeControl (`TestSlot_GDScript_F01FixedFormCoreNegativeControl`): Truncate a fixed frame in temp copy; refused, never zero-filled. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
