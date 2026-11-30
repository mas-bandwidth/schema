tier: pro
PATHS: internal/codegen/python2/slot_p04-floats-compressed.go, internal/codegen/python2/runtime/slot_p04-floats-compressed.py, internal/codegen/python2/slot_p04-floats-compressed_test.go, compiler/carries_python2_p04-floats-compressed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/python2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/python2/'
TAGS: lang=python2 slot=p04-floats-compressed surface=packet wave=secondary

# python2-p04-floats-compressed

## THE REPOSITORY

The repository is `mas-bandwidth/schema`: the schema compiler, its wire library and the conformance corpus. The `python2` target is the clean-room legacy backend documented in `docs/PORT-PYTHON2.md`, living under `internal/codegen/python2` with its registration file `compiler/target_python2.go`. The target's work is pre-wired into 36 hyphenated slots, one per named feature area, each as four stub files from the start — `slot_p04-floats-compressed.go`, `runtime/slot_p04-floats-compressed.py`, `slot_p04-floats-compressed_test.go` and `compiler/carries_python2_p04-floats-compressed.go`. The foundation already carries `bool` and bare `uint8..uint64` packet and form-1 table framing, so every slot builds on it and needs nothing else. This card fills the `p04-floats-compressed` slot. Work happens in the clean-room schema workspace; list the edited files in PATHS.

## THE STANDARD

`docs/PORT-PYTHON2.md` is the specification this port implements, written against the standard and the four algorithm pages only. The wire contract there states the bytes and refusals once; the algorithm pages restate them as steps. This slot's law is docs/SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.5 write, §3.4 read.

- float32/64: raw IEEE-754 bits; -0 and subnormals bit-exact; NaN and each infinity refused as non_finite_float on read.
- Compressed: steps=ceil(clamp((max-min)/res,1,4294967040)); wire_bits=bits_required(0,steps).
- Write: value checked finite and in [min,max] BEFORE quantizing; scaled rounds to f32 before +0.5; integer=floor(scaled+0.5) clamped to steps (quantization clamp only). No FMA.
- Read: integer>steps refuses; value=(integer/steps)*delta in f32, then +min.

The oracle is the packet-wire oracles in `testdata/wire/` (the `.bin`/`.bits` pairs and the `PACKET-WIRE-ALGORITHM.md` §6 proof list). No fixture byte may be hardcoded in the generator, the runtime or the test: every golden is read from disk at test time and compared, and every negative control mutates a temp copy, never a checked-in fixture.

## THE TASK

Fill the `p04-floats-compressed` slot. The Go hook is `slot_p04-floats-compressed.go` (`registerSlot(Slot{Name: "p04-floats-compressed", Hook: ...})`); the runtime portion is `internal/codegen/python2/runtime/slot_p04-floats-compressed.py`, imported by the emitted fragment; the carrier is `compiler/carries_python2_p04-floats-compressed.go` (`registerCarried` in slot order). The test `slot_p04-floats-compressed_test.go` calls `python2run` and nothing else, and proves, over one corpus:

- the positive round-trip: write the type and read it back bit-identical, matching the `.bin` bytes and the `.bits` count against `testdata/wire/compressed_probe.bin/.bits; bench_packet.bin; §6.4 float.txt/double.txt/compressed_float.txt`.
- the refusals: NaN bits; +Inf bits; compressed integer steps+1; off-range finite write.
- the negative control: Write integer steps+1 into a compressed field copy; the read must refuse.

The two tests are `TestSlot_Python2_P04FloatsCompressed` and `TestSlot_Python2_P04FloatsCompressedNegativeControl`, both run by the `TEST`/`DONE-WHEN` command above.

## PUBLIC TEXT

The `p04-floats-compressed` slot of the `python2` target now carries its construct per `docs/PORT-PYTHON2.md` and the cited sections: the generated module emits the construct and reads it back under the named refusals, held by `TestSlot_Python2_P04FloatsCompressed` and its `NegativeControl`. No fixture byte is hardcoded; every oracle is read from the corpus and every refusal is raised by name.

## REPORT

This is one of the 36 python2 slot briefs in `docs/briefs/python2/`. Report the slot green under `TEST`/`DONE-WHEN` above, list the four files in PATHS as the edited set, and name any refusal the corpus added.
