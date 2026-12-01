tier: pro
PATHS: internal/codegen/gdscript/slot_t04-table-strings-bytes.go, internal/codegen/gdscript/runtime/slot_t04-table-strings-bytes.gd, internal/codegen/gdscript/slot_t04-table-strings-bytes_test.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_t04-table-strings-bytes_test.go: TestSlot_GDScript_T04TableStringsBytes and TestSlot_GDScript_T04TableStringsBytesNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_T04TableStringsBytes(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=t04-table-strings-bytes surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (t04-table-strings-bytes: table strings bytes).
- Spec: docs/SPEC-TABLES.md §3 strings/bytes.
- String: interior-null then UTF-8 over used bytes only. Bytes: neither check.
- Length outside bound refuses before payload.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_t04-table-strings-bytes.go`: `slotT04TableStringsBytes() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_t04-table-strings-bytes.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_t04-table-strings-bytes_test.go`:
  - Positive round-trip (`TestSlot_GDScript_T04TableStringsBytes` — decode -> verify fields -> re-encode byte-identical): tables/stream, tables/blobs instances.
  - Refusal cases (`TestSlot_GDScript_T04TableStringsBytes`): interior 0x00;overlong UTF-8.
  - NegativeControl (`TestSlot_GDScript_T04TableStringsBytesNegativeControl`): Insert 0x00 into used string bytes; refused. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
