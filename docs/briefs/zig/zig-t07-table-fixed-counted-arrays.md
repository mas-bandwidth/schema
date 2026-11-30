tier: pro
PATHS: internal/codegen/zig/slot_t07-table-fixed-counted-arrays.go, internal/codegen/zig/runtime/slot_t07-table-fixed-counted-arrays.zig, internal/codegen/zig/slot_t07-table-fixed-counted-arrays_test.go
NEEDS: none
TEST: internal/codegen/zig/slot_t07-table-fixed-counted-arrays_test.go: TestSlot_Zig_T07TableFixedCountedArrays and TestSlot_Zig_T07TableFixedCountedArraysNegativeControl fail at base and pass at head under zig's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_zig -v -count=1 -run "^TestSlot_Zig_T07TableFixedCountedArrays(|NegativeControl)$" ./internal/codegen/zig/'

TAGS: lang=zig slot=t07-table-fixed-counted-arrays surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/zig. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files.

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t07-table-fixed-counted-arrays: table fixed counted arrays).
- Spec: docs/SPEC-TABLES.md and testdata/conformance/tables/FORMAT.md — implement this slot's construct on the packet/table/fixed wire exactly as the spec states it, with every refusal the spec names.
- Hooks to fill in:
  1. `internal/codegen/zig/slot_t07-table-fixed-counted-arrays.go`: `emitTableFixedCountedArrays(u *ir.Unit) error` — emit this construct for the generated Zig surface.
  2. `internal/codegen/zig/runtime/slot_t07-table-fixed-counted-arrays.zig`: the pre-wired `run` entry — implement the runtime surface for this construct over the foundation packet runtime.
- Shared corpus vectors to execute via `zigrun` (zig test) in `slot_t07-table-fixed-counted-arrays_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): the corpus instances for this construct under examples/, examples128/, tables/, testdata/golden/ and testdata/conformance/ as the spec for this slot names them.
  - Refusal cases: truncated wire, out-of-range counts/lengths/offsets, and this construct's named refusals.
  - NegativeControl (`TestSlot_Zig_T07TableFixedCountedArraysNegativeControl`): plant one concrete mutation in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
