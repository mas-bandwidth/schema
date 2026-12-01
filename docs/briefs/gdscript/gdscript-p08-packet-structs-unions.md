tier: pro
PATHS: internal/codegen/gdscript/slot_p08-packet-structs-unions.go, internal/codegen/gdscript/runtime/slot_p08-packet-structs-unions.gd, internal/codegen/gdscript/slot_p08-packet-structs-unions_test.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_p08-packet-structs-unions_test.go: TestSlot_GDScript_P08PacketStructsUnions and TestSlot_GDScript_P08PacketStructsUnionsNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=p08-packet-structs-unions surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (p08-packet-structs-unions: packet structs unions).
- Spec: docs/SPEC.md §4.8; PACKET-WIRE-ALGORITHM §2.2 if/else, §2.6, §3.1, §3.5.
- Nested type reads/writes in place at the current bit offset.
- if/else: branch costs no bits; reader reads taken side and ZEROES the other recursively.
- Union: tag via PUT_RANGED in bits_required(0,variant_count) (None=0), then only the selected arm; void arm = tag alone; empty union zero bits.
- Read: tag above count refuses; selected arm constructed with declared defaults on EVERY selection; unselected arms not rewritten.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_p08-packet-structs-unions.go`: `slotP08PacketStructsUnions() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_p08-packet-structs-unions.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_p08-packet-structs-unions_test.go`:
  - Positive round-trip (`TestSlot_GDScript_P08PacketStructsUnions` — decode -> verify fields -> re-encode byte-identical): examples/Wire.schema; testdata/wire/probecollider.bin; examples/ArmDefaults.schema (byte 0x51); rigidbody_at_rest/moving if present.
  - Refusal cases (`TestSlot_GDScript_P08PacketStructsUnions`): union tag variant_count+1;untaken if-side must read zeroes.
  - NegativeControl (`TestSlot_GDScript_P08PacketStructsUnionsNegativeControl`): Set a union tag one above the count in temp copy; refused. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
