tier: pro
PATHS: internal/codegen/odin/slot_t14-table-unions-any-arm.go, internal/codegen/odin/runtime/slot_t14-table-unions-any-arm.odin, internal/codegen/odin/slot_t14-table-unions-any-arm_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_t14-table-unions-any-arm_test.go: TestSlot_Odin_T14TableUnionsAnyArm and TestSlot_Odin_T14TableUnionsAnyArmNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=t14-table-unions-any-arm surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t14-table-unions-any-arm: table unions any arm).
- Spec: docs/SPEC-TABLES.md §3 unions (any arm).
- Any-arm payloads decoded by their own rules at the table position.
- Unknown arms follow the case's report class (unknown retained vs refused), never a guess.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_t14-table-unions-any-arm.go`: `emitTableUnionsAnyArm(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_t14-table-unions-any-arm.odin`: the pre-wired entry point (`pub fn run` for zig, `run_t14` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_t14-table-unions-any-arm_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): tables/arms; conformance union report rows.
  - Refusal cases:
  - unknown tag where report says refused
  - wrong arm body under kept tag
  - NegativeControl (`TestSlot_Odin_T14TableUnionsAnyArmNegativeControl`): Swap another arm's body under a kept tag; must not accept as the named arm. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
