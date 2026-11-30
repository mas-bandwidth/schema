tier: pro
PATHS: internal/codegen/zig/slot_f02-fixed-form-evolution.go, internal/codegen/zig/runtime/slot_f02-fixed-form-evolution.zig, internal/codegen/zig/slot_f02-fixed-form-evolution_test.go
NEEDS: zig-f01-fixed-form-core
TEST: internal/codegen/zig/slot_f02-fixed-form-evolution_test.go: TestSlot_Zig_F02FixedFormEvolution and TestSlot_Zig_F02FixedFormEvolutionNegativeControl fail at base and pass at head under zig's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_zig -v -count=1 -run "^TestSlot_Zig_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/zig/'

TAGS: lang=zig slot=f02-fixed-form-evolution surface=fixed wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/zig. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (f02-fixed-form-evolution: fixed form evolution).
- Spec: docs/FIXED-FORM-ALGORITHM.md evolution.
- Reads layouts recorded in the lineage lock, including retired ones, under writer-range rules.
- Invented layouts refuse. NEEDS: zig-f01-fixed-form-core.
- Hooks to fill in:
  1. `internal/codegen/zig/slot_f02-fixed-form-evolution.go`: `emitFixedFormEvolution(u *ir.Unit) error` — emit this construct for the generated Zig surface.
  2. `internal/codegen/zig/runtime/slot_f02-fixed-form-evolution.zig`: the pre-wired entry point (`pub fn run` for zig, `run_f02` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/zig/runtime.
- Shared corpus vectors to execute via `zigrun` (zig test) in `slot_f02-fixed-form-evolution_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): internal/fixedvector evolution vectors; retired-layout cases.
  - Refusal cases:
  - layout absent from lock
  - retired layout past writer range
  - NegativeControl (`TestSlot_Zig_F02FixedFormEvolutionNegativeControl`): Present an unrecorded layout id in temp copy; refused. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
