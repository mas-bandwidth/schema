tier: pro
PATHS: internal/codegen/rust2/slot_p05-int128-fixed.go, internal/codegen/rust2/runtime/slot_p05-int128-fixed.rs, internal/codegen/rust2/slot_p05-int128-fixed_test.go, compiler/carries_rust2_p05-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=p05-int128-fixed surface=packet wave=secondary

# p05-int128-fixed — 128-bit integers and fixed point

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `p05-int128-fixed` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s packet form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC.md` §4.3 and `docs/PACKET-WIRE-ALGORITHM.md` §2.4 and §3.3: bare `uint128` is two 64-bit values, low first; bare `int128` and ranged `uint128` do not compile; ranged `int128` goes through `PUT_RANGED` over 128 bits and its bytes equal `int64` where the range fits 64 bits; `fixed(I,F)` writes offset = raw-(min<<F) in bitlen(max-min)+F bits, groups from the bottom, and min==max costs ZERO bits; the reader refuses an offset above the raw span and computes raw=(min<<F)+offset — an exact round trip, never clamped. Never hardcode fixture bytes. Proven per `docs/PACKET-WIRE-ALGORITHM.md` §6: read a `.bin`, write it back, and require identical bytes and `.bits` logical count, with one negative control per named refusal.

## THE TASK

- Go hook: `slotP05Int128Fixed` in `internal/codegen/rust2/slot_p05-int128-fixed.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_p05-int128-fixed.rs`, compiled beside the crate-free runtime.
- Corpus vectors: `examples128/Ludicrous.schema`; `testdata/wire/ludicrous_state.bin`/`.bits`; §6.4 `fixed.txt`/`int128.txt`/`uint128.txt`.
- Positive round-trip: read a 128-bit/fixed value and write it back with identical bytes and bit count.
- Refusals: a fixed offset above the raw span; truncation mid 128-bit group.
- NegativeControl: raise a fixed offset one above the span in a temp copy; refused.
- Prove `TestSlot_Rust2_P05Int128Fixed` and `TestSlot_Rust2_P05Int128FixedNegativeControl` both go green.

## PUBLIC TEXT

The `p05-int128-fixed` slot of the rust2 backend renders 128-bit integers and fixed point for the packet form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `p05-int128-fixed` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
