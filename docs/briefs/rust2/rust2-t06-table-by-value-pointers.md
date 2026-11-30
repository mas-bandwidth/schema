tier: pro
PATHS: internal/codegen/rust2/slot_t06-table-by-value-pointers.go, internal/codegen/rust2/runtime/slot_t06-table-by-value-pointers.rs, internal/codegen/rust2/slot_t06-table-by-value-pointers_test.go, compiler/carries_rust2_t06-table-by-value-pointers.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T06TableByValuePointers(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T06TableByValuePointers(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t06-table-by-value-pointers surface=table wave=secondary

# t06-table-by-value-pointers — Table by-value pointers

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t06-table-by-value-pointers` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §3 (pointers): references name id-table slots, never invented byte offsets; dangling or wrong-kind references refuse, and the target decodes at its table position. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT06TableByValuePointers` in `internal/codegen/rust2/slot_t06-table-by-value-pointers.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t06-table-by-value-pointers.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/pointers` instances.
- Positive round-trip: resolve a by-value pointer through the id table and resave the target byte-exact.
- Refusals: a reference past the id-table end; a wrong-kind reference.
- NegativeControl: point a reference past the id table in a temp copy; refused.
- Prove `TestSlot_Rust2_T06TableByValuePointers` and `TestSlot_Rust2_T06TableByValuePointersNegativeControl` both go green.

## PUBLIC TEXT

The `t06-table-by-value-pointers` slot of the rust2 backend renders Table by-value pointers for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t06-table-by-value-pointers` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
