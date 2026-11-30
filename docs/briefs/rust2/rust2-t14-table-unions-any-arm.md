tier: pro
PATHS: internal/codegen/rust2/slot_t14-table-unions-any-arm.go, internal/codegen/rust2/runtime/slot_t14-table-unions-any-arm.rs, internal/codegen/rust2/slot_t14-table-unions-any-arm_test.go, compiler/carries_rust2_t14-table-unions-any-arm.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T14TableUnionsAnyArm(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t14-table-unions-any-arm surface=table wave=secondary

# t14-table-unions-any-arm — Table unions (any arm)

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t14-table-unions-any-arm` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §3 (unions, any arm): any-arm payloads decode by their own rules at the table position, and unknown arms follow the case's report class (unknown retained vs refused), never a guess. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT14TableUnionsAnyArm` in `internal/codegen/rust2/slot_t14-table-unions-any-arm.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t14-table-unions-any-arm.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/arms` instances and the conformance union report rows.
- Positive round-trip: read an any-arm union, decode the selected arm by its own rules, and resave byte-exact.
- Refusals: an unknown tag where the report says refused; a wrong arm body under a kept tag.
- NegativeControl: swap another arm's body under a kept tag; must not accept as the named arm.
- Prove `TestSlot_Rust2_T14TableUnionsAnyArm` and `TestSlot_Rust2_T14TableUnionsAnyArmNegativeControl` both go green.

## PUBLIC TEXT

The `t14-table-unions-any-arm` slot of the rust2 backend renders Table unions (any arm) for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t14-table-unions-any-arm` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
