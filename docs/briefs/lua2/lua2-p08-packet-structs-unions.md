tier: pro
PATHS: internal/codegen/lua2/slot_p08-packet-structs-unions.go, internal/codegen/lua2/runtime/slot_p08-packet-structs-unions.lua, internal/codegen/lua2/slot_p08-packet-structs-unions_test.go, compiler/carries_lua2_p08-packet-structs-unions.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/lua2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/lua2/'
TAGS: lang=lua2 slot=p08-packet-structs-unions surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema — in the clean-room schema workspace. The `lua2` target is the clean-room Lua 5.4 target of the schema compiler, built only from the four standard documents (`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`), gated behind the build tag `schema_leg_lua2` in package `internal/codegen/lua2` (docs/PORT-LUA2.md). The foundation is already carried — `bool` and the bare `uint8..uint64` packet and Form-1 table framing — and all 36 slots are pre-wired as stubs. This slot's four files exist and await this brief.

This slot proves the packet wire; it is one of the self-contained emit + runtime + test + carry-registration units named `p08-packet-structs-unions`.

## THE STANDARD

docs/PORT-LUA2.md restates the wire contract as steps for the packet and the table forms; where the two disagree the standard is the law and the port page is the bug. For this slot the law is:

- docs/SPEC.md §4.8 (unions); docs/PACKET-WIRE-ALGORITHM.md §2.2 (WRITE_ITEM) if/else, §2.6 (union write), §3.1 (READ_ITEM), §3.5 (union read).
- Nested type reads/writes in place at the current bit offset.
- if/else: branch costs no bits; reader reads taken side and ZEROES the other recursively.
- Union: tag via PUT_RANGED in bits_required(0,variant_count) (None=0), then only the selected arm; void arm = tag alone; empty union zero bits.
- Read: tag above count refuses; selected arm constructed with declared defaults on EVERY selection; unselected arms not rewritten.

Hardcode no fixture bytes: every golden is read from its corpus file and compared against the emitted unit's output (bytes, bit count, report verdict or pinned text), never re-pinned under an unchanged schema and never spelled out as a constant.

## THE TASK

Wire the `p08-packet-structs-unions` slot end to end, in the four files named in PATHS:

- `internal/codegen/lua2/slot_p08-packet-structs-unions.go` — the emitter source; the hook `registerSlot("p08-packet-structs-unions")` already runs and the slot is unimplemented at base, so this file fills in the construct's emit path.
- `internal/codegen/lua2/runtime/slot_p08-packet-structs-unions.lua` — the slot's runtime module, emitted beside the unit; currently a stub comment.
- `internal/codegen/lua2/slot_p08-packet-structs-unions_test.go` — the oracle: `TestSlot_Lua2_P08PacketStructsUnions` and `TestSlot_Lua2_P08PacketStructsUnionsNegativeControl`.
- `compiler/carries_lua2_p08-packet-structs-unions.go` — calls `registerCarried("lua2", …)` for each SPEC-TABLES.md §2 construct the slot's codec brings online.

Corpus vectors: examples/Wire.schema; testdata/wire/probecollider.bin; examples/ArmDefaults.schema (byte 0x51); rigidbody_at_rest/moving if present.

Positive round-trip: compile the fixture schema, emit Lua with `Generate`, run it through the `lua2run` harness, and require the bytes, the bit count, the report verdict or the written text to match the standard's oracle.

Refusals: union tag variant_count+1; untaken if-side must read zeroes.

`NegativeControl`: Set a union tag one above the count in temp copy; refused. The guard behind it must turn the test red when removed.

## PUBLIC TEXT

Technical description only. packet structs and unions: nested types read and write in place, if/else branches cost no bits and zero the untaken side, and a union writes its tag then only the selected arm, refusing tags above the count.

## REPORT

List the edited files in PATHS. Verify DONE-WHEN is green. This brief is one of the 36 rendered slot briefs in docs/briefs/lua2/.
