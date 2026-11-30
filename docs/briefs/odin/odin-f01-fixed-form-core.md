tier: pro
PATHS: internal/codegen/odin/slot_f01-fixed-form-core.go, internal/codegen/odin/runtime/slot_f01-fixed-form-core.odin, internal/codegen/odin/slot_f01-fixed-form-core_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_f01-fixed-form-core_test.go: TestSlot_Odin_F01FixedFormCore and TestSlot_Odin_F01FixedFormCoreNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=f01-fixed-form-core surface=fixed wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (f01-fixed-form-core: fixed form core).
- Spec: docs/FIXED-FORM-ALGORITHM.md form-3 core; internal/fixedvector.
- Fixed layout: fields at settled offsets in layout order through the fixed frame skeleton.
- Layout identity from the unit's lock/lineage, never from wire bytes; unheld layouts refuse.
- This slot is the base the other fixed slots NEED.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_f01-fixed-form-core.go`: `emitFixedFormCore(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_f01-fixed-form-core.odin`: the pre-wired entry point (`pub fn run` for zig, `run_f01` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_f01-fixed-form-core_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): internal/fixedvector vectors; tables/block fixed instances.
  - Refusal cases:
  - layout identity not in lock
  - frame truncated one byte
  - NegativeControl (`TestSlot_Odin_F01FixedFormCoreNegativeControl`): Truncate a fixed frame in temp copy; refused, never zero-filled. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
