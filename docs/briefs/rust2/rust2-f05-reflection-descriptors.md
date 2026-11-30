tier: pro
PATHS: internal/codegen/rust2/slot_f05-reflection-descriptors.go, internal/codegen/rust2/runtime/slot_f05-reflection-descriptors.rs, internal/codegen/rust2/slot_f05-reflection-descriptors_test.go, compiler/carries_rust2_f05-reflection-descriptors.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_F05ReflectionDescriptors(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_F05ReflectionDescriptors(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=f05-reflection-descriptors surface=fixed wave=secondary

# f05-reflection-descriptors — Reflection descriptors

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `f05-reflection-descriptors` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s fixed form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §8 (reflection/descriptors), descriptors — name, kind, offset, range — must agree with the generated code exactly, and unknown constructs refuse by name, never skip. Builds on `f01-fixed-form-core`. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotF05ReflectionDescriptors` in `internal/codegen/rust2/slot_f05-reflection-descriptors.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_f05-reflection-descriptors.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/cards` descriptor cases and the compiler descriptor goldens.
- Positive round-trip: match every descriptor's name, kind, offset and range against the generated code exactly.
- Refusals: a descriptor offset that disagrees with its code position; an unknown construct named.
- NegativeControl: shift one descriptor offset in a temp copy; the comparison goes red.
- Prove `TestSlot_Rust2_F05ReflectionDescriptors` and `TestSlot_Rust2_F05ReflectionDescriptorsNegativeControl` both go green.

## PUBLIC TEXT

The `f05-reflection-descriptors` slot of the rust2 backend renders Reflection descriptors for the fixed form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `f05-reflection-descriptors` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
