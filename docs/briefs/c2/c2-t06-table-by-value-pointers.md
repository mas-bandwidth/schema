tier: pro
PATHS: internal/codegen/c2/slot_t06-table-by-value-pointers.go, internal/codegen/c2/runtime/slot_t06-table-by-value-pointers.h, internal/codegen/c2/slot_t06-table-by-value-pointers_test.go, compiler/carries_c2_t06-table-by-value-pointers.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_T06TableByValuePointers(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_T06TableByValuePointers(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=t06-table-by-value-pointers surface=table wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_t06-table-by-value-pointers.go`, the C runtime header `runtime/slot_t06-table-by-value-pointers.h`, the harness test `slot_t06-table-by-value-pointers_test.go`, and the compiler registration `compiler/carries_c2_t06-table-by-value-pointers.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/SPEC-TABLES.md §3 (the wire, pointers) and §3.1 (pointers on the wire: a flat node table). This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- References name id-table slots, never invented byte offsets.
- Dangling or wrong-kind references refuse; target decoded at its table position.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_t06-table-by-value-pointers.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for by-value pointer fields whose references name id-table slots, refusing dangling or wrong-kind references and decoding the target at its table position. The C runtime it calls is `internal/codegen/c2/runtime/slot_t06-table-by-value-pointers.h`: the id-table resolution path that refuses a reference past the id-table end or of the wrong kind, never inventing a byte offset. The harness test is `internal/codegen/c2/slot_t06-table-by-value-pointers_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_t06-table-by-value-pointers.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: tables/pointers.

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): reference past id table end; wrong-kind reference.

NegativeControl: Point a reference past the id table in a temp copy; refused.

## PUBLIC TEXT

references name id-table slots, never invented offsets. References name id-table slots, never invented byte offsets.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_T06TableByValuePointers(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

