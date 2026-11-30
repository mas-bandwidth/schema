tier: pro
PATHS: internal/codegen/rust2/slot_t07-table-fixed-counted-arrays.go, internal/codegen/rust2/runtime/slot_t07-table-fixed-counted-arrays.rs, internal/codegen/rust2/slot_t07-table-fixed-counted-arrays_test.go, compiler/carries_rust2_t07-table-fixed-counted-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T07TableFixedCountedArrays(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T07TableFixedCountedArrays(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t07-table-fixed-counted-arrays surface=table wave=secondary

# t07-table-fixed-counted-arrays — Table fixed and counted arrays

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t07-table-fixed-counted-arrays` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §3 (arrays): fixed arrays carry no count; counted arrays bound the count before iteration; and the tail past the used count keeps prior storage. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT07TableFixedCountedArrays` in `internal/codegen/rust2/slot_t07-table-fixed-counted-arrays.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t07-table-fixed-counted-arrays.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/lists` and `tables/stream` instances.
- Positive round-trip: read a fixed and a counted array and resave them byte-exact.
- Refusals: a count of max+1; a fixed array truncated by one element.
- NegativeControl: set a count to max+1 in a temp copy; refused before iterating.
- Prove `TestSlot_Rust2_T07TableFixedCountedArrays` and `TestSlot_Rust2_T07TableFixedCountedArraysNegativeControl` both go green.

## PUBLIC TEXT

The `t07-table-fixed-counted-arrays` slot of the rust2 backend renders Table fixed and counted arrays for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t07-table-fixed-counted-arrays` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
