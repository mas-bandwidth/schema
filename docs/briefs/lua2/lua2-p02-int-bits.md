tier: pro
PATHS: internal/codegen/lua2/slot_p02-int-bits.go, internal/codegen/lua2/runtime/slot_p02-int-bits.lua, internal/codegen/lua2/slot_p02-int-bits_test.go, compiler/carries_lua2_p02-int-bits.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_P02IntBits(|NegativeControl)$" ./internal/codegen/lua2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_P02IntBits(|NegativeControl)$" ./internal/codegen/lua2/'
TAGS: lang=lua2 slot=p02-int-bits surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema — in the clean-room schema workspace. The `lua2` target is the clean-room Lua 5.4 target of the schema compiler, built only from the four standard documents (`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`), gated behind the build tag `schema_leg_lua2` in package `internal/codegen/lua2` (docs/PORT-LUA2.md). The foundation is already carried — `bool` and the bare `uint8..uint64` packet and Form-1 table framing — and all 36 slots are pre-wired as stubs. This slot's four files exist and await this brief.

This slot proves the packet wire; it is one of the self-contained emit + runtime + test + carry-registration units named `p02-int-bits`.

## THE STANDARD

docs/PORT-LUA2.md restates the wire contract as steps for the packet and the table forms; where the two disagree the standard is the law and the port page is the bug. For this slot the law is:

- docs/SPEC.md §4.3 (field types and their wire encodings), §4.6 (shape checks); docs/PACKET-WIRE-ALGORITHM.md §1.1 (PUT_BITS and GET_BITS), §1.4 (groups wider than 32), §2.4 (WRITE_SCALAR).
- bits(N): PUT_VALUE(value,N), N in [1,64]; wider than 32 splits low-32 first.
- bare intN/uintN: exactly N raw bits; signed casts to same-width unsigned first (sign-extension corrupts).
- bool: one bit. Exhaustion mid-field refuses (bits_read+n <= 8*num_bytes checked first).
- PUT_BITS/GET_BITS width is [1,32]; degenerate widths emit no call.

Hardcode no fixture bytes: every golden is read from its corpus file and compared against the emitted unit's output (bytes, bit count, report verdict or pinned text), never re-pinned under an unchanged schema and never spelled out as a constant.

## THE TASK

Wire the `p02-int-bits` slot end to end, in the four files named in PATHS:

- `internal/codegen/lua2/slot_p02-int-bits.go` — the emitter source; the hook `registerSlot("p02-int-bits")` already runs and the slot is unimplemented at base, so this file fills in the construct's emit path.
- `internal/codegen/lua2/runtime/slot_p02-int-bits.lua` — the slot's runtime module, emitted beside the unit; currently a stub comment.
- `internal/codegen/lua2/slot_p02-int-bits_test.go` — the oracle: `TestSlot_Lua2_P02IntBits` and `TestSlot_Lua2_P02IntBitsNegativeControl`.
- `compiler/carries_lua2_p02-int-bits.go` — calls `registerCarried("lua2", …)` for each SPEC-TABLES.md §2 construct the slot's codec brings online.

Corpus vectors: examples/Wire.schema (bits 9/33/64); testdata/wire/probebits.bin/.bits; bench_bits.bin/.bits.

Positive round-trip: compile the fixture schema, emit Lua with `Generate`, run it through the `lua2run` harness, and require the bytes, the bit count, the report verdict or the written text to match the standard's oracle.

Refusals: truncated final byte; write value not fitting declared width.

`NegativeControl`: Truncate probebits by one byte in temp copy; reads past the end must refuse. The guard behind it must turn the test red when removed.

## PUBLIC TEXT

Technical description only. integer and bits primitives: bits(N) via PUT_VALUE, bare intN/uintN as exactly N raw bits (signed cast to same-width unsigned first), and bool as one bit, refusing exhaustion mid-field.

## REPORT

List the edited files in PATHS. Verify DONE-WHEN is green. This brief is one of the 36 rendered slot briefs in docs/briefs/lua2/.
