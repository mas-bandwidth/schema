tier: pro
PATHS: internal/codegen/rust2/slot_t02-table-floats.go, internal/codegen/rust2/runtime/slot_t02-table-floats.rs, internal/codegen/rust2/slot_t02-table-floats_test.go, compiler/carries_rust2_t02-table-floats.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T02TableFloats(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T02TableFloats(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t02-table-floats surface=table wave=secondary

# t02-table-floats — Table floats

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t02-table-floats` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §3 (floats) and §4, and `docs/PORTING.md`'s float row: table float encoding applies the non-finite rule — NaN, signalling NaN and each infinity refused, `-0`/subnormals bit-exact; defaults initialize storage, and elision follows the §22.2 table: a plain float whose bit pattern equals its default is elided (a `-0` against a `+0` default rides, bit pattern as held), and a compressed float elides when its value equals the default (`-0` counts as `+0` there). Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT02TableFloats` in `internal/codegen/rust2/slot_t02-table-floats.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t02-table-floats.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/scalars` float instances and the conformance float report rows.
- Positive round-trip: read a float instance with a non-default value and resave it byte-exact, `-0`/subnormals bit-exact.
- Refusals: NaN payload bits; infinity bits.
- NegativeControl: write NaN bits into a float field copy; refused as non-finite.
- Prove `TestSlot_Rust2_T02TableFloats` and `TestSlot_Rust2_T02TableFloatsNegativeControl` both go green.

## PUBLIC TEXT

The `t02-table-floats` slot of the rust2 backend renders Table floats for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t02-table-floats` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
