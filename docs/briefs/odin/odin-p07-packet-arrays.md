tier: pro
PATHS: internal/codegen/odin/slot_p07-packet-arrays.go, internal/codegen/odin/runtime/slot_p07-packet-arrays.odin, internal/codegen/odin/slot_p07-packet-arrays_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_p07-packet-arrays_test.go: TestSlot_Odin_P07PacketArrays and TestSlot_Odin_P07PacketArraysNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_P07PacketArrays(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=p07-packet-arrays surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (p07-packet-arrays: packet arrays).
- Spec: docs/SPEC.md §4.6; PACKET-WIRE-ALGORITHM §2.3, §3.3.
- [N]T: N elements back to back, no count.
- [Min..N]T/[..N]T: count as PUT_RANGED over [Min,N], then that many elements; count bounded before iteration in every build.
- Elements past used count not rewritten. Bulk [N]uint8 only at proven byte boundary, else per-byte loop.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_p07-packet-arrays.go`: `emitPacketArrays(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_p07-packet-arrays.odin`: the pre-wired entry point (`pub fn run` for zig, `run_p07` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_p07-packet-arrays_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): examples/Wire.schema counted [1..8]; testdata/wire/probearray.bin/.bits; bench_ints.bin.
  - Refusal cases:
  - count below Min and above N
  - array truncated mid-element
  - NegativeControl (`TestSlot_Odin_P07PacketArraysNegativeControl`): Set a counted count to N+1 in temp copy; refuse before iterating. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
