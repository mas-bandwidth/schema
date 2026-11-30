tier: pro
PATHS: internal/codegen/rust2/slot_t21-table-json-read.go, internal/codegen/rust2/runtime/slot_t21-table-json-read.rs, internal/codegen/rust2/slot_t21-table-json-read_test.go, compiler/carries_rust2_t21-table-json-read.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T21TableJsonRead(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T21TableJsonRead(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t21-table-json-read surface=table wave=secondary

# t21-table-json-read — Table JSON read

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t21-table-json-read` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §16 (JSON read): member names match fields, number/text rules follow §16, json-hostile verdicts are law, repeated members are damage where stated, and unknown members follow the spec, never a guess. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT21TableJsonRead` in `internal/codegen/rust2/slot_t21-table-json-read.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t21-table-json-read.rs`, compiled beside the crate-free runtime.
- Corpus vectors: `testdata/conformance/tables` json/`<instance>.json` and json-hostile/`<case>/` plus verdicts.
- Positive round-trip: read a JSON instance and produce the value the mapping names.
- Refusals: a hostile case with a refused verdict; a repeated member where refused.
- NegativeControl: duplicate a member in a temp JSON where refused; the read refuses.
- Prove `TestSlot_Rust2_T21TableJsonRead` and `TestSlot_Rust2_T21TableJsonReadNegativeControl` both go green.

## PUBLIC TEXT

The `t21-table-json-read` slot of the rust2 backend renders Table JSON read for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t21-table-json-read` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
