tier: pro
PATHS: internal/codegen/c2/slot_f01-fixed-form-core.go, internal/codegen/c2/runtime/slot_f01-fixed-form-core.h, internal/codegen/c2/slot_f01-fixed-form-core_test.go, compiler/carries_c2_f01-fixed-form-core.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=f01-fixed-form-core surface=fixed wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_f01-fixed-form-core.go`, the C runtime header `runtime/slot_f01-fixed-form-core.h`, the harness test `slot_f01-fixed-form-core_test.go`, and the compiler registration `compiler/carries_c2_f01-fixed-form-core.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/FIXED-FORM-ALGORITHM.md §1–§4 (fixed-form core) and the fixed vector reference under `internal/fixedvector`. This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- Fixed layout: fields at settled offsets in layout order through the fixed frame skeleton.
- Layout identity from the unit's lock/lineage, never from wire bytes; unheld layouts refuse.
- This slot is the base the other fixed slots build on.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_f01-fixed-form-core.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for the fixed frame skeleton: fields at settled offsets in layout order, with layout identity taken from the unit's lock/lineage and never reconstructed from wire bytes. The C runtime it calls is `internal/codegen/c2/runtime/slot_f01-fixed-form-core.h`: the one-path fixed reader machinery's core plan ops and the guard chain that refuses an unheld layout before a single record byte. The harness test is `internal/codegen/c2/slot_f01-fixed-form-core_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_f01-fixed-form-core.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: internal/fixedvector vectors; `tables/block` fixed instances.

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): layout identity not in lock; frame truncated one byte.

NegativeControl: Truncate a fixed frame in a temp copy; refused, never zero-filled.

## PUBLIC TEXT

fixed layout at settled offsets; layout identity from the lock, never the wire. Fixed layout: fields at settled offsets in layout order through the fixed frame skeleton.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

