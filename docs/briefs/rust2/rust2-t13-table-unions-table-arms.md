tier: pro
PATHS: internal/codegen/rust2/slot_t13-table-unions-table-arms.go, internal/codegen/rust2/runtime/slot_t13-table-unions-table-arms.rs, internal/codegen/rust2/slot_t13-table-unions-table-arms_test.go, compiler/carries_rust2_t13-table-unions-table-arms.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T13TableUnionsTableArms(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T13TableUnionsTableArms(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t13-table-unions-table-arms surface=table wave=secondary

# t13-table-unions-table-arms — Table unions (table arms)

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t13-table-unions-table-arms` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §3 (unions, table arms): tag then only the selected table arm, a tag above the arm count refuses in every build, and the selected arm is built with declared defaults on every selection. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT13TableUnionsTableArms` in `internal/codegen/rust2/slot_t13-table-unions-table-arms.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t13-table-unions-table-arms.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/arms` instances and `examples/ArmDefaults.schema`.
- Positive round-trip: read a table-arm union and resave it byte-exact, building the selected arm with declared defaults.
- Refusals: a tag of arm_count+1; a selected arm truncated.
- NegativeControl: set a tag to arm_count+1 in a temp copy; refused.
- Prove `TestSlot_Rust2_T13TableUnionsTableArms` and `TestSlot_Rust2_T13TableUnionsTableArmsNegativeControl` both go green.

## PUBLIC TEXT

The `t13-table-unions-table-arms` slot of the rust2 backend renders Table unions (table arms) for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t13-table-unions-table-arms` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
