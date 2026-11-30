tier: pro
PATHS: internal/codegen/rust2/slot_t17-table-defaults-renames.go, internal/codegen/rust2/runtime/slot_t17-table-defaults-renames.rs, internal/codegen/rust2/slot_t17-table-defaults-renames_test.go, compiler/carries_rust2_t17-table-defaults-renames.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T17TableDefaultsRenames(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t17-table-defaults-renames surface=table wave=secondary

# t17-table-defaults-renames — Table defaults and renames

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t17-table-defaults-renames` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` (defaults/renames) and the packet-defaults corpus: defaults initialize storage, and a field is elided exactly per the §22.2 elision table (equal to its default, empty body, absent optional, null pointer, zero count, None union, as the row for its kind states); anything written rides in full, and present values win over defaults; renames read under the current name with the spec's lineage. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT17TableDefaultsRenames` in `internal/codegen/rust2/slot_t17-table-defaults-renames.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t17-table-defaults-renames.rs`, compiled beside the crate-free runtime.
- Corpus vectors: `testdata/conformance/tables` packet-defaults (sample-defaults, sample-empty, sample-short, zero-count, batch-defaults).
- Positive round-trip: read a packet-defaults instance, apply the §22.2 elision, and resave byte-exact with present values winning.
- Refusals: a present field zeroed must shift later decodes (no elision); a renamed field at the old position.
- NegativeControl: corrupt one present field's kind byte in a temp copy; the verdict becomes a refusal and no later field decodes at a shifted offset.
- Prove `TestSlot_Rust2_T17TableDefaultsRenames` and `TestSlot_Rust2_T17TableDefaultsRenamesNegativeControl` both go green.

## PUBLIC TEXT

The `t17-table-defaults-renames` slot of the rust2 backend renders Table defaults and renames for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t17-table-defaults-renames` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
