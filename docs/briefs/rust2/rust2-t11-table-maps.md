tier: pro
PATHS: internal/codegen/rust2/slot_t11-table-maps.go, internal/codegen/rust2/runtime/slot_t11-table-maps.rs, internal/codegen/rust2/slot_t11-table-maps_test.go, compiler/carries_rust2_t11-table-maps.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T11TableMaps(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T11TableMaps(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t11-table-maps surface=table wave=secondary

# t11-table-maps — Table maps

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t11-table-maps` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §2.8 (maps; wire in §3): count then key/value pairs, count bounded before iteration; repeated keys are damage (duplicate retired) and refuse, never last-wins; a success fully initializes the map and a refusal leaves the output unspecified. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT11TableMaps` in `internal/codegen/rust2/slot_t11-table-maps.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t11-table-maps.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/maps` instances and the MANIFEST map instances + report rows.
- Positive round-trip: read a map and resave it byte-exact with keys in ascending order.
- Refusals: a repeated map key; a count above the bound.
- NegativeControl: duplicate a map key in a temp copy; refused.
- Prove `TestSlot_Rust2_T11TableMaps` and `TestSlot_Rust2_T11TableMapsNegativeControl` both go green.

## PUBLIC TEXT

The `t11-table-maps` slot of the rust2 backend renders Table maps for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t11-table-maps` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
