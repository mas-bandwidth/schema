tier: pro
PATHS: internal/codegen/odin/slot_t20-table-message-form.go, internal/codegen/odin/runtime/slot_t20-table-message-form.odin, internal/codegen/odin/slot_t20-table-message-form_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_t20-table-message-form_test.go: TestSlot_Odin_T20TableMessageForm and TestSlot_Odin_T20TableMessageFormNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_T20TableMessageForm(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=t20-table-message-form surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t20-table-message-form: table message form).
- Spec: docs/SPEC-TABLES.md message form; MANIFEST message rows.
- Message form resaves under its framing; batch shape/verdict per case is the oracle.
- Connection identities follow MANIFEST connection rows.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_t20-table-message-form.go`: `emitTableMessageForm(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_t20-table-message-form.odin`: the pre-wired entry point (`pub fn run` for zig, `run_t20` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_t20-table-message-form_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): testdata/conformance/tables message + message-batch; tables/messages.
  - Refusal cases:
  - refused-verdict batch case
  - resaved bytes differ from pinned resave
  - NegativeControl (`TestSlot_Odin_T20TableMessageFormNegativeControl`): Flip one byte in message wire copy; verdict becomes refused. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
