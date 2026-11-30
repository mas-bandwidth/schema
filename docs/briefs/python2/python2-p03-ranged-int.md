tier: pro
PATHS: internal/codegen/python2/slot_p03-ranged-int.go, internal/codegen/python2/runtime/slot_p03-ranged-int.py, internal/codegen/python2/slot_p03-ranged-int_test.go, compiler/carries_python2_p03-ranged-int.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P03RangedInt(|NegativeControl)$" ./internal/codegen/python2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P03RangedInt(|NegativeControl)$" ./internal/codegen/python2/'
TAGS: lang=python2 slot=p03-ranged-int surface=packet wave=secondary

# python2-p03-ranged-int

## THE REPOSITORY

The repository is `mas-bandwidth/schema`: the schema compiler, its wire library and the conformance corpus. The `python2` target is the clean-room legacy backend documented in `docs/PORT-PYTHON2.md`, living under `internal/codegen/python2` with its registration file `compiler/target_python2.go`. The target's work is pre-wired into 36 hyphenated slots, one per named feature area, each as four stub files from the start — `slot_p03-ranged-int.go`, `runtime/slot_p03-ranged-int.py`, `slot_p03-ranged-int_test.go` and `compiler/carries_python2_p03-ranged-int.go`. The foundation already carries `bool` and bare `uint8..uint64` packet and form-1 table framing, so every slot builds on it and needs nothing else. This card fills the `p03-ranged-int` slot. Work happens in the clean-room schema workspace; list the edited files in PATHS.

## THE STANDARD

`docs/PORT-PYTHON2.md` is the specification this port implements, written against the standard and the four algorithm pages only. The wire contract there states the bytes and refusals once; the algorithm pages restate them as steps. This slot's law is docs/SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.1, §2.4 PUT_RANGED, §3.2 GET_RANGED.

- bits_required = 0 iff min==max else bitlen(max-min), in the range's own width.
- Write offset = unsigned(value)-unsigned(min) via PUT_GROUPS32, low group first.
- Read refuses iff offset > unsigned(max)-unsigned(min); reject, never clamp.
- Unsigned domain end to end (ranges crossing zero, spans > 2^31). Degenerate range: zero bits, failed stream still refuses.

The oracle is the packet-wire oracles in `testdata/wire/` (the `.bin`/`.bits` pairs and the `PACKET-WIRE-ALGORITHM.md` §6 proof list). No fixture byte may be hardcoded in the generator, the runtime or the test: every golden is read from disk at test time and compared, and every negative control mutates a temp copy, never a checked-in fixture.

## THE TASK

Fill the `p03-ranged-int` slot. The Go hook is `slot_p03-ranged-int.go` (`registerSlot(Slot{Name: "p03-ranged-int", Hook: ...})`); the runtime portion is `internal/codegen/python2/runtime/slot_p03-ranged-int.py`, imported by the emitted fragment; the carrier is `compiler/carries_python2_p03-ranged-int.go` (`registerCarried` in slot order). The test `slot_p03-ranged-int_test.go` calls `python2run` and nothing else, and proves, over one corpus:

- the positive round-trip: write the type and read it back bit-identical, matching the `.bin` bytes and the `.bits` count against `testdata/wire/bench_ints.bin/.bits; examples/Types.schema; examples/Degenerate.schema`.
- the refusals: all-ones offset above the span; ranged count outside [Min,N].
- the negative control: Set every bit of a small ranged field (offset above span) in a temp copy; the read must refuse.

The two tests are `TestSlot_Python2_P03RangedInt` and `TestSlot_Python2_P03RangedIntNegativeControl`, both run by the `TEST`/`DONE-WHEN` command above.

## PUBLIC TEXT

The `p03-ranged-int` slot of the `python2` target now carries its construct per `docs/PORT-PYTHON2.md` and the cited sections: the generated module emits the construct and reads it back under the named refusals, held by `TestSlot_Python2_P03RangedInt` and its `NegativeControl`. No fixture byte is hardcoded; every oracle is read from the corpus and every refusal is raised by name.

## REPORT

This is one of the 36 python2 slot briefs in `docs/briefs/python2/`. Report the slot green under `TEST`/`DONE-WHEN` above, list the four files in PATHS as the edited set, and name any refusal the corpus added.
