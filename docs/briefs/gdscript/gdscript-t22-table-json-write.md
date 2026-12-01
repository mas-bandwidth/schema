tier: pro
PATHS: internal/codegen/gdscript/slot_t22-table-json-write.go, internal/codegen/gdscript/runtime/slot_t22-table-json-write.gd, internal/codegen/gdscript/slot_t22-table-json-write_test.go, compiler/carries_gdscript_t22-table-json-write.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_t22-table-json-write_test.go: TestSlot_GDScript_T22TableJSONWrite and TestSlot_GDScript_T22TableJSONWriteNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_T22TableJSONWrite(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=t22-table-json-write surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (t22-table-json-write: table json write).
- Spec: docs/SPEC-TABLES.md §16 JSON write.
- Canonical §16 text: member order, number spelling, escaping byte-exact vs pinned json/ files.
- Unrepresentable values refuse (InvalidValue), never approximate.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_t22-table-json-write.go`: `slotT22TableJSONWrite() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_t22-table-json-write.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
  3. `compiler/carries_gdscript_t22-table-json-write.go`: lift the compiler carry gate for this construct under `//go:build schema_leg_gdscript`.
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_t22-table-json-write_test.go`:
  - Positive round-trip (`TestSlot_GDScript_T22TableJSONWrite` — decode -> verify fields -> re-encode byte-identical): testdata/conformance/tables json/<instance>.json (write byte-compare).
  - Refusal cases (`TestSlot_GDScript_T22TableJSONWrite`): one-byte text difference;non-finite float on write.
  - NegativeControl (`TestSlot_GDScript_T22TableJSONWriteNegativeControl`): Change one field and require the written text to differ (writer is live), then byte-compare a clean write. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
