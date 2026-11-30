tier: pro
PATHS: internal/codegen/rust2/slot_f06-cards-table.go, internal/codegen/rust2/runtime/slot_f06-cards-table.rs, internal/codegen/rust2/slot_f06-cards-table_test.go, compiler/carries_rust2_f06-cards-table.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_F06CardsTable(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_F06CardsTable(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=f06-cards-table surface=fixed wave=secondary

# f06-cards-table — Cards table

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `f06-cards-table` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s fixed form, read from the spec pages alone and never from another backend's source. Per `docs/FIXED-FORM-ALGORITHM.md` §1–§4 and `tables/cards`, cards compose the table form for `Card.schema` and the `tables/cards` testdata is the oracle. Composition order is fixed identity (f01) first, then the table constructs `Card.schema` uses (the table-scalar, by-value-pointer, fixed-counted-array and packet-type slots). Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotF06CardsTable` in `internal/codegen/rust2/slot_f06-cards-table.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_f06-cards-table.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/cards` instances and `tables/cards/testdata`.
- Positive round-trip: compose the `Card.schema` table form in order and round-trip it byte-exact against `tables/cards`.
- Refusals: a composition order that differs (bytes differ); a packet-typed field violating its packet refusals.
- NegativeControl: flip a byte in a cards wire copy; refuse or rewrite differently, never silently accept.
- Prove `TestSlot_Rust2_F06CardsTable` and `TestSlot_Rust2_F06CardsTableNegativeControl` both go green.

## PUBLIC TEXT

The `f06-cards-table` slot of the rust2 backend renders Cards table for the fixed form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `f06-cards-table` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
