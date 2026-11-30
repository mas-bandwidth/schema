tier: pro
PATHS: internal/codegen/rust2/slot_t22-table-json-write.go, internal/codegen/rust2/runtime/slot_t22-table-json-write.rs, internal/codegen/rust2/slot_t22-table-json-write_test.go, compiler/carries_rust2_t22-table-json-write.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T22TableJsonWrite(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T22TableJsonWrite(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t22-table-json-write surface=table wave=secondary

# t22-table-json-write — Table JSON write

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t22-table-json-write` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §16 (JSON write): canonical §16 text — member order, number spelling and escaping byte-exact against the pinned `json/` files — and unrepresentable values refuse (`InvalidValue`), never approximated. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT22TableJsonWrite` in `internal/codegen/rust2/slot_t22-table-json-write.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t22-table-json-write.rs`, compiled beside the crate-free runtime.
- Corpus vectors: `testdata/conformance/tables` json/`<instance>.json` (write byte-compare).
- Positive round-trip: write a value and byte-compare it against the pinned JSON file.
- Refusals: a one-byte text difference; a non-finite float on write.
- NegativeControl: change one field and require the written text to differ (writer is live), then byte-compare a clean write.
- Prove `TestSlot_Rust2_T22TableJsonWrite` and `TestSlot_Rust2_T22TableJsonWriteNegativeControl` both go green.

## PUBLIC TEXT

The `t22-table-json-write` slot of the rust2 backend renders Table JSON write for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t22-table-json-write` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
