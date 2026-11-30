tier: pro
PATHS: internal/codegen/rust2/slot_f02-fixed-form-evolution.go, internal/codegen/rust2/runtime/slot_f02-fixed-form-evolution.rs, internal/codegen/rust2/slot_f02-fixed-form-evolution_test.go, compiler/carries_rust2_f02-fixed-form-evolution.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=f02-fixed-form-evolution surface=fixed wave=secondary

# f02-fixed-form-evolution — Fixed form evolution

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `f02-fixed-form-evolution` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s fixed form, read from the spec pages alone and never from another backend's source. Per `docs/FIXED-FORM-ALGORITHM.md` §5 (evolution) and `docs/PORT-RUST2.md`, the reader selects a layout by hash from the lineage lock and reads layouts recorded in the lock — including retired ones — under the writer-range rules. Invented layouts refuse. This slot builds on `f01-fixed-form-core`. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotF02FixedFormEvolution` in `internal/codegen/rust2/slot_f02-fixed-form-evolution.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_f02-fixed-form-evolution.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `internal/fixedvector` evolution vectors and the retired-layout cases.
- Positive round-trip: load a recorded retired layout by its hash and reproduce its values under the writer range.
- Refusals: a layout absent from the lock; a retired layout past the writer range.
- NegativeControl: present an unrecorded layout id in a temp copy; the read must refuse.
- Prove `TestSlot_Rust2_F02FixedFormEvolution` and `TestSlot_Rust2_F02FixedFormEvolutionNegativeControl` both go green.

## PUBLIC TEXT

The `f02-fixed-form-evolution` slot of the rust2 backend renders Fixed form evolution for the fixed form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `f02-fixed-form-evolution` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
