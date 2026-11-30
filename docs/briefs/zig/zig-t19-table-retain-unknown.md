tier: pro
PATHS: internal/codegen/zig/slot_t19-table-retain-unknown.go, internal/codegen/zig/runtime/slot_t19-table-retain-unknown.zig, internal/codegen/zig/slot_t19-table-retain-unknown_test.go
NEEDS: none
TEST: internal/codegen/zig/slot_t19-table-retain-unknown_test.go: TestSlot_Zig_T19TableRetainUnknown and TestSlot_Zig_T19TableRetainUnknownNegativeControl fail at base and pass at head under zig's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_zig -v -count=1 -run "^TestSlot_Zig_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/zig/'

TAGS: lang=zig slot=t19-table-retain-unknown surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/zig. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t19-table-retain-unknown: table retain unknown).
- Spec: docs/SPEC-TABLES.md retain-unknown; conformance retain rows.
- Unknown content retained byte-exact for rewrite where the case says retain; LoadReport states retained/retain_lost honestly.
- Refused second read leaves the first value alone (before/after saves are the oracle).
- Hooks to fill in:
  1. `internal/codegen/zig/slot_t19-table-retain-unknown.go`: `emitTableRetainUnknown(u *ir.Unit) error` — emit this construct for the generated Zig surface.
  2. `internal/codegen/zig/runtime/slot_t19-table-retain-unknown.zig`: the pre-wired entry point (`pub fn run` for zig, `run_t19` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/zig/runtime.
- Shared corpus vectors to execute via `zigrun` (zig test) in `slot_t19-table-retain-unknown_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): testdata/conformance/tables retain/, retain-refusal/*.before.bin/.after.bin, retain-refusal-owed.txt.
  - Refusal cases:
  - refused second read moves retained bytes
  - unknown bytes dropped on rewrite
  - NegativeControl (`TestSlot_Zig_T19TableRetainUnknownNegativeControl`): Apply retain-refusal and diff the save against .after.bin. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
