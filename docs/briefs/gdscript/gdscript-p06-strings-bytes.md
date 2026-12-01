tier: pro
PATHS: internal/codegen/gdscript/slot_p06-strings-bytes.go, internal/codegen/gdscript/runtime/slot_p06-strings-bytes.gd, internal/codegen/gdscript/slot_p06-strings-bytes_test.go
NEEDS: none
TEST: internal/codegen/gdscript/slot_p06-strings-bytes_test.go: TestSlot_GDScript_P06StringsBytes and TestSlot_GDScript_P06StringsBytesNegativeControl fail at base and pass at head under GDScript
DONE-WHEN: env GODOT=/opt/nova/sdk/godot-4.7.2/Godot go test -tags schema_leg_gdscript -v -count=1 -run "^TestSlot_GDScript_P06StringsBytes(|NegativeControl)$" ./internal/codegen/gdscript/

TAGS: lang=gdscript slot=p06-strings-bytes surface=packet wave=1

THE REPOSITORY. mas-bandwidth/schema in the clean-room schema workspace. Read `docs/PORT-GDSCRIPT.md` and `docs/PORTING.md` first. Foundation is landed at base. Edit ONLY the pre-wired slot files in PATHS; touch NO shared files. Slot spec digest: `docs/briefs/SLOT-DIGESTS.md` (shared across languages).

THE STANDARD. Never skip when the toolchain is present, weaken an assertion, clamp out-of-range values, or widen PATHS. Follow `docs/SPEC-CONFORMANCE.md` and `docs/SPEC-TESTS.md`: corrupt/truncated wire returns `Refused`; out-of-contract caller value returns `InvalidValue`; zero panics, zero network, `t.TempDir()` + `t.Parallel()`.

THE TASK (p06-strings-bytes: strings bytes).
- Spec: docs/SPEC.md §4.3, §5; PACKET-WIRE-ALGORITHM §1.3, §2.4, §3.3, §3.6.
- string(N)/bytes(N): PUT_RANGED(length,0,N) then PUT_BYTES with ALIGN inside the primitive; length 0 still aligns.
- Bulk [N]uint8 only at a proven byte boundary; counted arrays never bulk.
- Read: length outside [0,N] refuses; string then interior-0x00 check, then UTF-8 Table 3-7 (overlongs, surrogates, >10FFFF, 0xFE/0xFF refuse). bytes: neither check.
- Tail past used length never rewritten.
- Hooks to fill in:
  1. `internal/codegen/gdscript/slot_p06-strings-bytes.go`: `slotP06StringsBytes() (*Carrier, error)` — implement the Carrier codegen hook for this slot.
  2. `internal/codegen/gdscript/runtime/slot_p06-strings-bytes.gd`: `status()`, `vector_ops()`, and the runtime codec over `internal/codegen/gdscript/runtime` (pre-wired in `runtime/schema_slots.gd`).
- Shared corpus vectors to execute via `gdscriptrun (headless Godot 4.7.2)` in `slot_p06-strings-bytes_test.go`:
  - Positive round-trip (`TestSlot_GDScript_P06StringsBytes` — decode -> verify fields -> re-encode byte-identical): examples/Wire.schema; testdata/wire/chat.bin/.bits; §6.4 string.txt (thirteen refusals) + bytes.txt.
  - Refusal cases (`TestSlot_GDScript_P06StringsBytes`): interior 0x00 in used bytes;overlong UTF-8 0xC0 0xAF;length one above N.
  - NegativeControl (`TestSlot_GDScript_P06StringsBytesNegativeControl`): Insert 0x00 into used string bytes in temp copy; refused as interior null. Run in a `t.TempDir()` copy and require failure.

PUBLIC TEXT. Describe the technical change only; never name people, hosts, or internal tools.

REPORT. Red line at base, full `DONE-WHEN` output + exit code at head, and list the edited files in PATHS.
