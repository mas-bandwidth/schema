tier: pro
PATHS: internal/codegen/zig/slot_t16-table-64bit-id-vocab.go, internal/codegen/zig/runtime/slot_t16-table-64bit-id-vocab.zig, internal/codegen/zig/slot_t16-table-64bit-id-vocab_test.go
NEEDS: none
TEST: internal/codegen/zig/slot_t16-table-64bit-id-vocab_test.go: TestSlot_Zig_T16Table64bitIdVocab and TestSlot_Zig_T16Table64bitIdVocabNegativeControl fail at base and pass at head under zig's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_zig -v -count=1 -run "^TestSlot_Zig_T16Table64bitIdVocab(|NegativeControl)$" ./internal/codegen/zig/'

TAGS: lang=zig slot=t16-table-64bit-id-vocab surface=table wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/zig. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (t16-table-64bit-id-vocab: table 64bit id vocab).
- Spec: docs/SPEC-TABLES.md §3 64-bit id vocabulary.
- Ids are full 64-bit vocabulary values resolved only via the id table.
- Never truncate ids to 32 bits anywhere.
- Hooks to fill in:
  1. `internal/codegen/zig/slot_t16-table-64bit-id-vocab.go`: `emitTable64bitIdVocab(u *ir.Unit) error` — emit this construct for the generated Zig surface.
  2. `internal/codegen/zig/runtime/slot_t16-table-64bit-id-vocab.zig`: the pre-wired entry point (`pub fn run` for zig, `run_t16` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/zig/runtime.
- Shared corpus vectors to execute via `zigrun` (zig test) in `slot_t16-table-64bit-id-vocab_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): tables/vocab, tables/vocab9.
  - Refusal cases:
  - id past vocabulary end
  - id colliding only in low 32 bits
  - NegativeControl (`TestSlot_Zig_T16Table64bitIdVocabNegativeControl`): Use a nonexistent id sharing a valid low half; refused. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
