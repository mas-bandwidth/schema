tier: pro
PATHS: internal/codegen/rust2/slot_t19-table-retain-unknown.go, internal/codegen/rust2/runtime/slot_t19-table-retain-unknown.rs, internal/codegen/rust2/slot_t19-table-retain-unknown_test.go, compiler/carries_rust2_t19-table-retain-unknown.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T19TableRetainUnknown(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t19-table-retain-unknown surface=table wave=secondary

# t19-table-retain-unknown — Table retain-unknown

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t19-table-retain-unknown` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` (retain-unknown; conformance retain rows): unknown content is retained byte-exact for rewrite where the case says retain, the LoadReport states retained/retain_lost honestly, and a refused second read leaves the first value alone (the before/after saves are the oracle). Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT19TableRetainUnknown` in `internal/codegen/rust2/slot_t19-table-retain-unknown.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t19-table-retain-unknown.rs`, compiled beside the crate-free runtime.
- Corpus vectors: `testdata/conformance/tables` retain/, retain-refusal `*.before.bin`/`.after.bin`, and retain-refusal-owed.txt.
- Positive round-trip: read a retain case and rewrite it byte-exact, with unknown content carried.
- Refusals: a refused second read that moves retained bytes; unknown bytes dropped on rewrite.
- NegativeControl: apply retain-refusal and diff the save against `.after.bin`.
- Prove `TestSlot_Rust2_T19TableRetainUnknown` and `TestSlot_Rust2_T19TableRetainUnknownNegativeControl` both go green.

## PUBLIC TEXT

The `t19-table-retain-unknown` slot of the rust2 backend renders Table retain-unknown for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t19-table-retain-unknown` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
