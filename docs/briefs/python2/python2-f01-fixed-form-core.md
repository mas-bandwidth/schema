tier: pro
PATHS: internal/codegen/python2/slot_f01-fixed-form-core.go, internal/codegen/python2/runtime/slot_f01-fixed-form-core.py, internal/codegen/python2/slot_f01-fixed-form-core_test.go, compiler/carries_python2_f01-fixed-form-core.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/python2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/python2/'
TAGS: lang=python2 slot=f01-fixed-form-core surface=fixed wave=secondary

# python2-f01-fixed-form-core

## THE REPOSITORY

The repository is `mas-bandwidth/schema`: the schema compiler, its wire library and the conformance corpus. The `python2` target is the clean-room legacy backend documented in `docs/PORT-PYTHON2.md`, living under `internal/codegen/python2` with its registration file `compiler/target_python2.go`. The target's work is pre-wired into 36 hyphenated slots, one per named feature area, each as four stub files from the start — `slot_f01-fixed-form-core.go`, `runtime/slot_f01-fixed-form-core.py`, `slot_f01-fixed-form-core_test.go` and `compiler/carries_python2_f01-fixed-form-core.go`. The foundation already carries `bool` and bare `uint8..uint64` packet and form-1 table framing, so every slot builds on it and needs nothing else. This card fills the `f01-fixed-form-core` slot. Work happens in the clean-room schema workspace; list the edited files in PATHS.

## THE STANDARD

`docs/PORT-PYTHON2.md` is the specification this port implements, written against the standard and the four algorithm pages only. The wire contract there states the bytes and refusals once; the algorithm pages restate them as steps. This slot's law is docs/FIXED-FORM-ALGORITHM.md form-3 core; internal/fixedvector.

- Fixed layout: fields at settled offsets in layout order through the fixed frame skeleton.
- Layout identity from the unit's lock/lineage, never from wire bytes; unheld layouts refuse.
- This slot is the base the other fixed slots need.

The oracle is the fixed-form oracles in `internal/fixedvector` and `tables/`. No fixture byte may be hardcoded in the generator, the runtime or the test: every golden is read from disk at test time and compared, and every negative control mutates a temp copy, never a checked-in fixture.

## THE TASK

Fill the `f01-fixed-form-core` slot. The Go hook is `slot_f01-fixed-form-core.go` (`registerSlot(Slot{Name: "f01-fixed-form-core", Hook: ...})`); the runtime portion is `internal/codegen/python2/runtime/slot_f01-fixed-form-core.py`, imported by the emitted fragment; the carrier is `compiler/carries_python2_f01-fixed-form-core.go` (`registerCarried` in slot order). The test `slot_f01-fixed-form-core_test.go` calls `python2run` and nothing else, and proves, over one corpus:

- the positive round-trip: save a fixed instance and load it back, fields landing at their settled offsets byte-identical to the oracle against `internal/fixedvector vectors; tables/block fixed instances`.
- the refusals: layout identity not in lock; frame truncated one byte.
- the negative control: Truncate a fixed frame in a temp copy; refused, never zero-filled.

The two tests are `TestSlot_Python2_F01FixedFormCore` and `TestSlot_Python2_F01FixedFormCoreNegativeControl`, both run by the `TEST`/`DONE-WHEN` command above.

## PUBLIC TEXT

The `f01-fixed-form-core` slot of the `python2` target now carries its construct per `docs/PORT-PYTHON2.md` and the cited sections: the generated module emits the construct and reads it back under the named refusals, held by `TestSlot_Python2_F01FixedFormCore` and its `NegativeControl`. No fixture byte is hardcoded; every oracle is read from the corpus and every refusal is raised by name.

## REPORT

This is one of the 36 python2 slot briefs in `docs/briefs/python2/`. Report the slot green under `TEST`/`DONE-WHEN` above, list the four files in PATHS as the edited set, and name any refusal the corpus added.
