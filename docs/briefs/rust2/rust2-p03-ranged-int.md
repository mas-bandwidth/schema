tier: pro
PATHS: internal/codegen/rust2/slot_p03-ranged-int.go, internal/codegen/rust2/runtime/slot_p03-ranged-int.rs, internal/codegen/rust2/slot_p03-ranged-int_test.go, compiler/carries_rust2_p03-ranged-int.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P03RangedInt(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P03RangedInt(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=p03-ranged-int surface=packet wave=secondary

# p03-ranged-int — Ranged integers

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `p03-ranged-int` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s packet form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC.md` §4.3 and `docs/PACKET-WIRE-ALGORITHM.md` §2.1 (`bits_required`), §2.4 (`PUT_RANGED`) and §3.2 (`GET_RANGED`): bits_required = 0 iff min==max, else bitlen(max-min) in the range's own width; the write offset is unsigned(value)-unsigned(min) via `PUT_GROUPS32`, low group first; the read refuses iff offset > unsigned(max)-unsigned(min), rejecting rather than clamping; the domain is unsigned end to end (ranges crossing zero, spans > 2^31); a degenerate range is zero bits and a failed stream still refuses. Never hardcode fixture bytes. Proven per `docs/PACKET-WIRE-ALGORITHM.md` §6: read a `.bin`, write it back, and require identical bytes and `.bits` logical count, with one negative control per named refusal.

## THE TASK

- Go hook: `slotP03RangedInt` in `internal/codegen/rust2/slot_p03-ranged-int.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_p03-ranged-int.rs`, compiled beside the crate-free runtime.
- Corpus vectors: `testdata/wire/bench_ints.bin`/`.bits`; `examples/Types.schema`; `examples/Degenerate.schema`.
- Positive round-trip: read a ranged value and write it back so bytes and bit count are identical, including degenerate ranges.
- Refusals: an all-ones offset above the span; a ranged count outside [Min,N].
- NegativeControl: set every bit of a small ranged field (offset above span) in a temp copy; read must refuse.
- Prove `TestSlot_Rust2_P03RangedInt` and `TestSlot_Rust2_P03RangedIntNegativeControl` both go green.

## PUBLIC TEXT

The `p03-ranged-int` slot of the rust2 backend renders Ranged integers for the packet form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `p03-ranged-int` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
