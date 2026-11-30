tier: pro
PATHS: internal/codegen/odin/slot_f04-cook-form.go, internal/codegen/odin/runtime/slot_f04-cook-form.odin, internal/codegen/odin/slot_f04-cook-form_test.go
NEEDS: odin-f01-fixed-form-core
TEST: internal/codegen/odin/slot_f04-cook-form_test.go: TestSlot_Odin_F04CookForm and TestSlot_Odin_F04CookFormNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_F04CookForm(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=f04-cook-form surface=fixed wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (f04-cook-form: cook form).
- Spec: docs/SPEC-TABLES.md §7 cook form; docs/FIXED-FORM-ALGORITHM.md §2 framings.
- Cook framing (little-endian SCHMCOOK class) and canonical node dump; cook/<case>.dump is the oracle.
- Cook-write endian files reproduced byte-exactly per order. NEEDS: odin-f01-fixed-form-core.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_f04-cook-form.go`: `emitCookForm(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_f04-cook-form.odin`: the pre-wired entry point (`pub fn run` for zig, `run_f04` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_f04-cook-form_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): conformance cook/<case>.dump, cook-write/<name>.
  - Refusal cases:
  - dump differs by one node
  - endian swap must not match LE file
  - NegativeControl (`TestSlot_Odin_F04CookFormNegativeControl`): Swap two input bytes in temp copy; dump must differ. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
