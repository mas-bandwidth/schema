tier: pro
PATHS: internal/codegen/lua2/slot_t10-table-keyed-arrays.go, internal/codegen/lua2/runtime/slot_t10-table-keyed-arrays.lua, internal/codegen/lua2/slot_t10-table-keyed-arrays_test.go, compiler/carries_lua2_t10-table-keyed-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/lua2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/lua2/'
TAGS: lang=lua2 slot=t10-table-keyed-arrays surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema — in the clean-room schema workspace. The `lua2` target is the clean-room Lua 5.4 target of the schema compiler, built only from the four standard documents (`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`), gated behind the build tag `schema_leg_lua2` in package `internal/codegen/lua2` (docs/PORT-LUA2.md). The foundation is already carried — `bool` and the bare `uint8..uint64` packet and Form-1 table framing — and all 36 slots are pre-wired as stubs. This slot's four files exist and await this brief.

This slot proves the table wire; it is one of the self-contained emit + runtime + test + carry-registration units named `t10-table-keyed-arrays`.

## THE STANDARD

docs/PORT-LUA2.md restates the wire contract as steps for the packet and the table forms; where the two disagree the standard is the law and the port page is the bug. For this slot the law is:

- docs/SPEC-TABLES.md §3.2 (enum-keyed arrays on the wire: slots by name).
- Kind 16. N is the number of slots present. Each present slot is a triple: key reference (the variant's fnv1a64 name hash), L, then L bytes of element.
- Placed by that key. Wire order is not compared to the reader's enum ordinal. An unknown key is skipped by its L. A slot the writer did not send keeps its default.
- A repeated key refuses the load (wire_damaged). A key reference of 0 refuses the load (wire_damaged). Kind 14 read as kind 16, or the reverse, is kind_mismatch.

Hardcode no fixture bytes: every golden is read from its corpus file and compared against the emitted unit's output (bytes, bit count, report verdict or pinned text), never re-pinned under an unchanged schema and never spelled out as a constant.

## THE TASK

Wire the `t10-table-keyed-arrays` slot end to end, in the four files named in PATHS:

- `internal/codegen/lua2/slot_t10-table-keyed-arrays.go` — the emitter source; the hook `registerSlot("t10-table-keyed-arrays")` already runs and the slot is unimplemented at base, so this file fills in the construct's emit path.
- `internal/codegen/lua2/runtime/slot_t10-table-keyed-arrays.lua` — the slot's runtime module, emitted beside the unit; currently a stub comment.
- `internal/codegen/lua2/slot_t10-table-keyed-arrays_test.go` — the oracle: `TestSlot_Lua2_T10TableKeyedArrays` and `TestSlot_Lua2_T10TableKeyedArraysNegativeControl`.
- `compiler/carries_lua2_t10-table-keyed-arrays.go` — calls `registerCarried("lua2", …)` for each SPEC-TABLES.md §2 construct the slot's codec brings online.

Corpus vectors: tables/maps, tables/stream.

Positive round-trip: compile the fixture schema, emit Lua with `Generate`, run it through the `lua2run` harness, and require the bytes, the bit count, the report verdict or the written text to match the standard's oracle.

Refusals: key reference 0; repeated key; kind 14 where kind 16 is declared.

`NegativeControl`: Duplicate a key in temp copy where refused; read refuses. The guard behind it must turn the test red when removed.

## PUBLIC TEXT

Technical description only. enum-keyed arrays (kind 16): slots placed by their fnv1a64 key, unknown keys skipped by L, absent slots keep their default, and a repeated or zero key refuses the load as wire_damaged.

## REPORT

List the edited files in PATHS. Verify DONE-WHEN is green. This brief is one of the 36 rendered slot briefs in docs/briefs/lua2/.
