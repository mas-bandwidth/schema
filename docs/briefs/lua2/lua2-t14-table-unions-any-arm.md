tier: pro
PATHS: internal/codegen/lua2/slot_t14-table-unions-any-arm.go, internal/codegen/lua2/runtime/slot_t14-table-unions-any-arm.lua, internal/codegen/lua2/slot_t14-table-unions-any-arm_test.go, compiler/carries_lua2_t14-table-unions-any-arm.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/lua2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/lua2/'
TAGS: lang=lua2 slot=t14-table-unions-any-arm surface=table wave=secondary

## THE REPOSITORY

mas-bandwidth/schema — in the clean-room schema workspace. The `lua2` target is the clean-room Lua 5.4 target of the schema compiler, built only from the four standard documents (`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`), gated behind the build tag `schema_leg_lua2` in package `internal/codegen/lua2` (docs/PORT-LUA2.md). The foundation is already carried — `bool` and the bare `uint8..uint64` packet and Form-1 table framing — and all 36 slots are pre-wired as stubs. This slot's four files exist and await this brief.

This slot proves the table wire; it is one of the self-contained emit + runtime + test + carry-registration units named `t14-table-unions-any-arm`.

## THE STANDARD

docs/PORT-LUA2.md restates the wire contract as steps for the packet and the table forms; where the two disagree the standard is the law and the port page is the bug. For this slot the law is:

- docs/SPEC-TABLES.md §3 (the wire, unions, any arm).
- Any-arm payloads decoded by their own rules at the table position.
- Unknown arms follow the case's report class (unknown retained vs refused), never a guess.

Hardcode no fixture bytes: every golden is read from its corpus file and compared against the emitted unit's output (bytes, bit count, report verdict or pinned text), never re-pinned under an unchanged schema and never spelled out as a constant.

## THE TASK

Wire the `t14-table-unions-any-arm` slot end to end, in the four files named in PATHS:

- `internal/codegen/lua2/slot_t14-table-unions-any-arm.go` — the emitter source; the hook `registerSlot("t14-table-unions-any-arm")` already runs and the slot is unimplemented at base, so this file fills in the construct's emit path.
- `internal/codegen/lua2/runtime/slot_t14-table-unions-any-arm.lua` — the slot's runtime module, emitted beside the unit; currently a stub comment.
- `internal/codegen/lua2/slot_t14-table-unions-any-arm_test.go` — the oracle: `TestSlot_Lua2_T14TableUnionsAnyArm` and `TestSlot_Lua2_T14TableUnionsAnyArmNegativeControl`.
- `compiler/carries_lua2_t14-table-unions-any-arm.go` — calls `registerCarried("lua2", …)` for each SPEC-TABLES.md §2 construct the slot's codec brings online.

Corpus vectors: tables/arms; conformance union report rows.

Positive round-trip: compile the fixture schema, emit Lua with `Generate`, run it through the `lua2run` harness, and require the bytes, the bit count, the report verdict or the written text to match the standard's oracle.

Refusals: unknown tag where report says refused; wrong arm body under kept tag.

`NegativeControl`: Swap another arm's body under a kept tag; must not accept as the named arm. The guard behind it must turn the test red when removed.

## PUBLIC TEXT

Technical description only. table unions with any-arm: any-arm payloads decoded by their own rules at the table position, and unknown arms following the case's report class rather than a guess.

## REPORT

List the edited files in PATHS. Verify DONE-WHEN is green. This brief is one of the 36 rendered slot briefs in docs/briefs/lua2/.
