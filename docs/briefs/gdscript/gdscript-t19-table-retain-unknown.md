tier: pro
PATHS: internal/codegen/gdscript/slot_t19-table-retain-unknown.go, internal/codegen/gdscript/runtime/slot_t19-table-retain-unknown.gd, internal/codegen/gdscript/slot_t19-table-retain-unknown_test.go, compiler/carries_gdscript_t19-table-retain-unknown.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_t19-table-retain-unknown_test.go: TestSlot_GDScript_T19TableRetainUnknown and TestSlot_GDScript_T19TableRetainUnknownNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=t19-table-retain-unknown surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (t19-table-retain-unknown: table retain unknown).
- Spec: docs/SPEC-TABLES.md retain-unknown; conformance retain rows.
- Unknown content retained byte-exact for rewrite where the case says retain; LoadReport states retained/retain_lost honestly.
- Refused second read leaves the first value alone (before/after saves are the oracle).
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_t19-table-retain-unknown.go`: `slotT19TableRetainUnknown() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_t19-table-retain-unknown.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
  3. `compiler/carries_gdscript_t19-table-retain-unknown.go`: lift the compiler carry gate for this construct under `//go:build schema_leg_gdscript`.
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_t19-table-retain-unknown_test.go`:
  - Positive round-trip (`TestSlot_GDScript_T19TableRetainUnknown` — decode -> verify fields -> re-encode byte-identical): testdata/conformance/tables retain/, retain-refusal/*.before.bin/.after.bin, retain-refusal-owed.txt.
  - Refusal cases (`TestSlot_GDScript_T19TableRetainUnknown`): refused second read moves retained bytes;unknown bytes dropped on rewrite.
  - NegativeControl (`TestSlot_GDScript_T19TableRetainUnknownNegativeControl`): Apply retain-refusal and diff the save against .after.bin. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
