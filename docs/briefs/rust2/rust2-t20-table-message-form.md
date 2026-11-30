tier: pro
PATHS: internal/codegen/rust2/slot_t20-table-message-form.go, internal/codegen/rust2/runtime/slot_t20-table-message-form.rs, internal/codegen/rust2/slot_t20-table-message-form_test.go, compiler/carries_rust2_t20-table-message-form.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T20TableMessageForm(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T20TableMessageForm(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t20-table-message-form surface=table wave=secondary

# t20-table-message-form — Table message form

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t20-table-message-form` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` (message form; MANIFEST message rows): the message form resaves under its framing, the batch shape/verdict per case is the oracle, and connection identities follow the MANIFEST connection rows. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT20TableMessageForm` in `internal/codegen/rust2/slot_t20-table-message-form.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t20-table-message-form.rs`, compiled beside the crate-free runtime.
- Corpus vectors: `testdata/conformance/tables` message and message-batch; `tables/messages`.
- Positive round-trip: read a message form and resave it under its framing byte-exact.
- Refusals: a refused-verdict batch case; resaved bytes differing from the pinned resave.
- NegativeControl: flip one byte in a message wire copy; the verdict becomes refused.
- Prove `TestSlot_Rust2_T20TableMessageForm` and `TestSlot_Rust2_T20TableMessageFormNegativeControl` both go green.

## PUBLIC TEXT

The `t20-table-message-form` slot of the rust2 backend renders Table message form for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t20-table-message-form` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
