tier: pro
PATHS: internal/codegen/gdscript/slot_p02-int-bits.go, internal/codegen/gdscript/runtime/slot_p02-int-bits.gd, internal/codegen/gdscript/slot_p02-int-bits_test.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_p02-int-bits_test.go: TestSlot_GDScript_P02IntBits and TestSlot_GDScript_P02IntBitsNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_P02IntBits(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=p02-int-bits surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (p02-int-bits: int bits).
- Spec: docs/SPEC.md §4.3, §4.6; PACKET-WIRE-ALGORITHM §1.1, §1.4, §2.4.
- bits(N): PUT_VALUE(value,N), N in [1,64]; wider than 32 splits low-32 first.
- bare intN/uintN: exactly N raw bits; signed casts to same-width unsigned first (sign-extension corrupts).
- bool: one bit. Exhaustion mid-field refuses (bits_read+n <= 8*num_bytes checked first).
- PUT_BITS/GET_BITS width is [1,32]; degenerate widths emit no call.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_p02-int-bits.go`: `slotP02IntBits() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_p02-int-bits.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_p02-int-bits_test.go`:
  - Positive round-trip (`TestSlot_GDScript_P02IntBits` — decode -> verify fields -> re-encode byte-identical): examples/Wire.schema (bits 9/33/64); testdata/wire/probebits.bin/.bits; bench_bits.bin/.bits.
  - Refusal cases (`TestSlot_GDScript_P02IntBits`): truncated final byte;write value not fitting declared width.
  - NegativeControl (`TestSlot_GDScript_P02IntBitsNegativeControl`): Truncate probebits by one byte in temp copy; reads past the end must refuse. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
