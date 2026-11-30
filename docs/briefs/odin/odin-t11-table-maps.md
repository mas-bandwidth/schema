tier: pro
PATHS: internal/codegen/odin/slot_t11-table-maps.go, internal/codegen/odin/runtime/slot_t11-table-maps.odin, internal/codegen/odin/slot_t11-table-maps_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_t11-table-maps_test.go: TestSlot_Odin_T11TableMaps and TestSlot_Odin_T11TableMapsNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_T11TableMaps(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=t11-table-maps surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t11-table-maps: table maps).
- Spec: docs/SPEC-TABLES.md §2.8 maps (wire in §3).
- Count then key/value pairs; count bounded before iteration.
- Repeated keys are damage (duplicate retired): refuse, never last-wins.
- Success fully initializes the map; refusal leaves output unspecified.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_t11-table-maps.go`: `emitTableMaps(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_t11-table-maps.odin`: the pre-wired entry point (`pub fn run` for zig, `run_t11` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_t11-table-maps_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): tables/maps; MANIFEST map instances + report rows.
  - Refusal cases:
  - repeated map key
  - count above bound
  - NegativeControl (`TestSlot_Odin_T11TableMapsNegativeControl`): Duplicate a map key in temp copy; refused. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
