tier: pro
PATHS: internal/codegen/rust2/slot_p01-const-enum-flags.go, internal/codegen/rust2/runtime/slot_p01-const-enum-flags.rs, internal/codegen/rust2/slot_p01-const-enum-flags_test.go, compiler/carries_rust2_p01-const-enum-flags.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=p01-const-enum-flags surface=packet wave=secondary

# p01-const-enum-flags — Constants, enums and flags

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `p01-const-enum-flags` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s packet form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC.md` §4.8 and §4.10, and `docs/PACKET-WIRE-ALGORITHM.md` §2.2 and §2.4: `const(V,N)` emits V in exactly N bits and a reader refuses any value != V; `reserved(N)` emits 0 and refuses any nonzero reserved bit; enum uses `PUT_RANGED(ordinal,0,Max)` with Max the variant count (None=0, dense from 1) and `GET_RANGED` so every value names a variant; flags write W raw bits (W = variant count or widened max), every pattern is legal on read, and the writer asserts value < 2^W when W<64. Field-order items in the bit stream carry no ids and no padding unless the schema writes align. Never hardcode fixture bytes. Proven per `docs/PACKET-WIRE-ALGORITHM.md` §6: read a `.bin`, write it back, and require identical bytes and `.bits` logical count, with one negative control per named refusal.

## THE TASK

- Go hook: `slotP01ConstEnumFlags` in `internal/codegen/rust2/slot_p01-const-enum-flags.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_p01-const-enum-flags.rs`, compiled beside the crate-free runtime.
- Corpus vectors: `examples/Wire.schema`; `testdata/wire/probe_header.bin`/`.bits`; `probearray.bin` (the `Weapon` enum); `shipcreate_flags.bin`.
- Positive round-trip: read a `probe_header` and write it back with identical bytes and bit count.
- Refusals: a const mismatch in `probe_header`; nonzero reserved bits; an enum ordinal above the variant count in headroom.
- NegativeControl: flip one const bit in a `probe_header` temp copy; the read must refuse.
- Prove `TestSlot_Rust2_P01ConstEnumFlags` and `TestSlot_Rust2_P01ConstEnumFlagsNegativeControl` both go green.

## PUBLIC TEXT

The `p01-const-enum-flags` slot of the rust2 backend renders Constants, enums and flags for the packet form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `p01-const-enum-flags` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
