tier: pro
PATHS: internal/codegen/gdscript/slot_t02-table-floats.go, internal/codegen/gdscript/runtime/slot_t02-table-floats.gd, internal/codegen/gdscript/slot_t02-table-floats_test.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_t02-table-floats_test.go: TestSlot_GDScript_T02TableFloats and TestSlot_GDScript_T02TableFloatsNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_T02TableFloats(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=t02-table-floats surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (t02-table-floats: table floats).
- Spec: docs/SPEC-TABLES.md §3 floats, §4; PORTING.md float row.
- Table float encoding with the non-finite rule: NaN, signalling NaN, each infinity refused; -0/subnormals bit-exact.
- Defaults initialize storage. Elision is per the §22.2 table: a plain float whose bit pattern equals its default is elided (-0 against a +0 default rides, bit pattern as held); a compressed float elides when its value equals the default (-0 counts as +0 there).
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_t02-table-floats.go`: `slotT02TableFloats() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_t02-table-floats.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_t02-table-floats_test.go`:
  - Positive round-trip (`TestSlot_GDScript_T02TableFloats` — decode -> verify fields -> re-encode byte-identical): tables/scalars float instances; conformance float report rows.
  - Refusal cases (`TestSlot_GDScript_T02TableFloats`): NaN payload bits;infinity bits.
  - NegativeControl (`TestSlot_GDScript_T02TableFloatsNegativeControl`): Write NaN bits into a float field copy; refused as non-finite. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
