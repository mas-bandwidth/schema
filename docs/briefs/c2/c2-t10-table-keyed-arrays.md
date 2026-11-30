tier: pro
PATHS: internal/codegen/c2/slot_t10-table-keyed-arrays.go, internal/codegen/c2/runtime/slot_t10-table-keyed-arrays.h, internal/codegen/c2/slot_t10-table-keyed-arrays_test.go, compiler/carries_c2_t10-table-keyed-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=t10-table-keyed-arrays surface=table wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_t10-table-keyed-arrays.go`, the C runtime header `runtime/slot_t10-table-keyed-arrays.h`, the harness test `slot_t10-table-keyed-arrays_test.go`, and the compiler registration `compiler/carries_c2_t10-table-keyed-arrays.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/SPEC-TABLES.md §3.2 (enum-keyed arrays on the wire: slots by name). This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- Kind 16. N is the number of slots present. Each present slot is a triple: key reference (the variant's fnv1a64 name hash), L, then L bytes of element.
- Placed by that key. Wire order is not compared to the reader's enum ordinal. An unknown key is skipped by its L. A slot the writer did not send keeps its default.
- A repeated key refuses the load (wire_damaged). A key reference of 0 refuses the load (wire_damaged). Kind 14 read as kind 16, or the reverse, is kind_mismatch.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_t10-table-keyed-arrays.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for keyed arrays (kind 16): key reference (fnv1a64 name hash), L, then L bytes of element, placed by key with unknown keys skipped by L and unsent slots holding their default. The C runtime it calls is `internal/codegen/c2/runtime/slot_t10-table-keyed-arrays.h`: the keyed-array decode: key-reference 0 refuses, a repeated key refuses (wire_damaged), and kind 14 vs kind 16 is kind_mismatch. The harness test is `internal/codegen/c2/slot_t10-table-keyed-arrays_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_t10-table-keyed-arrays.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: tables/maps, tables/stream.

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): key reference 0; repeated key; kind 14 where kind 16 is declared.

NegativeControl: Duplicate a key in a temp copy where refused; read refuses.

## PUBLIC TEXT

key+element pairs in declared order. Kind 16. N is the number of slots present. Each present slot is a triple: key reference (the variant's fnv1a64 name hash), L, then L bytes of element.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

