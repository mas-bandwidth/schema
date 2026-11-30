tier: pro
PATHS: internal/codegen/c2/slot_t17-table-defaults-renames.go, internal/codegen/c2/runtime/slot_t17-table-defaults-renames.h, internal/codegen/c2/slot_t17-table-defaults-renames_test.go, compiler/carries_c2_t17-table-defaults-renames.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/c2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/c2/'
TAGS: lang=c2 slot=t17-table-defaults-renames surface=table wave=secondary

## THE REPOSITORY

`mas-bandwidth/schema`, the clean-room C11 target `c2` under `//go:build schema_leg_c2`, package `internal/codegen/c2`. The slot's four files are pre-wired at the base — the Go emitter `slot_t17-table-defaults-renames.go`, the C runtime header `runtime/slot_t17-table-defaults-renames.h`, the harness test `slot_t17-table-defaults-renames_test.go`, and the compiler registration `compiler/carries_c2_t17-table-defaults-renames.go` — and at the base the emitter refuses this slot by name so no unrelated construct is blocked. This brief is the card for filling the slot in; it renders the slot's shared spec digest (`docs/briefs/SLOT-DIGESTS.md`) and the port spec (`docs/PORT-C2.md`) into the clean-room schema workspace.

## THE STANDARD

Implement strictly from `docs/PORT-C2.md` ("THE WIRE CONTRACT", "THE RUNTIME", "THE SLOTS", "THE HARNESS") and the cited specification: docs/SPEC-TABLES.md §2.10 (evolution, renaming is not a change), §3 (the wire), and §22.2 (the elision table); the packet-defaults corpus. This slot is one of the thirty-six pre-wired slots, so its four files are the only surface touched; no shared table is edited. The oracle is the fixture the cited spec names, never a hardcoded byte string: read the golden `.bin`/`.bits` files and compute every expected value, and do not paste fixture bytes into the test. The harness `c2run` compiles the emitted unit and the runtime together with `cc -std=c11 -O1 -Wall -Werror`, so the runtime and emitted C must compile clean, and every hostile count, length, tag or offset is refused by name before any destination byte is written.

The normative wire for this slot:

- Defaults initialize storage. A field is elided exactly per the §22.2 elision table (equal to its default, empty body, absent optional, null pointer, zero count, None union, as the row for its kind states); anything written rides in full, and present values win over defaults.
- Renames read under current name with the spec's lineage.

## THE TASK

Fill the slot's four pre-wired files so the harness proves it against its oracle. The exact Go hook is `internal/codegen/c2/slot_t17-table-defaults-renames.go` (package `c2`): the emitter walks `ir.Unit` and emits the C for defaults and renames: defaults initialize storage, a field elides exactly per the §22.2 elision table, and renames read under the current name with the spec's lineage. The C runtime it calls is `internal/codegen/c2/runtime/slot_t17-table-defaults-renames.h`: the default-elision decision against the §22.2 table and the rename path that reads a renamed field under its current name, never at its old position. The harness test is `internal/codegen/c2/slot_t17-table-defaults-renames_test.go`, which drives `c2run` over the slot's corpus and its negative control; the compiler registration is `compiler/carries_c2_t17-table-defaults-renames.go`, which `registerCarried` the constructs this slot lifts.

Corpus vectors: testdata/conformance/tables packet-defaults (sample-defaults, sample-empty, sample-short, zero-count, batch-defaults).

Positive round-trip: generate the unit, compile it clean, run it under the harness timeout, and read each golden then write it back — bytes and bit count identical, the §6 byte-oracle comparison.

Refusals (each red, never clamped): present field zeroed must shift later decodes (no elision); renamed field at old position.

NegativeControl: Corrupt one present field's kind byte in a temp copy; the verdict becomes a refusal and no later field decodes at a shifted offset.

## PUBLIC TEXT

defaults initialize and elide per §22.2; renames read under current name. Defaults initialize storage. A field is elided exactly per the §22.2 elision table (equal to its default, empty body, absent optional, null pointer, zero count, None union, as the row for its kind states); anything written rides in full, and present values win over defaults.

## REPORT

Green when the emitter produces the unit, `c2run` compiles it clean and runs it under the timeout, the oracle comparison matches, and the negative control goes red. `DONE-WHEN` and `TEST` are the same command: `go test -tags schema_leg_c2 -v -count=1 -run "^TestSlot_C2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/c2/`. The files changed are exactly the four listed in `PATHS`.

