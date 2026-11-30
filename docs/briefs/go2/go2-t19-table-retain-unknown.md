tier: pro
PATHS: internal/codegen/go2/slot_t19-table-retain-unknown.go, internal/codegen/go2/runtime/slot_t19-table-retain-unknown.go.tmpl, internal/codegen/go2/slot_t19-table-retain-unknown_test.go, compiler/carries_go2_t19-table-retain-unknown.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_go2 -v -count=1 -run "^TestSlot_Go2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/go2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_go2 -v -count=1 -run "^TestSlot_Go2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/go2/'
TAGS: lang=go2 slot=t19-table-retain-unknown surface=table wave=secondary

# t19-table-retain-unknown

## THE REPOSITORY

The clean-room schema workspace. The `go2` target is declared in
`compiler/target_go2.go` behind `//go:build schema_leg_go2`, and its emitter
lives in package `internal/codegen/go2`. This slot is one of the 36 pre-wired
slots in `docs/PORT-GO2.md` "THE SLOTS"; its four files already exist as stubs
from the slot-stubs pass:

- `internal/codegen/go2/slot_t19-table-retain-unknown.go` — the emitter/carrier hook, registered
  in the slot registry and `unimplemented` at base;
- `internal/codegen/go2/runtime/slot_t19-table-retain-unknown.go.tmpl` — the embedded runtime
  template, rendered into every `go2run` module;
- `internal/codegen/go2/slot_t19-table-retain-unknown_test.go` — `TestSlot_Go2_T19TableRetainUnknown` and its
  `NegativeControl`, both `t.Parallel`, failing with
  `t.Fatalf("unimplemented: go2-t19-table-retain-unknown")` at base;
- `compiler/carries_go2_t19-table-retain-unknown.go` — the carry-registration stub, empty at base.

`go2run` (`docs/PORT-GO2.md` "THE HARNESS") writes a standalone temporary Go
module, renders the embedded runtime templates, and runs `go test -count=1
./...` under a 60-second timeout, so a slot proves its emitted module builds
with zero external dependencies.

## THE STANDARD

Work strictly from `docs/PORT-GO2.md` and the shared standard only: `docs/SPEC.md`,
`docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md`, and
`docs/FIXED-FORM-ALGORITHM.md` — never from another `internal/codegen/*/`
directory or from `generated/`. The contract must not drift; the shape may
(`docs/PACKET-WIRE-ALGORITHM.md` §8, `docs/FIXED-FORM-ALGORITHM.md` §7).

The spec sections this slot implements: docs/SPEC-TABLES.md (retain-unknown); conformance retain rows.

The oracle is `docs/PACKET-WIRE-ALGORITHM.md` §6: read a fixture and write it back byte-identical with its `.bits` count, and make every named refusal refuse with nothing further decoded. Do NOT hardcode fixture bytes or bit counts into the emitted code or the runtime — load them from `testdata/` and the conformance corpus and compare against the paired `.bits`/`.json`/report oracles; the only constants that may be spelled are a width or range the schema's own declaration states.

## THE TASK

The exact hook is `internal/codegen/go2/slot_t19-table-retain-unknown.go` (registered slot name
`t19-table-retain-unknown`), the runtime file is
`internal/codegen/go2/runtime/slot_t19-table-retain-unknown.go.tmpl`, and the test is
`internal/codegen/go2/slot_t19-table-retain-unknown_test.go` holding
`TestSlot_Go2_T19TableRetainUnknown` plus `TestSlot_Go2_T19TableRetainUnknownNegativeControl`.

- Unknown content retained byte-exact for rewrite where the case says retain; LoadReport states retained/retain_lost honestly.
- Refused second read leaves the first value alone (before/after saves are the oracle).

Corpus: testdata/conformance/tables retain/, retain-refusal/*.before.bin/.after.bin, retain-refusal-owed.txt.

Positive round-trip: read the slot's fixture and write it back; the bytes (and
the `.bits` count, on the packet surface) must be identical, with every field
reconstructed at its settled value.

Refusals: refused second read moves retained bytes; unknown bytes dropped on rewrite.

NegativeControl: Apply retain-refusal and diff the save against .after.bin.

## PUBLIC TEXT

Implement the `t19-table-retain-unknown` slot of the clean-room `go2` target. Replace the
pre-wired `unimplemented` hook in `slot_t19-table-retain-unknown.go` with real emitted-code
logic, render the runtime in `runtime/slot_t19-table-retain-unknown.go.tmpl`, and make
`TestSlot_Go2_T19TableRetainUnknown` plus its `NegativeControl` pass against the shared
standard's fixtures. The slot is standalone; it needs no other slot. Technical
description only, in the clean-room schema workspace; list the edited files in
PATHS.

## REPORT

Report the slot implemented and both test functions green under the `TEST`
command, confirm `DONE-WHEN` exits 0, and list the edited files in PATHS.
