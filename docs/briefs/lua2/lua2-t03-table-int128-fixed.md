tier: pro
PATHS: internal/codegen/lua2/slot_t03-table-int128-fixed.go, internal/codegen/lua2/runtime/slot_t03-table-int128-fixed.lua, internal/codegen/lua2/slot_t03-table-int128-fixed_test.go, compiler/carries_lua2_t03-table-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_T03TableInt128Fixed(|NegativeControl)$" ./internal/codegen/lua2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_T03TableInt128Fixed(|NegativeControl)$" ./internal/codegen/lua2/'
TAGS: lang=lua2 slot=t03-table-int128-fixed surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema — in the clean-room schema workspace. The `lua2` target is the clean-room Lua 5.4 target of the schema compiler, built only from the four standard documents (`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`), gated behind the build tag `schema_leg_lua2` in package `internal/codegen/lua2` (docs/PORT-LUA2.md). The foundation is already carried — `bool` and the bare `uint8..uint64` packet and Form-1 table framing — and all 36 slots are pre-wired as stubs. This slot's four files exist and await this brief.

This slot proves the table wire; it is one of the self-contained emit + runtime + test + carry-registration units named `t03-table-int128-fixed`.

## THE STANDARD

docs/PORT-LUA2.md restates the wire contract as steps for the packet and the table forms; where the two disagree the standard is the law and the port page is the bug. For this slot the law is:

- docs/SPEC-TABLES.md §3 (the wire, int128/fixed).
- Table 128-bit and scaled encodings with the never-clamp rule.
- Evolution verdict follows the §4 report class for the case.

Hardcode no fixture bytes: every golden is read from its corpus file and compared against the emitted unit's output (bytes, bit count, report verdict or pinned text), never re-pinned under an unchanged schema and never spelled out as a constant.

## THE TASK

Wire the `t03-table-int128-fixed` slot end to end, in the four files named in PATHS:

- `internal/codegen/lua2/slot_t03-table-int128-fixed.go` — the emitter source; the hook `registerSlot("t03-table-int128-fixed")` already runs and the slot is unimplemented at base, so this file fills in the construct's emit path.
- `internal/codegen/lua2/runtime/slot_t03-table-int128-fixed.lua` — the slot's runtime module, emitted beside the unit; currently a stub comment.
- `internal/codegen/lua2/slot_t03-table-int128-fixed_test.go` — the oracle: `TestSlot_Lua2_T03TableInt128Fixed` and `TestSlot_Lua2_T03TableInt128FixedNegativeControl`.
- `compiler/carries_lua2_t03-table-int128-fixed.go` — calls `registerCarried("lua2", …)` for each SPEC-TABLES.md §2 construct the slot's codec brings online.

Corpus vectors: tables/scalars; examples128/Ludicrous.schema instances.

Positive round-trip: compile the fixture schema, emit Lua with `Generate`, run it through the `lua2run` harness, and require the bytes, the bit count, the report verdict or the written text to match the standard's oracle.

Refusals: fixed offset above span; truncated 128-bit field.

`NegativeControl`: Raise a table fixed offset above span in temp copy; refused. The guard behind it must turn the test red when removed.

## PUBLIC TEXT

Technical description only. table 128-bit and fixed-point encodings under the never-clamp rule, with the evolution verdict following the §4 report class.

## REPORT

List the edited files in PATHS. Verify DONE-WHEN is green. This brief is one of the 36 rendered slot briefs in docs/briefs/lua2/.
