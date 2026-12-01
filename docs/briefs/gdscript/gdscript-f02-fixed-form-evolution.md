tier: pro
PATHS: internal/codegen/gdscript/slot_f02-fixed-form-evolution.go, internal/codegen/gdscript/runtime/slot_f02-fixed-form-evolution.gd, internal/codegen/gdscript/slot_f02-fixed-form-evolution_test.go, compiler/carries_gdscript_f02-fixed-form-evolution.go
NEEDS: gdscript-f01-fixed-form-core
TEST: internal/codegen/gdscript/slot_f02-fixed-form-evolution_test.go: TestSlot_GDScript_F02FixedFormEvolution and TestSlot_GDScript_F02FixedFormEvolutionNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=f02-fixed-form-evolution surface=fixed wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (f02-fixed-form-evolution: fixed form evolution).
- Spec: docs/FIXED-FORM-ALGORITHM.md evolution.
- Reads layouts recorded in the lineage lock, including retired ones, under writer-range rules.
- Invented layouts refuse. NEEDS: zig-f01-fixed-form-core.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_f02-fixed-form-evolution.go`: `slotF02FixedFormEvolution() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_f02-fixed-form-evolution.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
  3. `compiler/carries_gdscript_f02-fixed-form-evolution.go`: lift the compiler carry gate for this construct under `//go:build schema_leg_gdscript`.
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_f02-fixed-form-evolution_test.go`:
  - Positive round-trip (`TestSlot_GDScript_F02FixedFormEvolution` — decode -> verify fields -> re-encode byte-identical): internal/fixedvector evolution vectors; retired-layout cases.
  - Refusal cases (`TestSlot_GDScript_F02FixedFormEvolution`): layout absent from lock;retired layout past writer range.
  - NegativeControl (`TestSlot_GDScript_F02FixedFormEvolutionNegativeControl`): Present an unrecorded layout id in temp copy; refused. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
