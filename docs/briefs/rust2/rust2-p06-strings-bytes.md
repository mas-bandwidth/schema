tier: pro
PATHS: internal/codegen/rust2/slot_p06-strings-bytes.go, internal/codegen/rust2/runtime/slot_p06-strings-bytes.rs, internal/codegen/rust2/slot_p06-strings-bytes_test.go, compiler/carries_rust2_p06-strings-bytes.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/rust2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_rust2 -v -count=1 -run "^TestSlot_Rust2_P06StringsBytes(|NegativeControl)$" ./internal/codegen/rust2/'
TAGS: lang=rust2 slot=p06-strings-bytes surface=packet wave=secondary

# p06-strings-bytes — Strings and byte blocks

## THE REPOSITORY

In the clean-room schema workspace, `rust2` is the secondary, spec-only Rust backend of the schema compiler, laid down by the clean-room target spec `docs/PORT-RUST2.md`. It is written from the specification pages alone and never from another backend's source, and it is registered behind the `//go:build schema_leg_rust2` tag in package `internal/codegen/rust2`, with its generator in `compiler/target_rust2.go`. The work is cut into 36 pre-wired feature slots; each slot is exactly four files — an emitter hook, a runtime source, a Go proof, and a compiler carry — and each is currently a stub that returns `unimplemented`. This card lands the `p06-strings-bytes` slot, editing only the four files named in PATHS, which already exist as the pre-wired stubs.

## THE STANDARD

The contract is `docs/PORT-RUST2.md`'s packet form, read from the spec pages alone and never from another backend's source. Per `docs/SPEC.md` §4.3 and §5, and `docs/PACKET-WIRE-ALGORITHM.md` §1.3, §2.4, §3.3 and §3.6: `string(N)`/`bytes(N)` write `PUT_RANGED(length,0,N)` then `PUT_BYTES` with ALIGN inside the primitive, length 0 still aligns; bulk `[N]uint8` only at a proven byte boundary, counted arrays never bulk; read refuses a length outside [0,N], then for string an interior-0x00 check and the UTF-8 Table 3-7 checks (overlongs, surrogates, >10FFFF, 0xFE/0xFF all refuse), while bytes do neither check; the tail past the used length is never rewritten. Never hardcode fixture bytes. Proven per `docs/PACKET-WIRE-ALGORITHM.md` §6: read a `.bin`, write it back, and require identical bytes and `.bits` logical count, with one negative control per named refusal.

## THE TASK

- Go hook: `slotP06StringsBytes` in `internal/codegen/rust2/slot_p06-strings-bytes.go`, registered in `slots.go`.
- Runtime file: `internal/codegen/rust2/runtime/slot_p06-strings-bytes.rs`, compiled beside the crate-free runtime.
- Corpus vectors: `examples/Wire.schema`; `testdata/wire/chat.bin`/`.bits`; §6.4 `string.txt` (thirteen refusals) and `bytes.txt`.
- Positive round-trip: read a string/bytes field and write it back with identical bytes and bit count, alignment included.
- Refusals: interior 0x00 in used bytes; overlong UTF-8 0xC0 0xAF; a length one above N.
- NegativeControl: insert 0x00 into used string bytes in a temp copy; refused as interior null.
- Prove `TestSlot_Rust2_P06StringsBytes` and `TestSlot_Rust2_P06StringsBytesNegativeControl` both go green.

## PUBLIC TEXT

The `p06-strings-bytes` slot of the rust2 backend renders Strings and byte blocks for the packet form. See `docs/PORT-RUST2.md` for the target and this brief for the slot's corpus, round-trip, refusals and negative control.

## REPORT

This card renders the `p06-strings-bytes` brief. The slot's four files in PATHS are implemented and its two tests pass. List the edited files in PATHS.
