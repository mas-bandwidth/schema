tier: pro
PATHS: internal/codegen/rust2/slot_t18-table-widening-evolution.go, internal/codegen/rust2/runtime/slot_t18-table-widening-evolution.rs, internal/codegen/rust2/slot_t18-table-widening-evolution_test.go, compiler/carries_rust2_t18-table-widening-evolution.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T18TableWideningEvolution(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T18TableWideningEvolution(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t18-table-widening-evolution surface=table wave=secondary

# t18-table-widening-evolution — Table widening evolution

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t18-table-widening-evolution` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` (evolution; §4 LoadReport): widening accepts older layouts and reports widened (unknown/widened/retained/retain_lost), and unwidenable layouts refuse with the named report class. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT18TableWideningEvolution` in `internal/codegen/rust2/slot_t18-table-widening-evolution.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t18-table-widening-evolution.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the conformance `report-values/<case>.json` and the message-prior cases.
- Positive round-trip: load an older layout, widen it, and match the widened value to the `report-values` JSON.
- Refusals: a report-refused case accepted; a widened value != the report-values JSON.
- NegativeControl: feed a report-refused case; any accepted decode fails.
- Prove `TestSlot_Rust2_T18TableWideningEvolution` and `TestSlot_Rust2_T18TableWideningEvolutionNegativeControl` both go green.

## PUBLIC TEXT

The `t18-table-widening-evolution` slot of the rust2 backend renders Table widening evolution for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t18-table-widening-evolution` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
