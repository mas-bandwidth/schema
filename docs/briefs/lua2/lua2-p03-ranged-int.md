tier: pro
PATHS: internal/codegen/lua2/slot_p03-ranged-int.go, internal/codegen/lua2/runtime/slot_p03-ranged-int.lua, internal/codegen/lua2/slot_p03-ranged-int_test.go, compiler/carries_lua2_p03-ranged-int.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_P03RangedInt(|NegativeControl)$" ./internal/codegen/lua2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_P03RangedInt(|NegativeControl)$" ./internal/codegen/lua2/'
TAGS: lang=lua2 slot=p03-ranged-int surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema — in the clean-room schema workspace. The `lua2` target is the clean-room Lua 5.4 target of the schema compiler, built only from the four standard documents (`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`), gated behind the build tag `schema_leg_lua2` in package `internal/codegen/lua2` (docs/PORT-LUA2.md). The foundation is already carried — `bool` and the bare `uint8..uint64` packet and Form-1 table framing — and all 36 slots are pre-wired as stubs. This slot's four files exist and await this brief.

This slot proves the packet wire; it is one of the self-contained emit + runtime + test + carry-registration units named `p03-ranged-int`.

## THE STANDARD

docs/PORT-LUA2.md restates the wire contract as steps for the packet and the table forms; where the two disagree the standard is the law and the port page is the bug. For this slot the law is:

- docs/SPEC.md §4.3 (field types and their wire encodings); docs/PACKET-WIRE-ALGORITHM.md §2.1 (bits_required), §2.4 (WRITE_SCALAR), §3.2 (GET_RANGED).
- bits_required = 0 iff min==max else bitlen(max-min), in the range's own width.
- Write offset = unsigned(value)-unsigned(min) via PUT_GROUPS32, low group first.
- Read refuses iff offset > unsigned(max)-unsigned(min); reject, never clamp.
- Unsigned domain end to end (ranges crossing zero, spans > 2^31). Degenerate range: zero bits, failed stream still refuses.

Hardcode no fixture bytes: every golden is read from its corpus file and compared against the emitted unit's output (bytes, bit count, report verdict or pinned text), never re-pinned under an unchanged schema and never spelled out as a constant.

## THE TASK

Wire the `p03-ranged-int` slot end to end, in the four files named in PATHS:

- `internal/codegen/lua2/slot_p03-ranged-int.go` — the emitter source; the hook `registerSlot("p03-ranged-int")` already runs and the slot is unimplemented at base, so this file fills in the construct's emit path.
- `internal/codegen/lua2/runtime/slot_p03-ranged-int.lua` — the slot's runtime module, emitted beside the unit; currently a stub comment.
- `internal/codegen/lua2/slot_p03-ranged-int_test.go` — the oracle: `TestSlot_Lua2_P03RangedInt` and `TestSlot_Lua2_P03RangedIntNegativeControl`.
- `compiler/carries_lua2_p03-ranged-int.go` — calls `registerCarried("lua2", …)` for each SPEC-TABLES.md §2 construct the slot's codec brings online.

Corpus vectors: testdata/wire/bench_ints.bin/.bits; examples/Types.schema; examples/Degenerate.schema.

Positive round-trip: compile the fixture schema, emit Lua with `Generate`, run it through the `lua2run` harness, and require the bytes, the bit count, the report verdict or the written text to match the standard's oracle.

Refusals: all-ones offset above the span; ranged count outside [Min,N].

`NegativeControl`: Set every bit of a small ranged field (offset above span) in temp copy; read must refuse. The guard behind it must turn the test red when removed.

## PUBLIC TEXT

Technical description only. ranged integers: offset = value-min in the unsigned domain via PUT_GROUPS32 (low group first), with the reader refusing any offset above the span and never clamping.

## REPORT

List the edited files in PATHS. Verify DONE-WHEN is green. This brief is one of the 36 rendered slot briefs in docs/briefs/lua2/.
