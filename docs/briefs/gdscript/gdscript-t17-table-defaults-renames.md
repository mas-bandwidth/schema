tier: pro
PATHS: internal/codegen/gdscript/slot_t17-table-defaults-renames.go, internal/codegen/gdscript/runtime/slot_t17-table-defaults-renames.gd, internal/codegen/gdscript/slot_t17-table-defaults-renames_test.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_t17-table-defaults-renames_test.go: TestSlot_GDScript_T17TableDefaultsRenames and TestSlot_GDScript_T17TableDefaultsRenamesNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=t17-table-defaults-renames surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (t17-table-defaults-renames: table defaults renames).
- Spec: docs/SPEC-TABLES.md defaults/renames; packet-defaults corpus.
- Defaults initialize storage. A field is elided exactly per the §22.2 elision table (equal to its default, empty body, absent optional, null pointer, zero count, None union, as the row for its kind states); anything written rides in full, and present values win over defaults.
- Renames read under current name with the spec's lineage.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_t17-table-defaults-renames.go`: `slotT17TableDefaultsRenames() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_t17-table-defaults-renames.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_t17-table-defaults-renames_test.go`:
  - Positive round-trip (`TestSlot_GDScript_T17TableDefaultsRenames` — decode -> verify fields -> re-encode byte-identical): testdata/conformance/tables packet-defaults (sample-defaults, sample-empty, sample-short, zero-count, batch-defaults).
  - Refusal cases (`TestSlot_GDScript_T17TableDefaultsRenames`): present field zeroed must shift later decodes (no elision);renamed field at old position.
  - NegativeControl (`TestSlot_GDScript_T17TableDefaultsRenamesNegativeControl`): Corrupt one present field's kind byte in a temp copy; the verdict becomes a refusal and no later field decodes at a shifted offset. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
