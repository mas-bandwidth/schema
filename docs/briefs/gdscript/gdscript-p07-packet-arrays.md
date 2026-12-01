tier: pro
PATHS: internal/codegen/gdscript/slot_p07-packet-arrays.go, internal/codegen/gdscript/runtime/slot_p07-packet-arrays.gd, internal/codegen/gdscript/slot_p07-packet-arrays_test.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_p07-packet-arrays_test.go: TestSlot_GDScript_P07PacketArrays and TestSlot_GDScript_P07PacketArraysNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_P07PacketArrays(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=p07-packet-arrays surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (p07-packet-arrays: packet arrays).
- Spec: docs/SPEC.md §4.6; PACKET-WIRE-ALGORITHM §2.3, §3.3.
- [N]T: N elements back to back, no count.
- [Min..N]T/[..N]T: count as PUT_RANGED over [Min,N], then that many elements; count bounded before iteration in every build.
- Elements past used count not rewritten. Bulk [N]uint8 only at proven byte boundary, else per-byte loop.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_p07-packet-arrays.go`: `slotP07PacketArrays() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_p07-packet-arrays.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_p07-packet-arrays_test.go`:
  - Positive round-trip (`TestSlot_GDScript_P07PacketArrays` — decode -> verify fields -> re-encode byte-identical): examples/Wire.schema counted [1..8]; testdata/wire/probearray.bin/.bits; bench_ints.bin.
  - Refusal cases (`TestSlot_GDScript_P07PacketArrays`): count below Min and above N;array truncated mid-element.
  - NegativeControl (`TestSlot_GDScript_P07PacketArraysNegativeControl`): Set a counted count to N+1 in temp copy; refuse before iterating. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
