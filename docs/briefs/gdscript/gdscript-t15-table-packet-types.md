tier: pro
PATHS: internal/codegen/gdscript/slot_t15-table-packet-types.go, internal/codegen/gdscript/runtime/slot_t15-table-packet-types.gd, internal/codegen/gdscript/slot_t15-table-packet-types_test.go, compiler/carries_gdscript_t15-table-packet-types.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_t15-table-packet-types_test.go: TestSlot_GDScript_T15TablePacketTypes and TestSlot_GDScript_T15TablePacketTypesNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_T15TablePacketTypes(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=t15-table-packet-types surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (t15-table-packet-types: table packet types).
- Spec: docs/SPEC-TABLES.md §3 packet-typed fields; PACKET-WIRE-ALGORITHM inside.
- Embedded packet value is bit-packed LSB-first with packet refusals unchanged.
- Following table fields resume at the table position after the packet value, never a guessed boundary.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_t15-table-packet-types.go`: `slotT15TablePacketTypes() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_t15-table-packet-types.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
  3. `compiler/carries_gdscript_t15-table-packet-types.go`: lift the compiler carry gate for this construct under `//go:build schema_leg_gdscript`.
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_t15-table-packet-types_test.go`:
  - Positive round-trip (`TestSlot_GDScript_T15TablePacketTypes` — decode -> verify fields -> re-encode byte-identical): tables/messages; testdata/wire goldens of the embedded type.
  - Refusal cases (`TestSlot_GDScript_T15TablePacketTypes`): NaN inside embedded packet;packet truncated mid-value.
  - NegativeControl (`TestSlot_GDScript_T15TablePacketTypesNegativeControl`): Flip a float to NaN inside the embedded packet copy; table read refuses. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
