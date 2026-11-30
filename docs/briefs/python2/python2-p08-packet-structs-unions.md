tier: pro
PATHS: internal/codegen/python2/slot_p08-packet-structs-unions.go, internal/codegen/python2/runtime/slot_p08-packet-structs-unions.py, internal/codegen/python2/slot_p08-packet-structs-unions_test.go, compiler/carries_python2_p08-packet-structs-unions.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/python2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P08PacketStructsUnions(|NegativeControl)$" ./internal/codegen/python2/'
TAGS: lang=python2 slot=p08-packet-structs-unions surface=packet wave=secondary

# python2-p08-packet-structs-unions

## THE REPOSITORY

The repository is `mas-bandwidth/schema`: the schema compiler, its wire library and the conformance corpus. The `python2` target is the clean-room legacy backend documented in `docs/PORT-PYTHON2.md`, living under `internal/codegen/python2` with its registration file `compiler/target_python2.go`. The target's work is pre-wired into 36 hyphenated slots, one per named feature area, each as four stub files from the start — `slot_p08-packet-structs-unions.go`, `runtime/slot_p08-packet-structs-unions.py`, `slot_p08-packet-structs-unions_test.go` and `compiler/carries_python2_p08-packet-structs-unions.go`. The foundation already carries `bool` and bare `uint8..uint64` packet and form-1 table framing, so every slot builds on it and needs nothing else. This card fills the `p08-packet-structs-unions` slot. Work happens in the clean-room schema workspace; list the edited files in PATHS.

## THE STANDARD

`docs/PORT-PYTHON2.md` is the specification this port implements, written against the standard and the four algorithm pages only. The wire contract there states the bytes and refusals once; the algorithm pages restate them as steps. This slot's law is docs/SPEC.md §4.8; PACKET-WIRE-ALGORITHM §2.2 if/else, §2.6, §3.1, §3.5.

- Nested type reads/writes in place at the current bit offset.
- if/else: branch costs no bits; reader reads the taken side and ZEROES the other recursively.
- Union: tag via PUT_RANGED in bits_required(0,variant_count) (None=0), then only the selected arm; void arm = tag alone; empty union zero bits.
- Read: tag above count refuses; selected arm constructed with declared defaults on EVERY selection; unselected arms not rewritten.

The oracle is the packet-wire oracles in `testdata/wire/` (the `.bin`/`.bits` pairs and the `PACKET-WIRE-ALGORITHM.md` §6 proof list). No fixture byte may be hardcoded in the generator, the runtime or the test: every golden is read from disk at test time and compared, and every negative control mutates a temp copy, never a checked-in fixture.

## THE TASK

Fill the `p08-packet-structs-unions` slot. The Go hook is `slot_p08-packet-structs-unions.go` (`registerSlot(Slot{Name: "p08-packet-structs-unions", Hook: ...})`); the runtime portion is `internal/codegen/python2/runtime/slot_p08-packet-structs-unions.py`, imported by the emitted fragment; the carrier is `compiler/carries_python2_p08-packet-structs-unions.go` (`registerCarried` in slot order). The test `slot_p08-packet-structs-unions_test.go` calls `python2run` and nothing else, and proves, over one corpus:

- the positive round-trip: write the type and read it back bit-identical, matching the `.bin` bytes and the `.bits` count against `examples/Wire.schema; testdata/wire/probecollider.bin; examples/ArmDefaults.schema (byte 0x51); rigidbody_at_rest/moving if present`.
- the refusals: union tag variant_count+1; untaken if-side must read zeroes.
- the negative control: Set a union tag one above the count in a temp copy; refused.

The two tests are `TestSlot_Python2_P08PacketStructsUnions` and `TestSlot_Python2_P08PacketStructsUnionsNegativeControl`, both run by the `TEST`/`DONE-WHEN` command above.

## PUBLIC TEXT

The `p08-packet-structs-unions` slot of the `python2` target now carries its construct per `docs/PORT-PYTHON2.md` and the cited sections: the generated module emits the construct and reads it back under the named refusals, held by `TestSlot_Python2_P08PacketStructsUnions` and its `NegativeControl`. No fixture byte is hardcoded; every oracle is read from the corpus and every refusal is raised by name.

## REPORT

This is one of the 36 python2 slot briefs in `docs/briefs/python2/`. Report the slot green under `TEST`/`DONE-WHEN` above, list the four files in PATHS as the edited set, and name any refusal the corpus added.
