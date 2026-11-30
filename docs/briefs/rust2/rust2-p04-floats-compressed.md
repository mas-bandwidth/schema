tier: pro
PATHS: internal/codegen/rust2/slot_p04-floats-compressed.go, internal/codegen/rust2/runtime/slot_p04-floats-compressed.rs, internal/codegen/rust2/slot_p04-floats-compressed_test.go, compiler/carries_rust2_p04-floats-compressed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=p04-floats-compressed surface=packet wave=secondary

# p04-floats-compressed — Floats and compressed floats

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `p04-floats-compressed` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s packet form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC.md` §4.3 and `docs/PACKET-WIRE-ALGORITHM.md` §2.5 (write) and §3.4 (read): `float32`/`float64` are raw IEEE-754 bits, `-0` and subnormals bit-exact, NaN and each infinity refused as `non_finite_float` on read; compressed uses steps=ceil(clamp((max-min)/res,1,4294967040)) and wire_bits=bits_required(0,steps); the write checks the value is finite and in [min,max] BEFORE quantizing, rounds the scaled value to f32 before +0.5, and sets integer=floor(scaled+0.5) clamped to steps (quantization clamp only) with no FMA; the read refuses integer>steps and computes value=(integer/steps)*delta in f32 then +min. Never hardcode fixture bytes. Proven per `docs/PACKET-WIRE-ALGORITHM.md` §6: read a `.bin`, write it back, and require identical bytes and `.bits` logical count, with one negative control per named refusal.

## THE TASK

- Go hook: `slotP04FloatsCompressed` in `internal/codegen/rust2/slot_p04-floats-compressed.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_p04-floats-compressed.rs`, compiled beside the crate-free runtime.
- Corpus vectors: `testdata/wire/compressed_probe.bin`/`.bits`; `bench_packet.bin`; §6.4 `float.txt`/`double.txt`/`compressed_float.txt`.
- Positive round-trip: read a compressed float and write it back with identical bytes and bit count, `-0`/subnormals bit-exact.
- Refusals: NaN bits; +Inf bits; a compressed integer of steps+1; an off-range finite write.
- NegativeControl: write integer steps+1 into a compressed field copy; read must refuse.
- Prove `TestSlot_Rust2_P04FloatsCompressed` and `TestSlot_Rust2_P04FloatsCompressedNegativeControl` both go green.

## PUBLIC TEXT

The `p04-floats-compressed` slot of the rust2 backend renders Floats and compressed floats for the packet form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `p04-floats-compressed` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
