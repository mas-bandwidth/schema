tier: pro
PATHS: internal/codegen/lua2/slot_t19-table-retain-unknown.go, internal/codegen/lua2/runtime/slot_t19-table-retain-unknown.lua, internal/codegen/lua2/slot_t19-table-retain-unknown_test.go, compiler/carries_lua2_t19-table-retain-unknown.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/lua2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/lua2/'
TAGS: lang=lua2 slot=t19-table-retain-unknown surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema — in the clean-room schema workspace. The `lua2` target is the clean-room Lua 5.4 target of the schema compiler, built only from the four standard documents (`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`), gated behind the build tag `schema_leg_lua2` in package `internal/codegen/lua2` (docs/PORT-LUA2.md). The foundation is already carried — `bool` and the bare `uint8..uint64` packet and Form-1 table framing — and all 36 slots are pre-wired as stubs. This slot's four files exist and await this brief.

This slot proves the table wire; it is one of the self-contained emit + runtime + test + carry-registration units named `t19-table-retain-unknown`.

## THE STANDARD

docs/PORT-LUA2.md restates the wire contract as steps for the packet and the table forms; where the two disagree the standard is the law and the port page is the bug. For this slot the law is:

- docs/SPEC-TABLES.md (retain-unknown); conformance retain rows.
- Unknown content retained byte-exact for rewrite where the case says retain; LoadReport states retained/retain_lost honestly.
- Refused second read leaves the first value alone (before/after saves are the oracle).

Hardcode no fixture bytes: every golden is read from its corpus file and compared against the emitted unit's output (bytes, bit count, report verdict or pinned text), never re-pinned under an unchanged schema and never spelled out as a constant.

## THE TASK

Wire the `t19-table-retain-unknown` slot end to end, in the four files named in PATHS:

- `internal/codegen/lua2/slot_t19-table-retain-unknown.go` — the emitter source; the hook `registerSlot("t19-table-retain-unknown")` already runs and the slot is unimplemented at base, so this file fills in the construct's emit path.
- `internal/codegen/lua2/runtime/slot_t19-table-retain-unknown.lua` — the slot's runtime module, emitted beside the unit; currently a stub comment.
- `internal/codegen/lua2/slot_t19-table-retain-unknown_test.go` — the oracle: `TestSlot_Lua2_T19TableRetainUnknown` and `TestSlot_Lua2_T19TableRetainUnknownNegativeControl`.
- `compiler/carries_lua2_t19-table-retain-unknown.go` — calls `registerCarried("lua2", …)` for each SPEC-TABLES.md §2 construct the slot's codec brings online.

Corpus vectors: testdata/conformance/tables retain/, retain-refusal/*.before.bin/.after.bin, retain-refusal-owed.txt.

Positive round-trip: compile the fixture schema, emit Lua with `Generate`, run it through the `lua2run` harness, and require the bytes, the bit count, the report verdict or the written text to match the standard's oracle.

Refusals: refused second read moves retained bytes; unknown bytes dropped on rewrite.

`NegativeControl`: Apply retain-refusal and diff the save against .after.bin. The guard behind it must turn the test red when removed.

## PUBLIC TEXT

Technical description only. retain-unknown: unknown content retained byte-exact for rewrite where the case says retain, the LoadReport stating retained/retain_lost honestly, and a refused second read leaving the first value alone.

## REPORT

List the edited files in PATHS. Verify DONE-WHEN is green. This brief is one of the 36 rendered slot briefs in docs/briefs/lua2/.
