tier: pro
PATHS: internal/codegen/gdscript/slot_f05-reflection-descriptors.go, internal/codegen/gdscript/runtime/slot_f05-reflection-descriptors.gd, internal/codegen/gdscript/slot_f05-reflection-descriptors_test.go, compiler/carries_gdscript_f05-reflection-descriptors.go
NEEDS: gdscript-f01-fixed-form-core
TEST: internal/codegen/gdscript/slot_f05-reflection-descriptors_test.go: TestSlot_GDScript_F05ReflectionDescriptors and TestSlot_GDScript_F05ReflectionDescriptorsNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_F05ReflectionDescriptors(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=f05-reflection-descriptors surface=fixed wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (f05-reflection-descriptors: reflection descriptors).
- Spec: docs/SPEC-TABLES.md §8 reflection/descriptors.
- Descriptors (name, kind, offset, range) must agree with generated code exactly.
- Unknown constructs refuse by name, never skip. NEEDS: zig-f01-fixed-form-core.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_f05-reflection-descriptors.go`: `slotF05ReflectionDescriptors() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_f05-reflection-descriptors.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
  3. `compiler/carries_gdscript_f05-reflection-descriptors.go`: lift the compiler carry gate for this construct under `//go:build schema_leg_gdscript`.
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_f05-reflection-descriptors_test.go`:
  - Positive round-trip (`TestSlot_GDScript_F05ReflectionDescriptors` — decode -> verify fields -> re-encode byte-identical): tables/cards descriptor cases; compiler descriptor goldens.
  - Refusal cases (`TestSlot_GDScript_F05ReflectionDescriptors`): descriptor offset vs code position;unknown construct named.
  - NegativeControl (`TestSlot_GDScript_F05ReflectionDescriptorsNegativeControl`): Shift one descriptor offset in temp copy; comparison goes red. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
