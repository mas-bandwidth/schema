tier: pro
PATHS: internal/codegen/odin/slot_t07-table-fixed-counted-arrays.go, internal/codegen/odin/runtime/slot_t07-table-fixed-counted-arrays.odin, internal/codegen/odin/slot_t07-table-fixed-counted-arrays_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_t07-table-fixed-counted-arrays_test.go: TestSlot_Odin_T07TableFixedCountedArrays and TestSlot_Odin_T07TableFixedCountedArraysNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_T07TableFixedCountedArrays(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=t07-table-fixed-counted-arrays surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t07-table-fixed-counted-arrays: table fixed counted arrays).
- Spec: docs/SPEC-TABLES.md §3 arrays.
- Fixed arrays: no count. Counted arrays: count bounded before iteration.
- Tail past used count keeps prior storage.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_t07-table-fixed-counted-arrays.go`: `emitTableFixedCountedArrays(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_t07-table-fixed-counted-arrays.odin`: the pre-wired entry point (`pub fn run` for zig, `run_t07` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_t07-table-fixed-counted-arrays_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): tables/lists, tables/stream.
  - Refusal cases:
  - count max+1
  - fixed array truncated one element
  - NegativeControl (`TestSlot_Odin_T07TableFixedCountedArraysNegativeControl`): Set count to max+1 in temp copy; refused before iterating. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
