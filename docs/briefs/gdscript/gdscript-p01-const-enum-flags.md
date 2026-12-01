tier: pro
PATHS: internal/codegen/gdscript/slot_p01-const-enum-flags.go, internal/codegen/gdscript/runtime/slot_p01-const-enum-flags.gd, internal/codegen/gdscript/slot_p01-const-enum-flags_test.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_p01-const-enum-flags_test.go: TestSlot_GDScript_P01ConstEnumFlags and TestSlot_GDScript_P01ConstEnumFlagsNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=p01-const-enum-flags surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (p01-const-enum-flags: const enum flags).
- Spec: docs/SPEC.md §4.8, §4.10; PACKET-WIRE-ALGORITHM §2.2, §2.4.
- const(V,N): emit V in exactly N bits; reader refuses any value != V.
- reserved(N): emit 0; reader refuses any nonzero reserved bit.
- enum: PUT_RANGED(ordinal,0,Max) with Max = variant count (None=0, dense from 1); reader GET_RANGED so every value names a variant.
- flags: W raw bits (W = variant count or widened max); every pattern legal on read; writer asserts value < 2^W when W<64.
- Field-order items in the bit stream: no ids, no padding unless schema writes align.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_p01-const-enum-flags.go`: `slotP01ConstEnumFlags() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_p01-const-enum-flags.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_p01-const-enum-flags_test.go`:
  - Positive round-trip (`TestSlot_GDScript_P01ConstEnumFlags` — decode -> verify fields -> re-encode byte-identical): examples/Wire.schema; testdata/wire/probe_header.bin/.bits; probearray.bin (Weapon enum); shipcreate_flags.bin.
  - Refusal cases (`TestSlot_GDScript_P01ConstEnumFlags`): const mismatch in probe_header;nonzero reserved bits;enum ordinal above variant count in headroom.
  - NegativeControl (`TestSlot_GDScript_P01ConstEnumFlagsNegativeControl`): Flip one const bit in a probe_header temp copy; the read must refuse. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
