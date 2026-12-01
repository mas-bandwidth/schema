tier: pro
PATHS: internal/codegen/gdscript/slot_t14-table-unions-any-arm.go, internal/codegen/gdscript/runtime/slot_t14-table-unions-any-arm.gd, internal/codegen/gdscript/slot_t14-table-unions-any-arm_test.go, compiler/carries_gdscript_t14-table-unions-any-arm.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_t14-table-unions-any-arm_test.go: TestSlot_GDScript_T14TableUnionsAnyArm and TestSlot_GDScript_T14TableUnionsAnyArmNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=t14-table-unions-any-arm surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (t14-table-unions-any-arm: table unions any arm).
- Spec: docs/SPEC-TABLES.md §3 unions (any arm).
- Any-arm payloads decoded by their own rules at the table position.
- Unknown arms follow the case's report class (unknown retained vs refused), never a guess.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_t14-table-unions-any-arm.go`: `slotT14TableUnionsAnyArm() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_t14-table-unions-any-arm.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
  3. `compiler/carries_gdscript_t14-table-unions-any-arm.go`: lift the compiler carry gate for this construct under `//go:build schema_leg_gdscript`.
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_t14-table-unions-any-arm_test.go`:
  - Positive round-trip (`TestSlot_GDScript_T14TableUnionsAnyArm` — decode -> verify fields -> re-encode byte-identical): tables/arms; conformance union report rows.
  - Refusal cases (`TestSlot_GDScript_T14TableUnionsAnyArm`): unknown tag where report says refused;wrong arm body under kept tag.
  - NegativeControl (`TestSlot_GDScript_T14TableUnionsAnyArmNegativeControl`): Swap another arm's body under a kept tag; must not accept as the named arm. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
