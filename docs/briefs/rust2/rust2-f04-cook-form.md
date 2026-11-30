tier: pro
PATHS: internal/codegen/rust2/slot_f04-cook-form.go, internal/codegen/rust2/runtime/slot_f04-cook-form.rs, internal/codegen/rust2/slot_f04-cook-form_test.go, compiler/carries_rust2_f04-cook-form.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_F04CookForm(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_F04CookForm(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=f04-cook-form surface=fixed wave=secondary

# f04-cook-form — Cook form

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `f04-cook-form` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s fixed form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §7 (cook form) and `docs/FIXED-FORM-ALGORITHM.md` §2 (framings), the cook framing carries a little-endian `SCHMCOOK` class and `cook/<case>.dump` is the canonical node-dump oracle. Cook-write endian files reproduce byte-exactly per order. Builds on `f01-fixed-form-core`. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotF04CookForm` in `internal/codegen/rust2/slot_f04-cook-form.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_f04-cook-form.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the conformance `cook/<case>.dump` dumps and the `cook-write/<name>` endian files.
- Positive round-trip: reproduce a cook file byte-exactly in the required endian order and match the canonical node dump.
- Refusals: a dump that differs by one node; an endian swap that must not match the little-endian file.
- NegativeControl: swap two input bytes in a temp copy; the dump must differ.
- Prove `TestSlot_Rust2_F04CookForm` and `TestSlot_Rust2_F04CookFormNegativeControl` both go green.

## PUBLIC TEXT

The `f04-cook-form` slot of the rust2 backend renders Cook form for the fixed form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `f04-cook-form` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
