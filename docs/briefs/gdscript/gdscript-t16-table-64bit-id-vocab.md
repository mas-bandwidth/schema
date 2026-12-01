tier: pro
PATHS: internal/codegen/gdscript/slot_t16-table-64bit-id-vocab.go, internal/codegen/gdscript/runtime/slot_t16-table-64bit-id-vocab.gd, internal/codegen/gdscript/slot_t16-table-64bit-id-vocab_test.go, compiler/carries_gdscript_t16-table-64bit-id-vocab.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_t16-table-64bit-id-vocab_test.go: TestSlot_GDScript_T16Table64BitIDVocab and TestSlot_GDScript_T16Table64BitIDVocabNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_T16Table64BitIDVocab(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=t16-table-64bit-id-vocab surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (t16-table-64bit-id-vocab: table 64bit id vocab).
- Spec: docs/SPEC-TABLES.md §3 64-bit id vocabulary.
- Ids are full 64-bit vocabulary values resolved only via the id table.
- Never truncate ids to 32 bits anywhere.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_t16-table-64bit-id-vocab.go`: `slotT16Table64BitIDVocab() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_t16-table-64bit-id-vocab.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
  3. `compiler/carries_gdscript_t16-table-64bit-id-vocab.go`: lift the compiler carry gate for this construct under `//go:build schema_leg_gdscript`.
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_t16-table-64bit-id-vocab_test.go`:
  - Positive round-trip (`TestSlot_GDScript_T16Table64BitIDVocab` — decode -> verify fields -> re-encode byte-identical): tables/vocab, tables/vocab9.
  - Refusal cases (`TestSlot_GDScript_T16Table64BitIDVocab`): id past vocabulary end;id colliding only in low 32 bits.
  - NegativeControl (`TestSlot_GDScript_T16Table64BitIDVocabNegativeControl`): Use a nonexistent id sharing a valid low half; refused. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
