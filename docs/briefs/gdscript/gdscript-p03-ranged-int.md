tier: pro
PATHS: internal/codegen/gdscript/slot_p03-ranged-int.go, internal/codegen/gdscript/runtime/slot_p03-ranged-int.gd, internal/codegen/gdscript/slot_p03-ranged-int_test.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_p03-ranged-int_test.go: TestSlot_GDScript_P03RangedInt and TestSlot_GDScript_P03RangedIntNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_P03RangedInt(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=p03-ranged-int surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (p03-ranged-int: ranged int).
- Spec: docs/SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.1, §2.4 PUT_RANGED, §3.2 GET_RANGED.
- bits_required = 0 iff min==max else bitlen(max-min), in the range's own width.
- Write offset = unsigned(value)-unsigned(min) via PUT_GROUPS32, low group first.
- Read refuses iff offset > unsigned(max)-unsigned(min); reject, never clamp.
- Unsigned domain end to end (ranges crossing zero, spans > 2^31). Degenerate range: zero bits, failed stream still refuses.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_p03-ranged-int.go`: `slotP03RangedInt() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_p03-ranged-int.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_p03-ranged-int_test.go`:
  - Positive round-trip (`TestSlot_GDScript_P03RangedInt` — decode -> verify fields -> re-encode byte-identical): testdata/wire/bench_ints.bin/.bits; examples/Types.schema; examples/Degenerate.schema.
  - Refusal cases (`TestSlot_GDScript_P03RangedInt`): all-ones offset above the span;ranged count outside [Min,N].
  - NegativeControl (`TestSlot_GDScript_P03RangedIntNegativeControl`): Set every bit of a small ranged field (offset above span) in temp copy; read must refuse. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
