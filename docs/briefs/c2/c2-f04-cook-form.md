tier: pro
PATHS: internal/codegen/c2/slot_f04-cook-form.go, internal/codegen/c2/runtime/slot_f04-cook-form.h, internal/codegen/c2/slot_f04-cook-form_test.go, compiler/carries_c2_f04-cook-form.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_F04CookForm(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_F04CookForm(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=f04-cook-form surface=fixed wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_f04-cook-form.go`, the C runtime header `runtime/slot_f04-cook-form.h`, the harness test `slot_f04-cook-form_test.go`, and the compiler registration `compiler/carries_c2_f04-cook-form.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/SPEC-TABLES.md §7 (the cooked form) and docs/FIXED-FORM-ALGORITHM.md §2 (the file and the framings). This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- Cook framing (little-endian SCHMCOOK class) and canonical node dump; `cook/<case>.dump` is the oracle.
- Cook-write endian files reproduced byte-exactly per order.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_f04-cook-form.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for the cook framing (little-endian SCHMCOOK class) and the canonical node dump, reproducing cook-write endian files byte-exactly per order. The C runtime it calls is `internal/codegen/c2/runtime/slot_f04-cook-form.h`: the cook framing and canonical node-dump primitives, byte-exact in little-endian order. The harness test is `internal/codegen/c2/slot_f04-cook-form_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_f04-cook-form.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: conformance cook/<case>.dump, cook-write/<name>.

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): dump differs by one node; endian swap must not match LE file.

NegativeControl: Swap two input bytes in a temp copy; dump must differ.

## PUBLIC TEXT

cook framing (little-endian SCHMCOOK) and canonical node dump. Cook framing (little-endian SCHMCOOK class) and canonical node dump; `cook/<case>.dump` is the oracle.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_F04CookForm(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

