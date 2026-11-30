tier: pro
PATHS: internal/codegen/zig/slot_t10-table-keyed-arrays.go, internal/codegen/zig/runtime/slot_t10-table-keyed-arrays.zig, internal/codegen/zig/slot_t10-table-keyed-arrays_test.go
NEEDS: none
TEST: internal/codegen/zig/slot_t10-table-keyed-arrays_test.go: TestSlot_Zig_T10TableKeyedArrays and TestSlot_Zig_T10TableKeyedArraysNegativeControl fail at base and pass at head under zig's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_zig -v -count=1 -run "^TestSlot_Zig_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/zig/'

TAGS: lang=zig slot=t10-table-keyed-arrays surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/zig. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t10-table-keyed-arrays: table keyed arrays).
- Spec: docs/SPEC-TABLES.md §3 keyed arrays.
- Key+element pairs in declared order; keys are ranged values.
- Duplicate handling exactly as spec states, never silent overwrite unless stated.
- Hooks to fill in:
  1. `internal/codegen/zig/slot_t10-table-keyed-arrays.go`: `emitTableKeyedArrays(u *ir.Unit) error` — emit this construct for the generated Zig surface.
  2. `internal/codegen/zig/runtime/slot_t10-table-keyed-arrays.zig`: the pre-wired entry point (`pub fn run` for zig, `run_t10` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/zig/runtime.
- Shared corpus vectors to execute via `zigrun` (zig test) in `slot_t10-table-keyed-arrays_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): tables/maps, tables/stream.
  - Refusal cases:
  - key above range
  - duplicate key where refused
  - NegativeControl (`TestSlot_Zig_T10TableKeyedArraysNegativeControl`): Duplicate a key in temp copy where refused; read refuses. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
