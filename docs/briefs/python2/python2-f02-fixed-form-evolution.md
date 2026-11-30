tier: pro
PATHS: internal/codegen/python2/slot_f02-fixed-form-evolution.go, internal/codegen/python2/runtime/slot_f02-fixed-form-evolution.py, internal/codegen/python2/slot_f02-fixed-form-evolution_test.go, compiler/carries_python2_f02-fixed-form-evolution.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/python2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/python2/'
TAGS: lang=python2 slot=f02-fixed-form-evolution surface=fixed wave=secondary

# python2-f02-fixed-form-evolution

## THE REPOSITORY

The repository is `mas-bandwidth/schema`: the schema compiler, its wire library and the conformance corpus. The `python2` target is the clean-room legacy backend documented in `docs/PORT-PYTHON2.md`, living under `internal/codegen/python2` with its registration file `compiler/target_python2.go`. The target's work is pre-wired into 36 hyphenated slots, one per named feature area, each as four stub files from the start — `slot_f02-fixed-form-evolution.go`, `runtime/slot_f02-fixed-form-evolution.py`, `slot_f02-fixed-form-evolution_test.go` and `compiler/carries_python2_f02-fixed-form-evolution.go`. The foundation already carries `bool` and bare `uint8..uint64` packet and form-1 table framing, so every slot builds on it and needs nothing else. This card fills the `f02-fixed-form-evolution` slot. Work happens in the clean-room schema workspace; list the edited files in PATHS.

## THE STANDARD

`docs/PORT-PYTHON2.md` is the specification this port implements, written against the standard and the four algorithm pages only. The wire contract there states the bytes and refusals once; the algorithm pages restate them as steps. This slot's law is docs/FIXED-FORM-ALGORITHM.md evolution.

- Reads layouts recorded in the lineage lock, including retired ones, under writer-range rules.
- Invented layouts refuse; this slot builds on f01-fixed-form-core, which lands first in slot order.

The oracle is the fixed-form oracles in `internal/fixedvector` and `tables/`. No fixture byte may be hardcoded in the generator, the runtime or the test: every golden is read from disk at test time and compared, and every negative control mutates a temp copy, never a checked-in fixture.

## THE TASK

Fill the `f02-fixed-form-evolution` slot. The Go hook is `slot_f02-fixed-form-evolution.go` (`registerSlot(Slot{Name: "f02-fixed-form-evolution", Hook: ...})`); the runtime portion is `internal/codegen/python2/runtime/slot_f02-fixed-form-evolution.py`, imported by the emitted fragment; the carrier is `compiler/carries_python2_f02-fixed-form-evolution.go` (`registerCarried` in slot order). The test `slot_f02-fixed-form-evolution_test.go` calls `python2run` and nothing else, and proves, over one corpus:

- the positive round-trip: save a fixed instance and load it back, fields landing at their settled offsets byte-identical to the oracle against `internal/fixedvector evolution vectors; retired-layout cases`.
- the refusals: layout absent from lock; retired layout past writer range.
- the negative control: Present an unrecorded layout id in a temp copy; refused.

The two tests are `TestSlot_Python2_F02FixedFormEvolution` and `TestSlot_Python2_F02FixedFormEvolutionNegativeControl`, both run by the `TEST`/`DONE-WHEN` command above.

## PUBLIC TEXT

The `f02-fixed-form-evolution` slot of the `python2` target now carries its construct per `docs/PORT-PYTHON2.md` and the cited sections: the generated module emits the construct and reads it back under the named refusals, held by `TestSlot_Python2_F02FixedFormEvolution` and its `NegativeControl`. No fixture byte is hardcoded; every oracle is read from the corpus and every refusal is raised by name.

## REPORT

This is one of the 36 python2 slot briefs in `docs/briefs/python2/`. Report the slot green under `TEST`/`DONE-WHEN` above, list the four files in PATHS as the edited set, and name any refusal the corpus added.
