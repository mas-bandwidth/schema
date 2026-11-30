tier: pro
PATHS: internal/codegen/go2/slot_f03-block-form.go, internal/codegen/go2/runtime/slot_f03-block-form.go.tmpl, internal/codegen/go2/slot_f03-block-form_test.go, compiler/carries_go2_f03-block-form.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_go2 -v -count=1 -run "^TestSlot_Go2_F03BlockForm(|NegativeControl)$" ./internal/codegen/go2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_go2 -v -count=1 -run "^TestSlot_Go2_F03BlockForm(|NegativeControl)$" ./internal/codegen/go2/'
TAGS: lang=go2 slot=f03-block-form surface=fixed wave=secondary

# f03-block-form

## THE REPOSITORY

The clean-room schema workspace. The `go2` target is declared in
`compiler/target_go2.go` behind `//go:build schema_leg_go2`, and its emitter
lives in package `internal/codegen/go2`. This slot is one of the 36 pre-wired
slots in `docs/PORT-GO2.md` "THE SLOTS"; its four files already exist as stubs
from the slot-stubs pass:

- `internal/codegen/go2/slot_f03-block-form.go` — the emitter/carrier hook, registered
  in the slot registry and `unimplemented` at base;
- `internal/codegen/go2/runtime/slot_f03-block-form.go.tmpl` — the embedded runtime
  template, rendered into every `go2run` module;
- `internal/codegen/go2/slot_f03-block-form_test.go` — `TestSlot_Go2_F03BlockForm` and its
  `NegativeControl`, both `t.Parallel`, failing with
  `t.Fatalf("unimplemented: go2-f03-block-form")` at base;
- `compiler/carries_go2_f03-block-form.go` — the carry-registration stub, empty at base.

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

The spec sections this slot implements: docs/SPEC-TABLES.md §19 (the block form); docs/FIXED-FORM-ALGORITHM.md §2 (the framings).

The oracle for this slot is the fixed form's own: read a fixture (or a block/cook `.dump`) and write it back byte-identical, and make every named refusal refuse with nothing further decoded. Do NOT hardcode fixture bytes, layout hashes, offsets, or dump contents into the emitted code or the runtime — load them from `testdata/`, `tables/`, and the conformance corpus and compare against the pinned oracle files; the only constants that may be spelled are a width or offset the schema's own declaration states.

## THE TASK

The exact hook is `internal/codegen/go2/slot_f03-block-form.go` (registered slot name
`f03-block-form`), the runtime file is
`internal/codegen/go2/runtime/slot_f03-block-form.go.tmpl`, and the test is
`internal/codegen/go2/slot_f03-block-form_test.go` holding
`TestSlot_Go2_F03BlockForm` plus `TestSlot_Go2_F03BlockFormNegativeControl`.

- Rows in blocks; block/<name>.dump is the canonical row-dump oracle.
- Row pitch/count checks refuse before any row reads. NEEDS: zig-f01-fixed-form-core.

Corpus: tables/block; testdata/conformance/tables block/*.dump.

Positive round-trip: read the slot's fixture and write it back; the bytes (and
the `.bits` count, on the packet surface) must be identical, with every field
reconstructed at its settled value.

Refusals: row count above capacity; one byte inside a row.

NegativeControl: Change one byte inside a block row in temp copy; dump comparison goes red.

## PUBLIC TEXT

Implement the `f03-block-form` slot of the clean-room `go2` target. Replace the
pre-wired `unimplemented` hook in `slot_f03-block-form.go` with real emitted-code
logic, render the runtime in `runtime/slot_f03-block-form.go.tmpl`, and make
`TestSlot_Go2_F03BlockForm` plus its `NegativeControl` pass against the shared
standard's fixtures. The slot is standalone; it needs no other slot. Technical
description only, in the clean-room schema workspace; list the edited files in
PATHS.

## REPORT

Report the slot implemented and both test functions green under the `TEST`
command, confirm `DONE-WHEN` exits 0, and list the edited files in PATHS.
