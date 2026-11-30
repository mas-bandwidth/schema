tier: pro
PATHS: internal/codegen/rust2/slot_t15-table-packet-types.go, internal/codegen/rust2/runtime/slot_t15-table-packet-types.rs, internal/codegen/rust2/slot_t15-table-packet-types_test.go, compiler/carries_rust2_t15-table-packet-types.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T15TablePacketTypes(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T15TablePacketTypes(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t15-table-packet-types surface=table wave=secondary

# t15-table-packet-types — Table packet-typed fields

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t15-table-packet-types` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §3 (packet-typed fields) with `docs/PACKET-WIRE-ALGORITHM.md` inside: the embedded packet value is bit-packed LSB-first with packet refusals unchanged, and the following table fields resume at the table position after the packet value, never a guessed boundary. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT15TablePacketTypes` in `internal/codegen/rust2/slot_t15-table-packet-types.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t15-table-packet-types.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/messages` instances and the `testdata/wire` goldens of the embedded type.
- Positive round-trip: read an embedded packet value and resave the surrounding table byte-exact.
- Refusals: NaN inside the embedded packet; a packet truncated mid-value.
- NegativeControl: flip a float to NaN inside the embedded packet copy; the table read refuses.
- Prove `TestSlot_Rust2_T15TablePacketTypes` and `TestSlot_Rust2_T15TablePacketTypesNegativeControl` both go green.

## PUBLIC TEXT

The `t15-table-packet-types` slot of the rust2 backend renders Table packet-typed fields for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t15-table-packet-types` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
