tier: pro
PATHS: internal/codegen/rust2/slot_p02-int-bits.go, internal/codegen/rust2/runtime/slot_p02-int-bits.rs, internal/codegen/rust2/slot_p02-int-bits_test.go, compiler/carries_rust2_p02-int-bits.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P02IntBits(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P02IntBits(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=p02-int-bits surface=packet wave=secondary

# p02-int-bits — Integer bits

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `p02-int-bits` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s packet form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC.md` §4.3 and §4.6, and `docs/PACKET-WIRE-ALGORITHM.md` §1.1, §1.4 and §2.4: `bits(N)` is `PUT_VALUE(value,N)` with N in [1,64] and widths wider than 32 split low-32 first; bare `intN`/`uintN` are exactly N raw bits, signed values cast to same-width unsigned first (sign-extension corrupts); `bool` is one bit; exhaustion mid-field refuses (bits_read+n <= 8*num_bytes checked first); and `PUT_BITS`/`GET_BITS` widths are [1,32] with degenerate widths emitting no call. Never hardcode fixture bytes. Proven per `docs/PACKET-WIRE-ALGORITHM.md` §6: read a `.bin`, write it back, and require identical bytes and `.bits` logical count, with one negative control per named refusal.

## THE TASK

- Go hook: `slotP02IntBits` in `internal/codegen/rust2/slot_p02-int-bits.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_p02-int-bits.rs`, compiled beside the crate-free runtime.
- Corpus vectors: `examples/Wire.schema` (bits 9/33/64); `testdata/wire/probebits.bin`/`.bits`; `bench_bits.bin`/`.bits`.
- Positive round-trip: read `probebits` (9/33/64-bit values plus a 32- and a 64-bit tail) and write back identical bytes and bit count.
- Refusals: a truncated final byte; a write value that does not fit the declared width.
- NegativeControl: truncate `probebits` by one byte in a temp copy; reads past the end must refuse.
- Prove `TestSlot_Rust2_P02IntBits` and `TestSlot_Rust2_P02IntBitsNegativeControl` both go green.

## PUBLIC TEXT

The `p02-int-bits` slot of the rust2 backend renders Integer bits for the packet form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `p02-int-bits` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
