tier: pro
PATHS: internal/codegen/rust2/slot_t04-table-strings-bytes.go, internal/codegen/rust2/runtime/slot_t04-table-strings-bytes.rs, internal/codegen/rust2/slot_t04-table-strings-bytes_test.go, compiler/carries_rust2_t04-table-strings-bytes.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T04TableStringsBytes(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T04TableStringsBytes(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t04-table-strings-bytes surface=table wave=secondary

# t04-table-strings-bytes — Table strings and bytes

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t04-table-strings-bytes` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §3 (strings/bytes): string runs the interior-null check then UTF-8 over used bytes only, bytes do neither check, and a length outside its bound refuses before the payload. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT04TableStringsBytes` in `internal/codegen/rust2/slot_t04-table-strings-bytes.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t04-table-strings-bytes.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/stream` and `tables/blobs` instances.
- Positive round-trip: read a string/bytes field and resave it byte-exact.
- Refusals: interior 0x00; overlong UTF-8.
- NegativeControl: insert 0x00 into used string bytes; refused.
- Prove `TestSlot_Rust2_T04TableStringsBytes` and `TestSlot_Rust2_T04TableStringsBytesNegativeControl` both go green.

## PUBLIC TEXT

The `t04-table-strings-bytes` slot of the rust2 backend renders Table strings and bytes for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t04-table-strings-bytes` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
