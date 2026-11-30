tier: pro
PATHS: internal/codegen/odin/slot_p08-packet-structs-unions.go, internal/codegen/odin/runtime/slot_p08-packet-structs-unions.odin, internal/codegen/odin/slot_p08-packet-structs-unions_test.go
NEEDS: none
TEST: internal/codegen/odin/slot_p08-packet-structs-unions_test.go: TestSlot_Odin_P08PacketStructsUnions and TestSlot_Odin_P08PacketStructsUnionsNegativeControl fail at base and pass at head under odin's test runner
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_odin -v -count=1 -run "^TestSlot_Odin_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/odin/'

TAGS: lang=odin slot=p08-packet-structs-unions surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema on branch port/odin. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: docs/briefs/SLOT-DIGESTS.md (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Corrupt/truncated wire -> Refused; out-of-contract value -> InvalidValue; zero panics, zero network, t.TempDir() + t.Parallel().

THE TASK (p08-packet-structs-unions: packet structs unions).
- Spec: docs/SPEC.md §4.8; PACKET-WIRE-ALGORITHM §2.2 if/else, §2.6, §3.1, §3.5.
- Nested type reads/writes in place at the current bit offset.
- if/else: branch costs no bits; reader reads taken side and ZEROES the other recursively.
- Union: tag via PUT_RANGED in bits_required(0,variant_count) (None=0), then only the selected arm; void arm = tag alone; empty union zero bits.
- Read: tag above count refuses; selected arm constructed with declared defaults on EVERY selection; unselected arms not rewritten.
- Hooks to fill in:
  1. `internal/codegen/odin/slot_p08-packet-structs-unions.go`: `emitPacketStructsUnions(u *ir.Unit) error` — emit this construct for the generated Odin surface.
  2. `internal/codegen/odin/runtime/slot_p08-packet-structs-unions.odin`: the pre-wired entry point (`pub fn run` for zig, `run_p08` for odin, exactly as the stub names it) — implement the runtime surface for this construct over the foundation runtime in internal/codegen/odin/runtime.
- Shared corpus vectors to execute via `odinrun` (odin test) in `slot_p08-packet-structs-unions_test.go`:
  - Positive round-trip (decode -> verify fields -> re-encode byte-identical): examples/Wire.schema; testdata/wire/probecollider.bin; examples/ArmDefaults.schema (byte 0x51); rigidbody_at_rest/moving if present.
  - Refusal cases:
  - union tag variant_count+1
  - untaken if-side must read zeroes
  - NegativeControl (`TestSlot_Odin_P08PacketStructsUnionsNegativeControl`): Set a union tag one above the count in temp copy; refused. Do it in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools. Open no PR; never rebase or force-push.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and `git diff --stat`.
