tier: pro
PATHS: internal/codegen/odin/slot_t02-table-floats.go, internal/codegen/odin/runtime/slot_t02-table-floats.odin, internal/codegen/odin/slot_t02-table-floats_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_t02-table-floats_test.go: TestSlot_Odin_T02TableFloats and TestSlot_Odin_T02TableFloatsNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_T02TableFloats(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=t02-table-floats surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t02-table-floats: table floats).
- Spec: docs/SPEC-TABLES.md §3 floats, §4; PORTING.md float row.
- Table float encoding with the non-finite rule: NaN, signalling NaN, each infinity refused; -0/subnormals bit-exact.
- Defaults initialize storage. Elision is per the §22.2 table: a plain float whose bit pattern equals its default is elided (-0 against a +0 default rides, bit pattern as held); a compressed float elides when its value equals the default (-0 counts as +0 there).
- Hooks to fill in:
  1. `internal/codegen/odin/slot_t02-table-floats.go`: `emitTableFloats(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_t02-table-floats.odin`: the pre-wired entry point (`run_t02`, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `Run` (odin test) in `slot_t02-table-floats_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): tables/scalars float instances; conformance float report rows.
  - Refusal cases:
  - NaN payload bits
  - infinity bits
  - NegativeControl (`TestSlot_Odin_T02TableFloatsNegativeControl`): Write NaN bits into a float field copy; refused as non-finite. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
