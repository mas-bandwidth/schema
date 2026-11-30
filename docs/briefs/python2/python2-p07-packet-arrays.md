tier: pro
PATHS: internal/codegen/python2/slot_p07-packet-arrays.go, internal/codegen/python2/runtime/slot_p07-packet-arrays.py, internal/codegen/python2/slot_p07-packet-arrays_test.go, compiler/carries_python2_p07-packet-arrays.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/python2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P07PacketArrays(|NegativeControl)$" ./internal/codegen/python2/'
TAGS: lang=python2 slot=p07-packet-arrays surface=packet wave=secondary

# python2-p07-packet-arrays

## THE REPOSITORY

The repository is `mas-bandwidth/schema`: the schema compiler, its wire library and the conformance corpus. The `python2` target is the clean-room legacy backend documented in `docs/PORT-PYTHON2.md`, living under `internal/codegen/python2` with its registration file `compiler/target_python2.go`. The target's work is pre-wired into 36 hyphenated slots, one per named feature area, each as four stub files from the start — `slot_p07-packet-arrays.go`, `runtime/slot_p07-packet-arrays.py`, `slot_p07-packet-arrays_test.go` and `compiler/carries_python2_p07-packet-arrays.go`. The foundation already carries `bool` and bare `uint8..uint64` packet and form-1 table framing, so every slot builds on it and needs nothing else. This card fills the `p07-packet-arrays` slot. Work happens in the clean-room schema workspace; list the edited files in PATHS.

## THE STANDARD

`docs/PORT-PYTHON2.md` is the specification this port implements, written against the standard and the four algorithm pages only. The wire contract there states the bytes and refusals once; the algorithm pages restate them as steps. This slot's law is docs/SPEC.md §4.6; PACKET-WIRE-ALGORITHM §2.3, §3.3.

- [N]T: N elements back to back, no count.
- [Min..N]T/[..N]T: count as PUT_RANGED over [Min,N], then that many elements; count bounded before iteration in every build.
- Elements past used count not rewritten. Bulk [N]uint8 only at a proven byte boundary, else a per-byte loop.

The oracle is the packet-wire oracles in `testdata/wire/` (the `.bin`/`.bits` pairs and the `PACKET-WIRE-ALGORITHM.md` §6 proof list). No fixture byte may be hardcoded in the generator, the runtime or the test: every golden is read from disk at test time and compared, and every negative control mutates a temp copy, never a checked-in fixture.

## THE TASK

Fill the `p07-packet-arrays` slot. The Go hook is `slot_p07-packet-arrays.go` (`registerSlot(Slot{Name: "p07-packet-arrays", Hook: ...})`); the runtime portion is `internal/codegen/python2/runtime/slot_p07-packet-arrays.py`, imported by the emitted fragment; the carrier is `compiler/carries_python2_p07-packet-arrays.go` (`registerCarried` in slot order). The test `slot_p07-packet-arrays_test.go` calls `python2run` and nothing else, and proves, over one corpus:

- the positive round-trip: write the type and read it back bit-identical, matching the `.bin` bytes and the `.bits` count against `examples/Wire.schema counted [1..8]; testdata/wire/probearray.bin/.bits; bench_ints.bin`.
- the refusals: count below Min and above N; array truncated mid-element.
- the negative control: Set a counted count to N+1 in a temp copy; refuse before iterating.

The two tests are `TestSlot_Python2_P07PacketArrays` and `TestSlot_Python2_P07PacketArraysNegativeControl`, both run by the `TEST`/`DONE-WHEN` command above.

## PUBLIC TEXT

The `p07-packet-arrays` slot of the `python2` target now carries its construct per `docs/PORT-PYTHON2.md` and the cited sections: the generated module emits the construct and reads it back under the named refusals, held by `TestSlot_Python2_P07PacketArrays` and its `NegativeControl`. No fixture byte is hardcoded; every oracle is read from the corpus and every refusal is raised by name.

## REPORT

This is one of the 36 python2 slot briefs in `docs/briefs/python2/`. Report the slot green under `TEST`/`DONE-WHEN` above, list the four files in PATHS as the edited set, and name any refusal the corpus added.
