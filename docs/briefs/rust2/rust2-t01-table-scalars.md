tier: pro
PATHS: internal/codegen/rust2/slot_t01-table-scalars.go, internal/codegen/rust2/runtime/slot_t01-table-scalars.rs, internal/codegen/rust2/slot_t01-table-scalars_test.go, compiler/carries_rust2_t01-table-scalars.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T01TableScalars(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T01TableScalars(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t01-table-scalars surface=table wave=secondary

# t01-table-scalars — Table scalars

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t01-table-scalars` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §3 (the table wire) and §4 (the read verdict/report) and `docs/PORT-RUST2.md`'s table-wire contract: table fields carry per-field references on the table wire (never the packet layout), following §3 exactly; a read produces the §4 verdict (read/refused) and the `reports.txt` rows are the expectation; a refused case decodes nothing further and yields no partial value. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT01TableScalars` in `internal/codegen/rust2/slot_t01-table-scalars.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t01-table-scalars.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/scalars` instances and the `testdata/conformance/tables` MANIFEST instance/report rows for the scalar units.
- Positive round-trip: read a scalars instance, produce the §4 verdict the report row names, and resave it byte-exact.
- Refusals: a wire-refused instance that must stay refused; an accepted instance where the report says refused.
- NegativeControl: flip one byte of a scalars wire in a temp copy; the verdict becomes refused, never clamped.
- Prove `TestSlot_Rust2_T01TableScalars` and `TestSlot_Rust2_T01TableScalarsNegativeControl` both go green.

## PUBLIC TEXT

The `t01-table-scalars` slot of the rust2 backend renders Table scalars for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t01-table-scalars` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
