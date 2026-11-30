tier: pro
PATHS: internal/codegen/rust2/slot_t10-table-keyed-arrays.go, internal/codegen/rust2/runtime/slot_t10-table-keyed-arrays.rs, internal/codegen/rust2/slot_t10-table-keyed-arrays_test.go, compiler/carries_rust2_t10-table-keyed-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T10TableKeyedArrays(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t10-table-keyed-arrays surface=table wave=secondary

# t10-table-keyed-arrays — Table keyed arrays

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t10-table-keyed-arrays` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §3.2: kind 16, where N is the number of slots present and each present slot is a triple — key reference (the variant's fnv1a64 name hash), L, then L bytes of element — placed by that key; wire order is not compared to the reader's enum ordinal, an unknown key is skipped by its L, and a slot the writer did not send keeps its default; a repeated key refuses the load (`wire_damaged`), a key reference of 0 refuses the load (`wire_damaged`), and kind 14 read as kind 16 (or the reverse) is `kind_mismatch`. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT10TableKeyedArrays` in `internal/codegen/rust2/slot_t10-table-keyed-arrays.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t10-table-keyed-arrays.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/maps` and `tables/stream` instances.
- Positive round-trip: read a keyed array, place each slot by its key, and resave it byte-exact.
- Refusals: a key reference of 0; a repeated key; kind 14 where kind 16 is declared.
- NegativeControl: duplicate a key in a temp copy where refused; the read refuses.
- Prove `TestSlot_Rust2_T10TableKeyedArrays` and `TestSlot_Rust2_T10TableKeyedArraysNegativeControl` both go green.

## PUBLIC TEXT

The `t10-table-keyed-arrays` slot of the rust2 backend renders Table keyed arrays for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t10-table-keyed-arrays` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
