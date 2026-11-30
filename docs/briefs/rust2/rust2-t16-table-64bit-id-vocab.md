tier: pro
PATHS: internal/codegen/rust2/slot_t16-table-64bit-id-vocab.go, internal/codegen/rust2/runtime/slot_t16-table-64bit-id-vocab.rs, internal/codegen/rust2/slot_t16-table-64bit-id-vocab_test.go, compiler/carries_rust2_t16-table-64bit-id-vocab.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T16Table64bitIdVocab(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_T16Table64bitIdVocab(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=t16-table-64bit-id-vocab surface=table wave=secondary

# t16-table-64bit-id-vocab — Table 64-bit id vocabulary

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `t16-table-64bit-id-vocab` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s table form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC-TABLES.md` §3 (64-bit id vocabulary): ids are full 64-bit vocabulary values resolved only via the id table, and ids are never truncated to 32 bits anywhere. Never hardcode fixture bytes.

## THE TASK

- Go hook: `slotT16Table64bitIdVocab` in `internal/codegen/rust2/slot_t16-table-64bit-id-vocab.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_t16-table-64bit-id-vocab.rs`, compiled beside the crate-free runtime.
- Corpus vectors: the `tables/vocab` and `tables/vocab9` instances.
- Positive round-trip: resolve a full 64-bit id through the vocabulary and resave byte-exact.
- Refusals: an id past the vocabulary end; an id colliding only in the low 32 bits.
- NegativeControl: use a nonexistent id sharing a valid low half; refused.
- Prove `TestSlot_Rust2_T16Table64bitIdVocab` and `TestSlot_Rust2_T16Table64bitIdVocabNegativeControl` both go green.

## PUBLIC TEXT

The `t16-table-64bit-id-vocab` slot of the rust2 backend renders Table 64-bit id vocabulary for the table form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `t16-table-64bit-id-vocab` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
