tier: pro
PATHS: internal/codegen/rust2/slot_t03-table-int128-fixed.go, internal/codegen/rust2/runtime/slot_t03-table-int128-fixed.rs, internal/codegen/rust2/slot_t03-table-int128-fixed_test.go, compiler/carries_rust2_t03-table-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T03TableInt128Fixed(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T03TableInt128Fixed(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t03-table-int128-fixed surface=table wave=secondary

# t03-table-int128-fixed — Table 128-bit and fixed

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t03-table-int128-fixed` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §3 (int128/fixed): table 128-bit and scaled encodings follow the never-clamp rule, and the evolution verdict follows the §4 report class for the case. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT03TableInt128Fixed` in `internal/codegen/rust2/slot_t03-table-int128-fixed.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t03-table-int128-fixed.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/scalars` instances and `examples128/Ludicrous.schema` instances.
- Positive round-trip: read a 128-bit/fixed table value and resave it byte-exact without clamping.
- Refusals: a fixed offset above the span; a truncated 128-bit field.
- NegativeControl: raise a table fixed offset above the span in a temp copy; refused.
- Prove `TestSlot_Rust2_T03TableInt128Fixed` and `TestSlot_Rust2_T03TableInt128FixedNegativeControl` both go green.

## PUBLIC TEXT

The `t03-table-int128-fixed` slot of the rust2 backend renders Table 128-bit and fixed for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t03-table-int128-fixed` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
