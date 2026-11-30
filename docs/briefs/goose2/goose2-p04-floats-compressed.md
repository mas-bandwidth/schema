tier: pro
PATHS: internal/codegen/goose2/slot_p04-floats-compressed.go, internal/codegen/goose2/runtime/slot_p04-floats-compressed.goose, internal/codegen/goose2/slot_p04-floats-compressed_test.go, compiler/carries_goose2_p04-floats-compressed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/goose2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_goose2 -v -count=1 -run "^TestSlot_Goose2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/goose2/'
TAGS: lang=goose2 slot=p04-floats-compressed surface=packet wave=secondary

## THE REPOSITORY

The clean-room schema workspace, with the goose2 target foundation already in
place: the packet and table emitter (`internal/codegen/goose2/goose2.go`), the
Goose runtime core (`internal/codegen/goose2/runtime.go`), and the 36 slot
stubs at their final paths — the generator `internal/codegen/goose2/slot_p04-floats-compressed.go`,
the runtime stub `internal/codegen/goose2/runtime/slot_p04-floats-compressed.goose`, the test
`internal/codegen/goose2/slot_p04-floats-compressed_test.go`, and the carries registration
`compiler/carries_goose2_p04-floats-compressed.go`. The foundation already carries `bool` and
bare `uint8..uint64` packet wire and Form-1 (variable-form) table framing, so
this card is standalone. The Goose language reference is `docs/lang/goose/`
(`goose_spec.md`, `stdlib.md`, `packages.md`, `testing.md`); read it before
writing any Goose. Work only in the clean-room schema workspace; list the
edited files in PATHS.

## THE STANDARD

Work only from the specification, never from an existing port. The port
plan is `docs/PORT-GOOSE2.md`; the Goose language reference is
`docs/lang/goose/` (`goose_spec.md`, `stdlib.md`, `packages.md`,
`testing.md`) — read it before writing any Goose. This slot is governed
by `docs/SPEC.md` §4.3 and `docs/PACKET-WIRE-ALGORITHM.md` §2.5 (compressed float write), §3.4 (compressed float read).

- float32/64: raw IEEE-754 bits; -0 and subnormals bit-exact; NaN and each infinity refused as non_finite_float on read.
- Compressed: steps=ceil(clamp((max-min)/res, 1, 4294967040)); wire_bits=bits_required(0, steps).
- Write: value checked finite and in [min,max] BEFORE quantizing; scaled rounds to f32 before +0.5; integer=floor(scaled+0.5) clamped to steps (quantization clamp only). No FMA.
- Read: integer>steps refuses; value=(integer/steps)*delta in f32, then +min.

Prove the emitted codec against the corpus oracles below, in the order
given, and never re-pin a golden under an unchanged schema. Never
hardcode fixture bytes: the test reads the `.bin`/`.bits`/`.dump`/`.json`
fixtures from the workspace and compares the emitted codec's output
byte-for-byte.

## THE TASK

Implement the `p04-floats-compressed` slot end to end in the clean-room schema workspace.

- **Go hook** — `internal/codegen/goose2/slot_p04-floats-compressed.go`: emit `float32`/`float64` and compressed-float fields
- **Runtime** — `internal/codegen/goose2/runtime/slot_p04-floats-compressed.goose`: carry raw IEEE-754 bit handling, the finite check, and compressed quantization/dequantization
- **Carries** — `compiler/carries_goose2_p04-floats-compressed.go`: stays empty — the packet surface has no compiler carry gate
- **Corpus vectors** — `testdata/wire/compressed_probe.bin/.bits`; `bench_packet.bin`; §6.4 `float.txt`/`double.txt`/`compressed_float.txt`
- **Positive round-trip** — write a value through the emitted codec, read it
  back, and assert byte-for-byte equality against the pinned golden, with the
  refusal latch clear.
- **Refusals** — NaN bits; +Inf bits; compressed integer steps+1; off-range finite write
- **NegativeControl** — `TestSlot_Goose2_P04FloatsCompressedNegativeControl`: write integer steps+1 into a compressed field copy; the read must refuse
- **Test** — `internal/codegen/goose2/slot_p04-floats-compressed_test.go` exposes `TestSlot_Goose2_P04FloatsCompressed`
  and `TestSlot_Goose2_P04FloatsCompressedNegativeControl`; both must be green under the
  DONE-WHEN command.

## PUBLIC TEXT

Technical description only: the wire contract this slot implements, the Goose
surface it emits, and the oracle it proves against. Publish no change request;
never rewrite history already shared.

## REPORT

Report the slot's result: the DONE-WHEN test run (green, including the
NegativeControl), the files created in PATHS, and the corpus oracles the test
proved against. Never hardcode fixture bytes — the test reads the fixtures
from the workspace and compares the emitted codec's output against them.
