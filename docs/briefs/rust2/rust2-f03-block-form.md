tier: pro
PATHS: internal/codegen/rust2/slot_f03-block-form.go, internal/codegen/rust2/runtime/slot_f03-block-form.rs, internal/codegen/rust2/slot_f03-block-form_test.go, compiler/carries_rust2_f03-block-form.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_F03BlockForm(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_F03BlockForm(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=f03-block-form surface=fixed wave=secondary

# f03-block-form — Block form

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `f03-block-form` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s fixed form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §19 (block form) and `docs/FIXED-FORM-ALGORITHM.md` §2 (framings), rows live in blocks and `block/<name>.dump` is the canonical row-dump oracle. Row pitch and count checks refuse before any row read. Builds on `f01-fixed-form-core`. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotF03BlockForm` in `internal/codegen/rust2/slot_f03-block-form.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_f03-block-form.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/block` instances and `testdata/conformance/tables` block `*.dump` row dumps.
- Positive round-trip: read a block frame, walk its rows at the declared pitch, and match the canonical row dump.
- Refusals: a row count above capacity; one byte inside a row.
- NegativeControl: change one byte inside a block row in a temp copy; the dump comparison goes red.
- Prove `TestSlot_Rust2_F03BlockForm` and `TestSlot_Rust2_F03BlockFormNegativeControl` both go green.

## PUBLIC TEXT

The `f03-block-form` slot of the rust2 backend renders Block form for the fixed form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `f03-block-form` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
