tier: pro
PATHS: internal/codegen/zig/slot_t12-table-optionals.go, internal/codegen/zig/runtime/slot_t12-table-optionals.zig, internal/codegen/zig/slot_t12-table-optionals_test.go
NEEDS: none
TEST: internal/codegen/zig/slot_t12-table-optionals_test.go: TestSlot_Zig_T12TableOptionals and TestSlot_Zig_T12TableOptionalsNegativeControl fail at base and pass at head under zig's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_zig -v -count=1 -run "^TestSlot_Zig_T12TableOptionals(|NegativeControl)$" ./internal/codegen/zig/'

TAGS: lang=zig slot=t12-table-optionals surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/zig. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t12-table-optionals: table optionals).
- Spec: docs/SPEC-TABLES.md §3 optionals.
- Presence marker, payload only when present; absent = zero form unless a default is declared.
- Present with truncated payload refuses.
- Hooks to fill in:
  1. `internal/codegen/zig/slot_t12-table-optionals.go`: `emitTableOptionals(u *ir.Unit) error` — emit this construct for the generated Zig surface.
  2. `internal/codegen/zig/runtime/slot_t12-table-optionals.zig`: the pre-wired entry point (`pub fn run` for zig, `run_t12` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/zig/runtime.
- Shared corpus vectors to execute via `zigrun` (zig test) in `slot_t12-table-optionals_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): tables/pointers optional instances.
  - Refusal cases:
  - presence set + truncated payload
  - invalid presence encoding
  - NegativeControl (`TestSlot_Zig_T12TableOptionalsNegativeControl`): Set presence and truncate payload in temp copy; refused. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
