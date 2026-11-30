tier: pro
PATHS: internal/codegen/odin/slot_t06-table-by-value-pointers.go, internal/codegen/odin/runtime/slot_t06-table-by-value-pointers.odin, internal/codegen/odin/slot_t06-table-by-value-pointers_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_t06-table-by-value-pointers_test.go: TestSlot_Odin_T06TableByValuePointers and TestSlot_Odin_T06TableByValuePointersNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_T06TableByValuePointers(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=t06-table-by-value-pointers surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files.

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t06-table-by-value-pointers: table by value pointers).
- Spec: docs/SPEC-TABLES.md and testdata/conformance/tables/FORMAT.md — implement this slot's construct on the packet/table/fixed wire exactly as the spec states it, with every refusal the spec names.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_t06-table-by-value-pointers.go`: `emitTableByValuePointers(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_t06-table-by-value-pointers.odin`: the pre-wired `run` entry — implement the runtime surface for this construct over the foundation packet runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_t06-table-by-value-pointers_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): the corpus instances for this construct under examples/, examples128/, tables/, testdata/golden/ and testdata/conformance/ as the spec for this slot names them.
  - Refusal cases: truncated wire, out-of-range counts/lengths/offsets, and this construct's named refusals.
  - NegativeControl (`TestSlot_Odin_T06TableByValuePointersNegativeControl`): plant one concrete mutation in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
