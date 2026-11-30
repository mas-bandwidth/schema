tier: pro
PATHS: internal/codegen/odin/slot_f03-block-form.go, internal/codegen/odin/runtime/slot_f03-block-form.odin, internal/codegen/odin/slot_f03-block-form_test.go
NEEDS: odin-f01-fixed-form-core
TEST: internal/codegen/odin/slot_f03-block-form_test.go: TestSlot_Odin_F03BlockForm and TestSlot_Odin_F03BlockFormNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_F03BlockForm(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=f03-block-form surface=fixed wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (f03-block-form: block form).
- Spec: docs/SPEC-TABLES.md §19 block form; docs/FIXED-FORM-ALGORITHM.md §2 framings.
- Rows in blocks; block/<name>.dump is the canonical row-dump oracle.
- Row pitch/count checks refuse before any row reads. NEEDS: odin-f01-fixed-form-core.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_f03-block-form.go`: `emitBlockForm(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_f03-block-form.odin`: the pre-wired entry point (`pub fn run` for zig, `run_f03` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_f03-block-form_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): tables/block; testdata/conformance/tables block/*.dump.
  - Refusal cases:
  - row count above capacity
  - one byte inside a row
  - NegativeControl (`TestSlot_Odin_F03BlockFormNegativeControl`): Change one byte inside a block row in temp copy; dump comparison goes red. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
