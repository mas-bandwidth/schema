tier: pro
PATHS: internal/codegen/rust2/slot_t05-table-blobs.go, internal/codegen/rust2/runtime/slot_t05-table-blobs.rs, internal/codegen/rust2/slot_t05-table-blobs_test.go, compiler/carries_rust2_t05-table-blobs.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T05TableBlobs(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T05TableBlobs(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t05-table-blobs surface=table wave=secondary

# t05-table-blobs — Table blobs

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t05-table-blobs` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §3 (blobs): a blob is counted byte content under the table blob encoding (not the packet BYTES primitive), and a length above its bound refuses before the payload. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT05TableBlobs` in `internal/codegen/rust2/slot_t05-table-blobs.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t05-table-blobs.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/blobs` instances and the MANIFEST blob instances.
- Positive round-trip: read a blob and resave it byte-exact.
- Refusals: a length above the bound; a truncated payload.
- NegativeControl: truncate a blob payload by one byte in a temp copy; refused.
- Prove `TestSlot_Rust2_T05TableBlobs` and `TestSlot_Rust2_T05TableBlobsNegativeControl` both go green.

## PUBLIC TEXT

The `t05-table-blobs` slot of the rust2 backend renders Table blobs for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t05-table-blobs` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
