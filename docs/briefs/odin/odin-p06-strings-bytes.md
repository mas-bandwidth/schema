tier: pro
PATHS: internal/codegen/odin/slot_p06-strings-bytes.go, internal/codegen/odin/runtime/slot_p06-strings-bytes.odin, internal/codegen/odin/slot_p06-strings-bytes_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_p06-strings-bytes_test.go: TestSlot_Odin_P06StringsBytes and TestSlot_Odin_P06StringsBytesNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_P06StringsBytes(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=p06-strings-bytes surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (p06-strings-bytes: strings bytes).
- Spec: docs/SPEC.md §4.3, §5; PACKET-WIRE-ALGORITHM §1.3, §2.4, §3.3, §3.6.
- string(N)/bytes(N): PUT_RANGED(length,0,N) then PUT_BYTES with ALIGN inside the primitive; length 0 still aligns.
- Bulk [N]uint8 only at a proven byte boundary; counted arrays never bulk.
- Read: length outside [0,N] refuses; string then interior-0x00 check, then UTF-8 Table 3-7 (overlongs, surrogates, >10FFFF, 0xFE/0xFF refuse). bytes: neither check.
- Tail past used length never rewritten.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_p06-strings-bytes.go`: `emitStringsBytes(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_p06-strings-bytes.odin`: the pre-wired entry point (`pub fn run` for zig, `run_p06` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_p06-strings-bytes_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): examples/Wire.schema; testdata/wire/chat.bin/.bits; §6.4 string.txt (thirteen refusals) + bytes.txt.
  - Refusal cases:
  - interior 0x00 in used bytes
  - overlong UTF-8 0xC0 0xAF
  - length one above N
  - NegativeControl (`TestSlot_Odin_P06StringsBytesNegativeControl`): Insert 0x00 into used string bytes in temp copy; refused as interior null. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
