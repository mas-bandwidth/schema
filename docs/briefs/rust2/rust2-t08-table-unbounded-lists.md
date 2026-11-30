tier: pro
PATHS: internal/codegen/rust2/slot_t08-table-unbounded-lists.go, internal/codegen/rust2/runtime/slot_t08-table-unbounded-lists.rs, internal/codegen/rust2/slot_t08-table-unbounded-lists_test.go, compiler/carries_rust2_t08-table-unbounded-lists.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T08TableUnboundedLists(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T08TableUnboundedLists(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t08-table-unbounded-lists surface=table wave=secondary

# t08-table-unbounded-lists — Table unbounded lists

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t08-table-unbounded-lists` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §3 (lists): count-then-elements, with the count bounded by the declared limit before allocation, so hostile counts refuse and never allocate toward them. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT08TableUnboundedLists` in `internal/codegen/rust2/slot_t08-table-unbounded-lists.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t08-table-unbounded-lists.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/lists` and `tables/widelist` instances.
- Positive round-trip: read an unbounded list and resave it byte-exact.
- Refusals: a count of limit+1; a count exceeding the remaining bytes.
- NegativeControl: write a count of limit+1 in a temp copy; refused without allocating.
- Prove `TestSlot_Rust2_T08TableUnboundedLists` and `TestSlot_Rust2_T08TableUnboundedListsNegativeControl` both go green.

## PUBLIC TEXT

The `t08-table-unbounded-lists` slot of the rust2 backend renders Table unbounded lists for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t08-table-unbounded-lists` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
