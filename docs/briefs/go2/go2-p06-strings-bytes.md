tier: pro
PATHS: internal/codegen/go2/slot_p06-strings-bytes.go, internal/codegen/go2/runtime/slot_p06-strings-bytes.go.tmpl, internal/codegen/go2/slot_p06-strings-bytes_test.go, compiler/carries_go2_p06-strings-bytes.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_go2 -v -count=1 -run "^TestSlot_Go2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/go2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_go2 -v -count=1 -run "^TestSlot_Go2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/go2/'
TAGS: lang=go2 slot=p06-strings-bytes surface=packet wave=secondary

# p06-strings-bytes

## THE REPOSITORY

The clean-room schema workspace. The `go2` target is declared in
`compiler/target_go2.go` behind `//go:build schema_leg_go2`, and its emitter
lives in package `internal/codegen/go2`. This slot is one of the 36 pre-wired
slots in `docs/PORT-GO2.md` "THE SLOTS"; its four files already exist as stubs
from the slot-stubs pass:

- `internal/codegen/go2/slot_p06-strings-bytes.go` — the emitter/carrier hook, registered
  in the slot registry and `unimplemented` at base;
- `internal/codegen/go2/runtime/slot_p06-strings-bytes.go.tmpl` — the embedded runtime
  template, rendered into every `go2run` module;
- `internal/codegen/go2/slot_p06-strings-bytes_test.go` — `TestSlot_Go2_P06StringsBytes` and its
  `NegativeControl`, both `t.Parallel`, failing with
  `t.Fatalf("unimplemented: go2-p06-strings-bytes")` at base;
- `compiler/carries_go2_p06-strings-bytes.go` — the carry-registration stub, empty at base.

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

The spec sections this slot implements: docs/SPEC.md §4.3 (field types), §5 (trust model); docs/PACKET-WIRE-ALGORITHM.md §1.3 (BYTES), §2.4 (WRITE_SCALAR), §3.3 (READ_FIELD / READ_SCALAR), §3.6 (string(N) content).

The oracle is `docs/PACKET-WIRE-ALGORITHM.md` §6: read a fixture and write it back byte-identical with its `.bits` count, and make every named refusal refuse with nothing further decoded. Do NOT hardcode fixture bytes or bit counts into the emitted code or the runtime — load them from `testdata/` and the conformance corpus and compare against the paired `.bits`/`.json`/report oracles; the only constants that may be spelled are a width or range the schema's own declaration states.

## THE TASK

The exact hook is `internal/codegen/go2/slot_p06-strings-bytes.go` (registered slot name
`p06-strings-bytes`), the runtime file is
`internal/codegen/go2/runtime/slot_p06-strings-bytes.go.tmpl`, and the test is
`internal/codegen/go2/slot_p06-strings-bytes_test.go` holding
`TestSlot_Go2_P06StringsBytes` plus `TestSlot_Go2_P06StringsBytesNegativeControl`.

- string(N)/bytes(N): PUT_RANGED(length,0,N) then PUT_BYTES with ALIGN inside the primitive; length 0 still aligns.
- Bulk [N]uint8 only at a proven byte boundary; counted arrays never bulk.
- Read: length outside [0,N] refuses; string then interior-0x00 check, then UTF-8 Table 3-7 (overlongs, surrogates, >10FFFF, 0xFE/0xFF refuse). bytes: neither check.
- Tail past used length never rewritten.

Corpus: examples/Wire.schema; testdata/wire/chat.bin/.bits; §6.4 string.txt (thirteen refusals) + bytes.txt.

Positive round-trip: read the slot's fixture and write it back; the bytes (and
the `.bits` count, on the packet surface) must be identical, with every field
reconstructed at its settled value.

Refusals: interior 0x00 in used bytes; overlong UTF-8 0xC0 0xAF; length one above N.

NegativeControl: Insert 0x00 into used string bytes in temp copy; refused as interior null.

## PUBLIC TEXT

Implement the `p06-strings-bytes` slot of the clean-room `go2` target. Replace the
pre-wired `unimplemented` hook in `slot_p06-strings-bytes.go` with real emitted-code
logic, render the runtime in `runtime/slot_p06-strings-bytes.go.tmpl`, and make
`TestSlot_Go2_P06StringsBytes` plus its `NegativeControl` pass against the shared
standard's fixtures. The slot is standalone; it needs no other slot. Technical
description only, in the clean-room schema workspace; list the edited files in
PATHS.

## REPORT

Report the slot implemented and both test functions green under the `TEST`
command, confirm `DONE-WHEN` exits 0, and list the edited files in PATHS.
