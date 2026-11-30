tier: pro
PATHS: internal/codegen/odin/slot_t09-table-pointer-lists.go, internal/codegen/odin/runtime/slot_t09-table-pointer-lists.odin, internal/codegen/odin/slot_t09-table-pointer-lists_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_t09-table-pointer-lists_test.go: TestSlot_Odin_T09TablePointerLists and TestSlot_Odin_T09TablePointerListsNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_T09TablePointerLists(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=t09-table-pointer-lists surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t09-table-pointer-lists: table pointer lists).
- Spec: docs/SPEC-TABLES.md §3 pointer lists.
- List count rule first, then each reference through the id table.
- One dangling reference refuses the whole read.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_t09-table-pointer-lists.go`: `emitTablePointerLists(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_t09-table-pointer-lists.odin`: the pre-wired entry point (`pub fn run` for zig, `run_t09` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_t09-table-pointer-lists_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): tables/pointers, tables/lists.
  - Refusal cases:
  - second reference dangling
  - count above limit
  - NegativeControl (`TestSlot_Odin_T09TablePointerListsNegativeControl`): Corrupt the second reference in temp copy; whole read refuses. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
