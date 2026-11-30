tier: pro
PATHS: internal/codegen/zig/slot_t06-table-by-value-pointers.go, internal/codegen/zig/runtime/slot_t06-table-by-value-pointers.zig, internal/codegen/zig/slot_t06-table-by-value-pointers_test.go
NEEDS: none
TEST: internal/codegen/zig/slot_t06-table-by-value-pointers_test.go: TestSlot_Zig_T06TableByValuePointers and TestSlot_Zig_T06TableByValuePointersNegativeControl fail at base and pass at head under zig's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_zig -v -count=1 -run "^TestSlot_Zig_T06TableByValuePointers(|NegativeControl)$" ./internal/codegen/zig/'

TAGS: lang=zig slot=t06-table-by-value-pointers surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/zig. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t06-table-by-value-pointers: table by value pointers).
- Spec: docs/SPEC-TABLES.md §3 pointers.
- References name id-table slots, never invented byte offsets.
- Dangling or wrong-kind references refuse; target decoded at its table position.
- Hooks to fill in:
  1. `internal/codegen/zig/slot_t06-table-by-value-pointers.go`: `emitTableByValuePointers(u *ir.Unit) error` — emit this construct for the generated Zig surface.
  2. `internal/codegen/zig/runtime/slot_t06-table-by-value-pointers.zig`: the pre-wired entry point (`pub fn run` for zig, `run_t06` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/zig/runtime.
- Shared corpus vectors to execute via `zigrun` (zig test) in `slot_t06-table-by-value-pointers_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): tables/pointers.
  - Refusal cases:
  - reference past id table end
  - wrong-kind reference
  - NegativeControl (`TestSlot_Zig_T06TableByValuePointersNegativeControl`): Point a reference past the id table in temp copy; refused. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
