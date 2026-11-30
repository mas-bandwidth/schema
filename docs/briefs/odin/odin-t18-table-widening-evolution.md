tier: pro
PATHS: internal/codegen/odin/slot_t18-table-widening-evolution.go, internal/codegen/odin/runtime/slot_t18-table-widening-evolution.odin, internal/codegen/odin/slot_t18-table-widening-evolution_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_t18-table-widening-evolution_test.go: TestSlot_Odin_T18TableWideningEvolution and TestSlot_Odin_T18TableWideningEvolutionNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_T18TableWideningEvolution(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=t18-table-widening-evolution surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t18-table-widening-evolution: table widening evolution).
- Spec: docs/SPEC-TABLES.md evolution; §4 LoadReport.
- Widening accepts older layouts and reports widened (unknown/widened/retained/retain_lost).
- Unwidenable layouts refuse with the named report class.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_t18-table-widening-evolution.go`: `emitTableWideningEvolution(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_t18-table-widening-evolution.odin`: the pre-wired entry point (`pub fn run` for zig, `run_t18` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_t18-table-widening-evolution_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): conformance report-values/<case>.json + message-prior cases.
  - Refusal cases:
  - report-refused case accepted
  - widened value != report-values JSON
  - NegativeControl (`TestSlot_Odin_T18TableWideningEvolutionNegativeControl`): Feed a report-refused case; any accepted decode fails. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
