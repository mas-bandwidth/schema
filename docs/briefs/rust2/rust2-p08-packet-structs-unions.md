tier: pro
PATHS: internal/codegen/rust2/slot_p08-packet-structs-unions.go, internal/codegen/rust2/runtime/slot_p08-packet-structs-unions.rs, internal/codegen/rust2/slot_p08-packet-structs-unions_test.go, compiler/carries_rust2_p08-packet-structs-unions.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=p08-packet-structs-unions surface=packet wave=secondary

# p08-packet-structs-unions — Packet structs and unions

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `p08-packet-structs-unions` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s packet form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC.md` §4.8 and `docs/PACKET-WIRE-ALGORITHM.md` §2.2 (if/else), §2.6, §3.1 and §3.5: nested type reads/writes happen in place at the current bit offset; an if/else branch costs no bits and the reader reads the taken side and ZEROES the other recursively; a union writes its tag via `PUT_RANGED` in bits_required(0,variant_count) (None=0) then only the selected arm, a void arm is the tag alone, and an empty union is zero bits; the read refuses a tag above the count, constructs the selected arm with declared defaults on EVERY selection, and leaves unselected arms unrewritten. Never hardcode fixture bytes. Proven per `docs/PACKET-WIRE-ALGORITHM.md` §6: read a `.bin`, write it back, and require identical bytes and `.bits` logical count, with one negative control per named refusal.

## THE TASK

- Go hook: `slotP08PacketStructsUnions` in `internal/codegen/rust2/slot_p08-packet-structs-unions.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_p08-packet-structs-unions.rs`, compiled beside the crate-free runtime.
- Corpus vectors: `examples/Wire.schema`; `testdata/wire/probecollider.bin`; `examples/ArmDefaults.schema` (byte 0x51); the `rigidbody_at_rest`/`moving` if-present cases.
- Positive round-trip: read a nested struct/union and write it back with identical bytes and bit count.
- Refusals: a union tag of variant_count+1; an untaken if-side that does not read zeroes.
- NegativeControl: set a union tag one above the count in a temp copy; refused.
- Prove `TestSlot_Rust2_P08PacketStructsUnions` and `TestSlot_Rust2_P08PacketStructsUnionsNegativeControl` both go green.

## PUBLIC TEXT

The `p08-packet-structs-unions` slot of the rust2 backend renders Packet structs and unions for the packet form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `p08-packet-structs-unions` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
