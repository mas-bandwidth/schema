tier: pro
PATHS: internal/codegen/python2/slot_p05-int128-fixed.go, internal/codegen/python2/runtime/slot_p05-int128-fixed.py, internal/codegen/python2/slot_p05-int128-fixed_test.go, compiler/carries_python2_p05-int128-fixed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/python2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P05Int128Fixed(|NegativeControl)$" ./internal/codegen/python2/'
TAGS: lang=python2 slot=p05-int128-fixed surface=packet wave=secondary

# python2-p05-int128-fixed

## THE REPOSITORY

The repository is `mas-bandwidth/schema`: the schema compiler, its wire library and the conformance corpus. The `python2` target is the clean-room legacy backend documented in `docs/PORT-PYTHON2.md`, living under `internal/codegen/python2` with its registration file `compiler/target_python2.go`. The target's work is pre-wired into 36 hyphenated slots, one per named feature area, each as four stub files from the start — `slot_p05-int128-fixed.go`, `runtime/slot_p05-int128-fixed.py`, `slot_p05-int128-fixed_test.go` and `compiler/carries_python2_p05-int128-fixed.go`. The foundation already carries `bool` and bare `uint8..uint64` packet and form-1 table framing, so every slot builds on it and needs nothing else. This card fills the `p05-int128-fixed` slot. Work happens in the clean-room schema workspace; list the edited files in PATHS.

## THE STANDARD

`docs/PORT-PYTHON2.md` is the specification this port implements, written against the standard and the four algorithm pages only. The wire contract there states the bytes and refusals once; the algorithm pages restate them as steps. This slot's law is docs/SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.4, §3.3 int128/fixed.

- uint128 bare: two 64-bit values, low first. Bare int128 / ranged uint128 do not compile.
- int128 ranged via PUT_RANGED over 128 bits; bytes equal int64 where the range fits 64 bits.
- fixed(I,F): offset = raw-(min<<F) in bitlen(max-min)+F bits, groups from the bottom; min==max costs ZERO bits.
- Reader refuses offset above raw span; raw=(min<<F)+offset; exact round trip, never clamped.

The oracle is the packet-wire oracles in `testdata/wire/` (the `.bin`/`.bits` pairs and the `PACKET-WIRE-ALGORITHM.md` §6 proof list). No fixture byte may be hardcoded in the generator, the runtime or the test: every golden is read from disk at test time and compared, and every negative control mutates a temp copy, never a checked-in fixture.

## THE TASK

Fill the `p05-int128-fixed` slot. The Go hook is `slot_p05-int128-fixed.go` (`registerSlot(Slot{Name: "p05-int128-fixed", Hook: ...})`); the runtime portion is `internal/codegen/python2/runtime/slot_p05-int128-fixed.py`, imported by the emitted fragment; the carrier is `compiler/carries_python2_p05-int128-fixed.go` (`registerCarried` in slot order). The test `slot_p05-int128-fixed_test.go` calls `python2run` and nothing else, and proves, over one corpus:

- the positive round-trip: write the type and read it back bit-identical, matching the `.bin` bytes and the `.bits` count against `examples128/Ludicrous.schema; testdata/wire/ludicrous_state.bin/.bits; §6.4 fixed.txt/int128.txt/uint128.txt`.
- the refusals: fixed offset above raw span; truncation mid 128-bit group.
- the negative control: Raise a fixed offset one above span in a temp copy; refused.

The two tests are `TestSlot_Python2_P05Int128Fixed` and `TestSlot_Python2_P05Int128FixedNegativeControl`, both run by the `TEST`/`DONE-WHEN` command above.

## PUBLIC TEXT

The `p05-int128-fixed` slot of the `python2` target now carries its construct per `docs/PORT-PYTHON2.md` and the cited sections: the generated module emits the construct and reads it back under the named refusals, held by `TestSlot_Python2_P05Int128Fixed` and its `NegativeControl`. No fixture byte is hardcoded; every oracle is read from the corpus and every refusal is raised by name.

## REPORT

This is one of the 36 python2 slot briefs in `docs/briefs/python2/`. Report the slot green under `TEST`/`DONE-WHEN` above, list the four files in PATHS as the edited set, and name any refusal the corpus added.
