tier: pro
PATHS: internal/codegen/c2/slot_t01-table-scalars.go, internal/codegen/c2/runtime/slot_t01-table-scalars.h, internal/codegen/c2/slot_t01-table-scalars_test.go, compiler/carries_c2_t01-table-scalars.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_T01TableScalars(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_T01TableScalars(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=t01-table-scalars surface=table wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_t01-table-scalars.go`, the C runtime header `runtime/slot_t01-table-scalars.h`, the harness test `slot_t01-table-scalars_test.go`, and the compiler registration `compiler/carries_c2_t01-table-scalars.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/SPEC-TABLES.md §3 (the wire) and §4 (versioning, and the one read — the LoadReport verdict); testdata/conformance/tables/FORMAT.md. This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- Table fields carry per-field references on the table wire (never the packet layout); follow §3 exactly.
- Read produces the §4 verdict (read/refused); reports.txt rows are the expectation.
- A refused case decodes nothing further; no partial value.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_t01-table-scalars.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for scalar table fields as per-field references on the table wire, decoding to the §4 verdict and refusing a bad case with no partial value. The C runtime it calls is `internal/codegen/c2/runtime/slot_t01-table-scalars.h`: the form-byte and node-table decode against §3, producing the §4 verdict (read/refused) and refusing a wire-damaged instance outright. The harness test is `internal/codegen/c2/slot_t01-table-scalars_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_t01-table-scalars.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: tables/scalars; testdata/conformance/tables MANIFEST instance/report rows for scalar units.

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): wire-refused instance must stay refused; accepted where report says refused.

NegativeControl: Flip one byte of a scalars wire in a temp copy; verdict becomes refused, never clamped.

## PUBLIC TEXT

per-field references on the table wire; the §4 verdict. Table fields carry per-field references on the table wire (never the packet layout); follow §3 exactly.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_T01TableScalars(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

