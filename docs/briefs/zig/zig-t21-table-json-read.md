tier: pro
PATHS: internal/codegen/zig/slot_t21-table-json-read.go, internal/codegen/zig/runtime/slot_t21-table-json-read.zig, internal/codegen/zig/slot_t21-table-json-read_test.go
NEEDS: none
TEST: internal/codegen/zig/slot_t21-table-json-read_test.go: TestSlot_Zig_T21TableJsonRead and TestSlot_Zig_T21TableJsonReadNegativeControl fail at base and pass at head under zig's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_zig -v -count=1 -run "^TestSlot_Zig_T21TableJsonRead(|NegativeControl)$" ./internal/codegen/zig/'

TAGS: lang=zig slot=t21-table-json-read surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/zig. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t21-table-json-read: table json read).
- Spec: docs/SPEC-TABLES.md §16 JSON read.
- Member names match fields; number/text rules per §16; json-hostile verdicts are law.
- Repeated members are damage where stated; unknown members per spec, never guessed.
- Hooks to fill in:
  1. `internal/codegen/zig/slot_t21-table-json-read.go`: `emitTableJsonRead(u *ir.Unit) error` — emit this construct for the generated Zig surface.
  2. `internal/codegen/zig/runtime/slot_t21-table-json-read.zig`: the pre-wired entry point (`pub fn run` for zig, `run_t21` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/zig/runtime.
- Shared corpus vectors to execute via `zigrun` (zig test) in `slot_t21-table-json-read_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): testdata/conformance/tables json/<instance>.json, json-hostile/<case>/ + verdicts.
  - Refusal cases:
  - hostile case with refused verdict
  - repeated member where refused
  - NegativeControl (`TestSlot_Zig_T21TableJsonReadNegativeControl`): Duplicate a member in temp JSON where refused; read refuses. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
