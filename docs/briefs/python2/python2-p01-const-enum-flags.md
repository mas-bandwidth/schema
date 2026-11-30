tier: pro
PATHS: internal/codegen/python2/slot_p01-const-enum-flags.go, internal/codegen/python2/runtime/slot_p01-const-enum-flags.py, internal/codegen/python2/slot_p01-const-enum-flags_test.go, compiler/carries_python2_p01-const-enum-flags.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/python2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P01ConstEnumFlags(|NegativeControl)$" ./internal/codegen/python2/'
TAGS: lang=python2 slot=p01-const-enum-flags surface=packet wave=secondary

# python2-p01-const-enum-flags

## THE REPOSITORY

The repository is `mas-bandwidth/schema`: the schema compiler, its wire library and the conformance corpus. The `python2` target is the clean-room legacy backend documented in `docs/PORT-PYTHON2.md`, living under `internal/codegen/python2` with its registration file `compiler/target_python2.go`. The target's work is pre-wired into 36 hyphenated slots, one per named feature area, each as four stub files from the start — `slot_p01-const-enum-flags.go`, `runtime/slot_p01-const-enum-flags.py`, `slot_p01-const-enum-flags_test.go` and `compiler/carries_python2_p01-const-enum-flags.go`. The foundation already carries `bool` and bare `uint8..uint64` packet and form-1 table framing, so every slot builds on it and needs nothing else. This card fills the `p01-const-enum-flags` slot. Work happens in the clean-room schema workspace; list the edited files in PATHS.

## THE STANDARD

`docs/PORT-PYTHON2.md` is the specification this port implements, written against the standard and the four algorithm pages only. The wire contract there states the bytes and refusals once; the algorithm pages restate them as steps. This slot's law is docs/SPEC.md §4.8, §4.10; PACKET-WIRE-ALGORITHM §2.2, §2.4.

- const(V,N): emit V in exactly N bits; reader refuses any value != V.
- reserved(N): emit 0; reader refuses any nonzero reserved bit.
- enum: PUT_RANGED(ordinal,0,Max) with Max = variant count (None=0, dense from 1); reader GET_RANGED so every value names a variant.
- flags: W raw bits (W = variant count or widened max); every pattern legal on read; writer asserts value < 2^W when W<64.
- Field-order items in the bit stream: no ids, no padding unless the schema writes align.

The oracle is the packet-wire oracles in `testdata/wire/` (the `.bin`/`.bits` pairs and the `PACKET-WIRE-ALGORITHM.md` §6 proof list). No fixture byte may be hardcoded in the generator, the runtime or the test: every golden is read from disk at test time and compared, and every negative control mutates a temp copy, never a checked-in fixture.

## THE TASK

Fill the `p01-const-enum-flags` slot. The Go hook is `slot_p01-const-enum-flags.go` (`registerSlot(Slot{Name: "p01-const-enum-flags", Hook: ...})`); the runtime portion is `internal/codegen/python2/runtime/slot_p01-const-enum-flags.py`, imported by the emitted fragment; the carrier is `compiler/carries_python2_p01-const-enum-flags.go` (`registerCarried` in slot order). The test `slot_p01-const-enum-flags_test.go` calls `python2run` and nothing else, and proves, over one corpus:

- the positive round-trip: write the type and read it back bit-identical, matching the `.bin` bytes and the `.bits` count against `examples/Wire.schema; testdata/wire/probe_header.bin/.bits; probearray.bin (Weapon enum); shipcreate_flags.bin`.
- the refusals: const mismatch in probe_header; nonzero reserved bits; enum ordinal above variant count in headroom.
- the negative control: Flip one const bit in a probe_header temp copy; the read must refuse.

The two tests are `TestSlot_Python2_P01ConstEnumFlags` and `TestSlot_Python2_P01ConstEnumFlagsNegativeControl`, both run by the `TEST`/`DONE-WHEN` command above.

## PUBLIC TEXT

The `p01-const-enum-flags` slot of the `python2` target now carries its construct per `docs/PORT-PYTHON2.md` and the cited sections: the generated module emits the construct and reads it back under the named refusals, held by `TestSlot_Python2_P01ConstEnumFlags` and its `NegativeControl`. No fixture byte is hardcoded; every oracle is read from the corpus and every refusal is raised by name.

## REPORT

This is one of the 36 python2 slot briefs in `docs/briefs/python2/`. Report the slot green under `TEST`/`DONE-WHEN` above, list the four files in PATHS as the edited set, and name any refusal the corpus added.
