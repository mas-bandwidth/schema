tier: pro
PATHS: internal/codegen/python2/slot_t06-table-by-value-pointers.go, internal/codegen/python2/runtime/slot_t06-table-by-value-pointers.py, internal/codegen/python2/slot_t06-table-by-value-pointers_test.go, compiler/carries_python2_t06-table-by-value-pointers.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_T06TableByValuePointers(|NegativeControl)$" ./internal/codegen/python2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_T06TableByValuePointers(|NegativeControl)$" ./internal/codegen/python2/'
TAGS: lang=python2 slot=t06-table-by-value-pointers surface=table wave=secondary

# python2-t06-table-by-value-pointers

## THE REPOSITORY

The repository is `mas-bandwidth/schema`: the schema compiler, its wire library and the conformance corpus. The `python2` target is the clean-room legacy backend documented in `docs/PORT-PYTHON2.md`, living under `internal/codegen/python2` with its registration file `compiler/target_python2.go`. The target's work is pre-wired into 36 hyphenated slots, one per named feature area, each as four stub files from the start — `slot_t06-table-by-value-pointers.go`, `runtime/slot_t06-table-by-value-pointers.py`, `slot_t06-table-by-value-pointers_test.go` and `compiler/carries_python2_t06-table-by-value-pointers.go`. The foundation already carries `bool` and bare `uint8..uint64` packet and form-1 table framing, so every slot builds on it and needs nothing else. This card fills the `t06-table-by-value-pointers` slot. Work happens in the clean-room schema workspace; list the edited files in PATHS.

## THE STANDARD

`docs/PORT-PYTHON2.md` is the specification this port implements, written against the standard and the four algorithm pages only. The wire contract there states the bytes and refusals once; the algorithm pages restate them as steps. This slot's law is docs/SPEC-TABLES.md §3 pointers.

- References name id-table slots, never invented byte offsets.
- Dangling or wrong-kind references refuse; target decoded at its table position.

The oracle is the table-wire oracles in `tables/` and `testdata/conformance/tables` (the report rows and pinned JSON/dump files). No fixture byte may be hardcoded in the generator, the runtime or the test: every golden is read from disk at test time and compared, and every negative control mutates a temp copy, never a checked-in fixture.

## THE TASK

Fill the `t06-table-by-value-pointers` slot. The Go hook is `slot_t06-table-by-value-pointers.go` (`registerSlot(Slot{Name: "t06-table-by-value-pointers", Hook: ...})`); the runtime portion is `internal/codegen/python2/runtime/slot_t06-table-by-value-pointers.py`, imported by the emitted fragment; the carrier is `compiler/carries_python2_t06-table-by-value-pointers.go` (`registerCarried` in slot order). The test `slot_t06-table-by-value-pointers_test.go` calls `python2run` and nothing else, and proves, over one corpus:

- the positive round-trip: save the table and load it back, the §4 verdict read/refused matching the report rows against `tables/pointers`.
- the refusals: reference past id table end; wrong-kind reference.
- the negative control: Point a reference past the id table in a temp copy; refused.

The two tests are `TestSlot_Python2_T06TableByValuePointers` and `TestSlot_Python2_T06TableByValuePointersNegativeControl`, both run by the `TEST`/`DONE-WHEN` command above.

## PUBLIC TEXT

The `t06-table-by-value-pointers` slot of the `python2` target now carries its construct per `docs/PORT-PYTHON2.md` and the cited sections: the generated module emits the construct and reads it back under the named refusals, held by `TestSlot_Python2_T06TableByValuePointers` and its `NegativeControl`. No fixture byte is hardcoded; every oracle is read from the corpus and every refusal is raised by name.

## REPORT

This is one of the 36 python2 slot briefs in `docs/briefs/python2/`. Report the slot green under `TEST`/`DONE-WHEN` above, list the four files in PATHS as the edited set, and name any refusal the corpus added.
