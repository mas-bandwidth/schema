tier: pro
PATHS: internal/codegen/lua2/slot_t01-table-scalars.go, internal/codegen/lua2/runtime/slot_t01-table-scalars.lua, internal/codegen/lua2/slot_t01-table-scalars_test.go, compiler/carries_lua2_t01-table-scalars.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_T01TableScalars(|NegativeControl)$" ./internal/codegen/lua2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_T01TableScalars(|NegativeControl)$" ./internal/codegen/lua2/'
TAGS: lang=lua2 slot=t01-table-scalars surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema — in the clean-room schema workspace. The `lua2` target is the clean-room Lua 5.4 target of the schema compiler, built only from the four standard documents (`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`), gated behind the build tag `schema_leg_lua2` in package `internal/codegen/lua2` (docs/PORT-LUA2.md). The foundation is already carried — `bool` and the bare `uint8..uint64` packet and Form-1 table framing — and all 36 slots are pre-wired as stubs. This slot's four files exist and await this brief.

This slot proves the table wire; it is one of the self-contained emit + runtime + test + carry-registration units named `t01-table-scalars`.

## THE STANDARD

docs/PORT-LUA2.md restates the wire contract as steps for the packet and the table forms; where the two disagree the standard is the law and the port page is the bug. For this slot the law is:

- docs/SPEC-TABLES.md §3 (the wire), §4 (versioning and the one read); testdata/conformance/tables FORMAT.md.
- Table fields carry per-field references on the table wire (never the packet layout); follow §3 exactly.
- Read produces the §4 verdict (read/refused); reports.txt rows are the expectation.
- A refused case decodes nothing further; no partial value.

Hardcode no fixture bytes: every golden is read from its corpus file and compared against the emitted unit's output (bytes, bit count, report verdict or pinned text), never re-pinned under an unchanged schema and never spelled out as a constant.

## THE TASK

Wire the `t01-table-scalars` slot end to end, in the four files named in PATHS:

- `internal/codegen/lua2/slot_t01-table-scalars.go` — the emitter source; the hook `registerSlot("t01-table-scalars")` already runs and the slot is unimplemented at base, so this file fills in the construct's emit path.
- `internal/codegen/lua2/runtime/slot_t01-table-scalars.lua` — the slot's runtime module, emitted beside the unit; currently a stub comment.
- `internal/codegen/lua2/slot_t01-table-scalars_test.go` — the oracle: `TestSlot_Lua2_T01TableScalars` and `TestSlot_Lua2_T01TableScalarsNegativeControl`.
- `compiler/carries_lua2_t01-table-scalars.go` — calls `registerCarried("lua2", …)` for each SPEC-TABLES.md §2 construct the slot's codec brings online.

Corpus vectors: tables/scalars; testdata/conformance/tables MANIFEST instance/report rows for scalar units.

Positive round-trip: compile the fixture schema, emit Lua with `Generate`, run it through the `lua2run` harness, and require the bytes, the bit count, the report verdict or the written text to match the standard's oracle.

Refusals: wire-refused instance must stay refused; accepted where report says refused.

`NegativeControl`: Flip one byte of a scalars wire in temp copy; verdict becomes refused, never clamped. The guard behind it must turn the test red when removed.

## PUBLIC TEXT

Technical description only. table scalars: per-field references on the table wire, with the read producing the §4 verdict and a refused case decoding nothing further.

## REPORT

List the edited files in PATHS. Verify DONE-WHEN is green. This brief is one of the 36 rendered slot briefs in docs/briefs/lua2/.
