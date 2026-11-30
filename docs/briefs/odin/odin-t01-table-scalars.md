tier: pro
PATHS: internal/codegen/odin/slot_t01-table-scalars.go, internal/codegen/odin/runtime/slot_t01-table-scalars.odin, internal/codegen/odin/slot_t01-table-scalars_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_t01-table-scalars_test.go: TestSlot_Odin_T01TableScalars and TestSlot_Odin_T01TableScalarsNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_T01TableScalars(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=t01-table-scalars surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t01-table-scalars: table scalars).
- Spec: docs/SPEC-TABLES.md §3 table wire, §4 report; FORMAT.md.
- Table fields carry per-field references on the table wire (never the packet layout); follow §3 exactly.
- Read produces the §4 verdict (read/refused); reports.txt rows are the expectation.
- A refused case decodes nothing further; no partial value.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_t01-table-scalars.go`: `emitTableScalars(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_t01-table-scalars.odin`: the pre-wired entry point (`pub fn run` for zig, `run_t01` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_t01-table-scalars_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): tables/scalars; testdata/conformance/tables MANIFEST instance/report rows for scalar units.
  - Refusal cases:
  - wire-refused instance must stay refused
  - accepted where report says refused
  - NegativeControl (`TestSlot_Odin_T01TableScalarsNegativeControl`): Flip one byte of a scalars wire in temp copy; verdict becomes refused, never clamped. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
