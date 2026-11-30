tier: pro
PATHS: internal/codegen/rust2/slot_f01-fixed-form-core.go, internal/codegen/rust2/runtime/slot_f01-fixed-form-core.rs, internal/codegen/rust2/slot_f01-fixed-form-core_test.go, compiler/carries_rust2_f01-fixed-form-core.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=f01-fixed-form-core surface=fixed wave=secondary

# f01-fixed-form-core — Fixed form core

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `f01-fixed-form-core` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s fixed form, read from the spec pages alone and never from another backend's source. This slot is the base the other fixed slots build on, from `docs/FIXED-FORM-ALGORITHM.md` §1–§4 and `docs/PORT-RUST2.md`'s fixed-form contract. It reads the layout (a `u32` count then that many 17-byte `Entry`s), applies the seven rules before any record byte, and places each field at its settled offset in layout order through the fixed frame skeleton. Layout identity comes from the unit's lock/lineage, never from wire bytes; an unheld layout refuses. Never hardcode fixture bytes: read them from the corpus and compare byte-for-byte.

## THE TASK

- Go hook: `slotF01FixedFormCore` in `internal/codegen/rust2/slot_f01-fixed-form-core.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_f01-fixed-form-core.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `internal/fixedvector` vectors and the tables/block fixed instances.
- Positive round-trip: decode a held fixed frame through the skeleton at its settled offsets and write it back byte-exact.
- Refusals: a layout identity that is not in the lock; a frame truncated one byte.
- NegativeControl: truncate a fixed frame in a temp copy; the read must refuse, never zero-fill.
- Prove `TestSlot_Rust2_F01FixedFormCore` and `TestSlot_Rust2_F01FixedFormCoreNegativeControl` both go green.

## PUBLIC TEXT

The `f01-fixed-form-core` slot of the rust2 backend renders Fixed form core for the fixed form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `f01-fixed-form-core` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
