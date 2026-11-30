tier: pro
PATHS: internal/codegen/lua2/slot_p05-int128-fixed.go, internal/codegen/lua2/runtime/slot_p05-int128-fixed.lua, internal/codegen/lua2/slot_p05-int128-fixed_test.go, compiler/carries_lua2_p05-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/lua2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/lua2/'
TAGS: lang=lua2 slot=p05-int128-fixed surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema — in the clean-room schema workspace. The `lua2` target is the clean-room Lua 5.4 target of the schema compiler, built only from the four standard documents (`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`), gated behind the build tag `schema_leg_lua2` in package `internal/codegen/lua2` (docs/PORT-LUA2.md). The foundation is already carried — `bool` and the bare `uint8..uint64` packet and Form-1 table framing — and all 36 slots are pre-wired as stubs. This slot's four files exist and await this brief.

This slot proves the packet wire; it is one of the self-contained emit + runtime + test + carry-registration units named `p05-int128-fixed`.

## THE STANDARD

docs/PORT-LUA2.md restates the wire contract as steps for the packet and the table forms; where the two disagree the standard is the law and the port page is the bug. For this slot the law is:

- docs/SPEC.md §4.3 (field types and their wire encodings); docs/PACKET-WIRE-ALGORITHM.md §2.4 (WRITE_SCALAR), §3.3 (READ_FIELD / READ_SCALAR) int128/fixed.
- uint128 bare: two 64-bit values, low first. Bare int128 / ranged uint128 do not compile.
- int128 ranged via PUT_RANGED over 128 bits; bytes equal int64 where the range fits 64 bits.
- fixed(I,F): offset = raw-(min<<F) in bitlen(max-min)+F bits, groups from the bottom; min==max costs ZERO bits.
- Reader refuses offset above raw span; raw=(min<<F)+offset; exact round trip, never clamped.

Hardcode no fixture bytes: every golden is read from its corpus file and compared against the emitted unit's output (bytes, bit count, report verdict or pinned text), never re-pinned under an unchanged schema and never spelled out as a constant.

## THE TASK

Wire the `p05-int128-fixed` slot end to end, in the four files named in PATHS:

- `internal/codegen/lua2/slot_p05-int128-fixed.go` — the emitter source; the hook `registerSlot("p05-int128-fixed")` already runs and the slot is unimplemented at base, so this file fills in the construct's emit path.
- `internal/codegen/lua2/runtime/slot_p05-int128-fixed.lua` — the slot's runtime module, emitted beside the unit; currently a stub comment.
- `internal/codegen/lua2/slot_p05-int128-fixed_test.go` — the oracle: `TestSlot_Lua2_P05Int128Fixed` and `TestSlot_Lua2_P05Int128FixedNegativeControl`.
- `compiler/carries_lua2_p05-int128-fixed.go` — calls `registerCarried("lua2", …)` for each SPEC-TABLES.md §2 construct the slot's codec brings online.

Corpus vectors: examples128/Ludicrous.schema; testdata/wire/ludicrous_state.bin/.bits; §6.4 fixed.txt/int128.txt/uint128.txt.

Positive round-trip: compile the fixture schema, emit Lua with `Generate`, run it through the `lua2run` harness, and require the bytes, the bit count, the report verdict or the written text to match the standard's oracle.

Refusals: fixed offset above raw span; truncation mid 128-bit group.

`NegativeControl`: Raise a fixed offset one above span in temp copy; refused. The guard behind it must turn the test red when removed.

## PUBLIC TEXT

Technical description only. 128-bit and fixed-point values: uint128 as two low-first 64-bit lanes, int128 ranged over 128 bits, and fixed(I,F) as offset = raw-(min<<F) with the reader refusing offsets above the raw span.

## REPORT

List the edited files in PATHS. Verify DONE-WHEN is green. This brief is one of the 36 rendered slot briefs in docs/briefs/lua2/.
