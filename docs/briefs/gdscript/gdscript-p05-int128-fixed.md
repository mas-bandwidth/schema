tier: pro
PATHS: internal/codegen/gdscript/slot_p05-int128-fixed.go, internal/codegen/gdscript/runtime/slot_p05-int128-fixed.gd, internal/codegen/gdscript/slot_p05-int128-fixed_test.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_p05-int128-fixed_test.go: TestSlot_GDScript_P05Int128Fixed and TestSlot_GDScript_P05Int128FixedNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=p05-int128-fixed surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (p05-int128-fixed: int128 fixed).
- Spec: docs/SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.4, §3.3 int128/fixed.
- uint128 bare: two 64-bit values, low first. Bare int128 / ranged uint128 do not compile.
- int128 ranged via PUT_RANGED over 128 bits; bytes equal int64 where the range fits 64 bits.
- fixed(I,F): offset = raw-(min<<F) in bitlen(max-min)+F bits, groups from the bottom; min==max costs ZERO bits.
- Reader refuses offset above raw span; raw=(min<<F)+offset; exact round trip, never clamped.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_p05-int128-fixed.go`: `slotP05Int128Fixed() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_p05-int128-fixed.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_p05-int128-fixed_test.go`:
  - Positive round-trip (`TestSlot_GDScript_P05Int128Fixed` — decode -> verify fields -> re-encode byte-identical): examples128/Ludicrous.schema; testdata/wire/ludicrous_state.bin/.bits; §6.4 fixed.txt/int128.txt/uint128.txt.
  - Refusal cases (`TestSlot_GDScript_P05Int128Fixed`): fixed offset above raw span;truncation mid 128-bit group.
  - NegativeControl (`TestSlot_GDScript_P05Int128FixedNegativeControl`): Raise a fixed offset one above span in temp copy; refused. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
