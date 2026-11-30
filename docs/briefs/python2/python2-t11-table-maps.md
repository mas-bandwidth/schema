tier: pro
PATHS: internal/codegen/python2/slot_t11-table-maps.go, internal/codegen/python2/runtime/slot_t11-table-maps.py, internal/codegen/python2/slot_t11-table-maps_test.go, compiler/carries_python2_t11-table-maps.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_T11TableMaps(|NegativeControl)$" ./internal/codegen/python2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_T11TableMaps(|NegativeControl)$" ./internal/codegen/python2/'
TAGS: lang=python2 slot=t11-table-maps surface=table wave=secondary

# python2-t11-table-maps

## THE REPOSITORY

The repository is `mas-bandwidth/schema`: the schema compiler, its wire library and the conformance corpus. The `python2` target is the clean-room legacy backend documented in `docs/PORT-PYTHON2.md`, living under `internal/codegen/python2` with its registration file `compiler/target_python2.go`. The target's work is pre-wired into 36 hyphenated slots, one per named feature area, each as four stub files from the start — `slot_t11-table-maps.go`, `runtime/slot_t11-table-maps.py`, `slot_t11-table-maps_test.go` and `compiler/carries_python2_t11-table-maps.go`. The foundation already carries `bool` and bare `uint8..uint64` packet and form-1 table framing, so every slot builds on it and needs nothing else. This card fills the `t11-table-maps` slot. Work happens in the clean-room schema workspace; list the edited files in PATHS.

## THE STANDARD

`docs/PORT-PYTHON2.md` is the specification this port implements, written against the standard and the four algorithm pages only. The wire contract there states the bytes and refusals once; the algorithm pages restate them as steps. This slot's law is docs/SPEC-TABLES.md §2.8 maps (wire in §3).

- Count then key/value pairs; count bounded before iteration.
- Repeated keys are damage (duplicate retired): refuse, never last-wins.
- Success fully initializes the map; refusal leaves output unspecified.

The oracle is the table-wire oracles in `tables/` and `testdata/conformance/tables` (the report rows and pinned JSON/dump files). No fixture byte may be hardcoded in the generator, the runtime or the test: every golden is read from disk at test time and compared, and every negative control mutates a temp copy, never a checked-in fixture.

## THE TASK

Fill the `t11-table-maps` slot. The Go hook is `slot_t11-table-maps.go` (`registerSlot(Slot{Name: "t11-table-maps", Hook: ...})`); the runtime portion is `internal/codegen/python2/runtime/slot_t11-table-maps.py`, imported by the emitted fragment; the carrier is `compiler/carries_python2_t11-table-maps.go` (`registerCarried` in slot order). The test `slot_t11-table-maps_test.go` calls `python2run` and nothing else, and proves, over one corpus:

- the positive round-trip: save the table and load it back, the §4 verdict read/refused matching the report rows against `tables/maps; MANIFEST map instances + report rows`.
- the refusals: repeated map key; count above bound.
- the negative control: Duplicate a map key in a temp copy; refused.

The two tests are `TestSlot_Python2_T11TableMaps` and `TestSlot_Python2_T11TableMapsNegativeControl`, both run by the `TEST`/`DONE-WHEN` command above.

## PUBLIC TEXT

The `t11-table-maps` slot of the `python2` target now carries its construct per `docs/PORT-PYTHON2.md` and the cited sections: the generated module emits the construct and reads it back under the named refusals, held by `TestSlot_Python2_T11TableMaps` and its `NegativeControl`. No fixture byte is hardcoded; every oracle is read from the corpus and every refusal is raised by name.

## REPORT

This is one of the 36 python2 slot briefs in `docs/briefs/python2/`. Report the slot green under `TEST`/`DONE-WHEN` above, list the four files in PATHS as the edited set, and name any refusal the corpus added.
