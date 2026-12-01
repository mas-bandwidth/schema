tier: pro
PATHS: internal/codegen/gdscript/slot_t08-table-unbounded-lists.go, internal/codegen/gdscript/runtime/slot_t08-table-unbounded-lists.gd, internal/codegen/gdscript/slot_t08-table-unbounded-lists_test.go, compiler/carries_gdscript_t08-table-unbounded-lists.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_t08-table-unbounded-lists_test.go: TestSlot_GDScript_T08TableUnboundedLists and TestSlot_GDScript_T08TableUnboundedListsNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_T08TableUnboundedLists(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=t08-table-unbounded-lists surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (t08-table-unbounded-lists: table unbounded lists).
- Spec: docs/SPEC-TABLES.md §3 lists.
- Count-then-elements; count bounded by declared limit before allocation.
- Hostile counts refuse, never allocate toward them.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_t08-table-unbounded-lists.go`: `slotT08TableUnboundedLists() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_t08-table-unbounded-lists.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
  3. `compiler/carries_gdscript_t08-table-unbounded-lists.go`: lift the compiler carry gate for this construct under `//go:build schema_leg_gdscript`.
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_t08-table-unbounded-lists_test.go`:
  - Positive round-trip (`TestSlot_GDScript_T08TableUnboundedLists` — decode -> verify fields -> re-encode byte-identical): tables/lists, tables/widelist.
  - Refusal cases (`TestSlot_GDScript_T08TableUnboundedLists`): count limit+1;count exceeding remaining bytes.
  - NegativeControl (`TestSlot_GDScript_T08TableUnboundedListsNegativeControl`): Write count limit+1 in temp copy; refused without allocating. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
