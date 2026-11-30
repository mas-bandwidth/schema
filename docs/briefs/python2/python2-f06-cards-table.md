tier: pro
PATHS: internal/codegen/python2/slot_f06-cards-table.go, internal/codegen/python2/runtime/slot_f06-cards-table.py, internal/codegen/python2/slot_f06-cards-table_test.go, compiler/carries_python2_f06-cards-table.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_F06CardsTable(|NegativeControl)$" ./internal/codegen/python2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_F06CardsTable(|NegativeControl)$" ./internal/codegen/python2/'
TAGS: lang=python2 slot=f06-cards-table surface=fixed wave=secondary

# python2-f06-cards-table

## THE REPOSITORY

The repository is `mas-bandwidth/schema`: the schema compiler, its wire library and the conformance corpus. The `python2` target is the clean-room legacy backend documented in `docs/PORT-PYTHON2.md`, living under `internal/codegen/python2` with its registration file `compiler/target_python2.go`. The target's work is pre-wired into 36 hyphenated slots, one per named feature area, each as four stub files from the start — `slot_f06-cards-table.go`, `runtime/slot_f06-cards-table.py`, `slot_f06-cards-table_test.go` and `compiler/carries_python2_f06-cards-table.go`. The foundation already carries `bool` and bare `uint8..uint64` packet and form-1 table framing, so every slot builds on it and needs nothing else. This card fills the `f06-cards-table` slot. Work happens in the clean-room schema workspace; list the edited files in PATHS.

## THE STANDARD

`docs/PORT-PYTHON2.md` is the specification this port implements, written against the standard and the four algorithm pages only. The wire contract there states the bytes and refusals once; the algorithm pages restate them as steps. This slot's law is docs/FIXED-FORM-ALGORITHM.md §1–§4 fixed-form core; tables/cards.

- Cards compose the table form for Card.schema; cards testdata is the oracle.
- Order: fixed identity (f01), then the table constructs Card.schema uses; builds on f01-fixed-form-core, t01-table-scalars, t06-table-by-value-pointers, t07-table-fixed-counted-arrays and t15-table-packet-types.

The oracle is the fixed-form oracles in `internal/fixedvector` and `tables/`. No fixture byte may be hardcoded in the generator, the runtime or the test: every golden is read from disk at test time and compared, and every negative control mutates a temp copy, never a checked-in fixture.

## THE TASK

Fill the `f06-cards-table` slot. The Go hook is `slot_f06-cards-table.go` (`registerSlot(Slot{Name: "f06-cards-table", Hook: ...})`); the runtime portion is `internal/codegen/python2/runtime/slot_f06-cards-table.py`, imported by the emitted fragment; the carrier is `compiler/carries_python2_f06-cards-table.go` (`registerCarried` in slot order). The test `slot_f06-cards-table_test.go` calls `python2run` and nothing else, and proves, over one corpus:

- the positive round-trip: save a fixed instance and load it back, fields landing at their settled offsets byte-identical to the oracle against `tables/cards, tables/cards/testdata`.
- the refusals: composition order wrong (bytes differ); packet-typed field violating packet refusals.
- the negative control: Flip a byte in a cards wire copy; refuse or rewrite-differ, never silently accept.

The two tests are `TestSlot_Python2_F06CardsTable` and `TestSlot_Python2_F06CardsTableNegativeControl`, both run by the `TEST`/`DONE-WHEN` command above.

## PUBLIC TEXT

The `f06-cards-table` slot of the `python2` target now carries its construct per `docs/PORT-PYTHON2.md` and the cited sections: the generated module emits the construct and reads it back under the named refusals, held by `TestSlot_Python2_F06CardsTable` and its `NegativeControl`. No fixture byte is hardcoded; every oracle is read from the corpus and every refusal is raised by name.

## REPORT

This is one of the 36 python2 slot briefs in `docs/briefs/python2/`. Report the slot green under `TEST`/`DONE-WHEN` above, list the four files in PATHS as the edited set, and name any refusal the corpus added.
