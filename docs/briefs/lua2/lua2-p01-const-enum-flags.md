tier: pro
PATHS: internal/codegen/lua2/slot_p01-const-enum-flags.go, internal/codegen/lua2/runtime/slot_p01-const-enum-flags.lua, internal/codegen/lua2/slot_p01-const-enum-flags_test.go, compiler/carries_lua2_p01-const-enum-flags.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/lua2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/lua2/'
TAGS: lang=lua2 slot=p01-const-enum-flags surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema — in the clean-room schema workspace. The `lua2` target is the clean-room Lua 5.4 target of the schema compiler, built only from the four standard documents (`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`), gated behind the build tag `schema_leg_lua2` in package `internal/codegen/lua2` (docs/PORT-LUA2.md). The foundation is already carried — `bool` and the bare `uint8..uint64` packet and Form-1 table framing — and all 36 slots are pre-wired as stubs. This slot's four files exist and await this brief.

This slot proves the packet wire; it is one of the self-contained emit + runtime + test + carry-registration units named `p01-const-enum-flags`.

## THE STANDARD

docs/PORT-LUA2.md restates the wire contract as steps for the packet and the table forms; where the two disagree the standard is the law and the port page is the bug. For this slot the law is:

- docs/SPEC.md §4.8 (unions), §4.10 (declined constructs); docs/PACKET-WIRE-ALGORITHM.md §2.2 (WRITE_ITEM), §2.4 (WRITE_SCALAR).
- const(V,N): emit V in exactly N bits; reader refuses any value != V.
- reserved(N): emit 0; reader refuses any nonzero reserved bit.
- enum: PUT_RANGED(ordinal,0,Max) with Max = variant count (None=0, dense from 1); reader GET_RANGED so every value names a variant.
- flags: W raw bits (W = variant count or widened max); every pattern legal on read; writer asserts value < 2^W when W<64.
- Field-order items in the bit stream: no ids, no padding unless schema writes align.

Hardcode no fixture bytes: every golden is read from its corpus file and compared against the emitted unit's output (bytes, bit count, report verdict or pinned text), never re-pinned under an unchanged schema and never spelled out as a constant.

## THE TASK

Wire the `p01-const-enum-flags` slot end to end, in the four files named in PATHS:

- `internal/codegen/lua2/slot_p01-const-enum-flags.go` — the emitter source; the hook `registerSlot("p01-const-enum-flags")` already runs and the slot is unimplemented at base, so this file fills in the construct's emit path.
- `internal/codegen/lua2/runtime/slot_p01-const-enum-flags.lua` — the slot's runtime module, emitted beside the unit; currently a stub comment.
- `internal/codegen/lua2/slot_p01-const-enum-flags_test.go` — the oracle: `TestSlot_Lua2_P01ConstEnumFlags` and `TestSlot_Lua2_P01ConstEnumFlagsNegativeControl`.
- `compiler/carries_lua2_p01-const-enum-flags.go` — calls `registerCarried("lua2", …)` for each SPEC-TABLES.md §2 construct the slot's codec brings online.

Corpus vectors: examples/Wire.schema; testdata/wire/probe_header.bin/.bits; probearray.bin (Weapon enum); shipcreate_flags.bin.

Positive round-trip: compile the fixture schema, emit Lua with `Generate`, run it through the `lua2run` harness, and require the bytes, the bit count, the report verdict or the written text to match the standard's oracle.

Refusals: const mismatch in probe_header; nonzero reserved bits; enum ordinal above variant count in headroom.

`NegativeControl`: Flip one const bit in a probe_header temp copy; the read must refuse. The guard behind it must turn the test red when removed.

## PUBLIC TEXT

Technical description only. the packet's const/enum/flags primitives: const(V,N) and reserved(N) refused on any mismatch, enums as PUT_RANGED/GET_RANGED over their ordinal, flags as raw bits with no padding unless the schema writes align.

## REPORT

List the edited files in PATHS. Verify DONE-WHEN is green. This brief is one of the 36 rendered slot briefs in docs/briefs/lua2/.
