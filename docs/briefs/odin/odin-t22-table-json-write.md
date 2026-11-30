tier: pro
PATHS: internal/codegen/odin/slot_t22-table-json-write.go, internal/codegen/odin/runtime/slot_t22-table-json-write.odin, internal/codegen/odin/slot_t22-table-json-write_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_t22-table-json-write_test.go: TestSlot_Odin_T22TableJsonWrite and TestSlot_Odin_T22TableJsonWriteNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_T22TableJsonWrite(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=t22-table-json-write surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t22-table-json-write: table json write).
- Spec: docs/SPEC-TABLES.md §16 JSON write.
- Canonical §16 text: member order, number spelling, escaping byte-exact vs pinned json/ files.
- Unrepresentable values refuse (InvalidValue), never approximate.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_t22-table-json-write.go`: `emitTableJsonWrite(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_t22-table-json-write.odin`: the pre-wired entry point (`pub fn run` for zig, `run_t22` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_t22-table-json-write_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): testdata/conformance/tables json/<instance>.json (write byte-compare).
  - Refusal cases:
  - one-byte text difference
  - non-finite float on write
  - NegativeControl (`TestSlot_Odin_T22TableJsonWriteNegativeControl`): Change one field and require the written text to differ (writer is live), then byte-compare a clean write. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
