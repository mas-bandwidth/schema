tier: pro
PATHS: internal/codegen/odin/slot_t17-table-defaults-renames.go, internal/codegen/odin/runtime/slot_t17-table-defaults-renames.odin, internal/codegen/odin/slot_t17-table-defaults-renames_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_t17-table-defaults-renames_test.go: TestSlot_Odin_T17TableDefaultsRenames and TestSlot_Odin_T17TableDefaultsRenamesNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=t17-table-defaults-renames surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t17-table-defaults-renames: table defaults renames).
- Spec: docs/SPEC-TABLES.md defaults/renames; packet-defaults corpus.
- Defaults initialize storage. A field is elided exactly per the §22.2 elision table (equal to its default, empty body, absent optional, null pointer, zero count, None union, as the row for its kind states); anything written rides in full, and present values win over defaults.
- Renames read under current name with the spec's lineage.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_t17-table-defaults-renames.go`: `emitTableDefaultsRenames(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_t17-table-defaults-renames.odin`: the pre-wired entry point (`run_t17`, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `Run` (odin test) in `slot_t17-table-defaults-renames_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): testdata/conformance/tables packet-defaults (sample-defaults, sample-empty, sample-short, zero-count, batch-defaults).
  - Refusal cases:
  - present field zeroed must shift later decodes (no elision)
  - renamed field at old position
  - NegativeControl (`TestSlot_Odin_T17TableDefaultsRenamesNegativeControl`): Corrupt one present field's kind byte in a temp copy; the verdict becomes a refusal and no later field decodes at a shifted offset. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
