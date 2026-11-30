tier: pro
PATHS: internal/codegen/rust2/slot_p07-packet-arrays.go, internal/codegen/rust2/runtime/slot_p07-packet-arrays.rs, internal/codegen/rust2/slot_p07-packet-arrays_test.go, compiler/carries_rust2_p07-packet-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=p07-packet-arrays surface=packet wave=secondary

# p07-packet-arrays — Packet arrays

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `p07-packet-arrays` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s packet form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC.md` §4.6 and `docs/PACKET-WIRE-ALGORITHM.md` §2.3 and §3.3: `[N]T` is N elements back to back with no count; `[Min..N]T`/`[..N]T` write the count as `PUT_RANGED` over [Min,N] then that many elements, and the count is bounded before iteration in every build; elements past the used count are not rewritten; bulk `[N]uint8` only at a proven byte boundary, else a per-byte loop. Never hardcode fixture bytes. Proven per `docs/PACKET-WIRE-ALGORITHM.md` §6: read a `.bin`, write it back, and require identical bytes and `.bits` logical count, with one negative control per named refusal.

## THE TASK

- Go hook: `slotP07PacketArrays` in `internal/codegen/rust2/slot_p07-packet-arrays.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_p07-packet-arrays.rs`, compiled beside the crate-free runtime.
- Corpus vectors: `examples/Wire.schema` counted `[1..8]`; `testdata/wire/probearray.bin`/`.bits`; `bench_ints.bin`.
- Positive round-trip: read a counted array and write it back with identical bytes and bit count.
- Refusals: a count below Min or above N; an array truncated mid-element.
- NegativeControl: set a counted count to N+1 in a temp copy; refuse before iterating.
- Prove `TestSlot_Rust2_P07PacketArrays` and `TestSlot_Rust2_P07PacketArraysNegativeControl` both go green.

## PUBLIC TEXT

The `p07-packet-arrays` slot of the rust2 backend renders Packet arrays for the packet form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `p07-packet-arrays` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
