tier: pro
PATHS: internal/codegen/lua2/slot_t17-table-defaults-renames.go, internal/codegen/lua2/runtime/slot_t17-table-defaults-renames.lua, internal/codegen/lua2/slot_t17-table-defaults-renames_test.go, compiler/carries_lua2_t17-table-defaults-renames.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/lua2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/lua2/'
TAGS: lang=lua2 slot=t17-table-defaults-renames surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema — in the clean-room schema workspace. The `lua2` target is the clean-room Lua 5.4 target of the schema compiler, built only from the four standard documents (`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`), gated behind the build tag `schema_leg_lua2` in package `internal/codegen/lua2` (docs/PORT-LUA2.md). The foundation is already carried — `bool` and the bare `uint8..uint64` packet and Form-1 table framing — and all 36 slots are pre-wired as stubs. This slot's four files exist and await this brief.

This slot proves the table wire; it is one of the self-contained emit + runtime + test + carry-registration units named `t17-table-defaults-renames`.

## THE STANDARD

docs/PORT-LUA2.md restates the wire contract as steps for the packet and the table forms; where the two disagree the standard is the law and the port page is the bug. For this slot the law is:

- docs/SPEC-TABLES.md (defaults/renames); packet-defaults corpus.
- Defaults initialize storage. A field is elided exactly per the §22.2 elision table (equal to its default, empty body, absent optional, null pointer, zero count, None union, as the row for its kind states); anything written rides in full, and present values win over defaults.
- Renames read under current name with the spec's lineage.

Hardcode no fixture bytes: every golden is read from its corpus file and compared against the emitted unit's output (bytes, bit count, report verdict or pinned text), never re-pinned under an unchanged schema and never spelled out as a constant.

## THE TASK

Wire the `t17-table-defaults-renames` slot end to end, in the four files named in PATHS:

- `internal/codegen/lua2/slot_t17-table-defaults-renames.go` — the emitter source; the hook `registerSlot("t17-table-defaults-renames")` already runs and the slot is unimplemented at base, so this file fills in the construct's emit path.
- `internal/codegen/lua2/runtime/slot_t17-table-defaults-renames.lua` — the slot's runtime module, emitted beside the unit; currently a stub comment.
- `internal/codegen/lua2/slot_t17-table-defaults-renames_test.go` — the oracle: `TestSlot_Lua2_T17TableDefaultsRenames` and `TestSlot_Lua2_T17TableDefaultsRenamesNegativeControl`.
- `compiler/carries_lua2_t17-table-defaults-renames.go` — calls `registerCarried("lua2", …)` for each SPEC-TABLES.md §2 construct the slot's codec brings online.

Corpus vectors: testdata/conformance/tables packet-defaults (sample-defaults, sample-empty, sample-short, zero-count, batch-defaults).

Positive round-trip: compile the fixture schema, emit Lua with `Generate`, run it through the `lua2run` harness, and require the bytes, the bit count, the report verdict or the written text to match the standard's oracle.

Refusals: present field zeroed must shift later decodes (no elision); renamed field at old position.

`NegativeControl`: Corrupt one present field's kind byte in a temp copy; the verdict becomes a refusal and no later field decodes at a shifted offset. The guard behind it must turn the test red when removed.

## PUBLIC TEXT

Technical description only. defaults and renames: defaults initialize storage and a field elides exactly per the §22.2 elision table (a non-optional field holding its declared default does elide on the Form-1 wire), while renames read under the current name with the spec's lineage.

## REPORT

List the edited files in PATHS. Verify DONE-WHEN is green. This brief is one of the 36 rendered slot briefs in docs/briefs/lua2/.
