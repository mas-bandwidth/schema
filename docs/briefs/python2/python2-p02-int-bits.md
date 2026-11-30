tier: pro
PATHS: internal/codegen/python2/slot_p02-int-bits.go, internal/codegen/python2/runtime/slot_p02-int-bits.py, internal/codegen/python2/slot_p02-int-bits_test.go, compiler/carries_python2_p02-int-bits.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P02IntBits(|NegativeControl)$" ./internal/codegen/python2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_python2 -v -count=1 -run "^TestSlot_Python2_P02IntBits(|NegativeControl)$" ./internal/codegen/python2/'
TAGS: lang=python2 slot=p02-int-bits surface=packet wave=secondary

# python2-p02-int-bits

## THE REPOSITORY

The repository is `mas-bandwidth/schema`: the schema compiler, its wire library and the conformance corpus. The `python2` target is the clean-room legacy backend documented in `docs/PORT-PYTHON2.md`, living under `internal/codegen/python2` with its registration file `compiler/target_python2.go`. The target's work is pre-wired into 36 hyphenated slots, one per named feature area, each as four stub files from the start — `slot_p02-int-bits.go`, `runtime/slot_p02-int-bits.py`, `slot_p02-int-bits_test.go` and `compiler/carries_python2_p02-int-bits.go`. The foundation already carries `bool` and bare `uint8..uint64` packet and form-1 table framing, so every slot builds on it and needs nothing else. This card fills the `p02-int-bits` slot. Work happens in the clean-room schema workspace; list the edited files in PATHS.

## THE STANDARD

`docs/PORT-PYTHON2.md` is the specification this port implements, written against the standard and the four algorithm pages only. The wire contract there states the bytes and refusals once; the algorithm pages restate them as steps. This slot's law is docs/SPEC.md §4.3, §4.6; PACKET-WIRE-ALGORITHM §1.1, §1.4, §2.4.

- bits(N): PUT_VALUE(value,N), N in [1,64]; wider than 32 splits low-32 first.
- bare intN/uintN: exactly N raw bits; signed casts to same-width unsigned first (sign-extension corrupts).
- bool: one bit. Exhaustion mid-field refuses (bits_read+n <= 8*num_bytes checked first).
- PUT_BITS/GET_BITS width is [1,32]; degenerate widths emit no call.

The oracle is the packet-wire oracles in `testdata/wire/` (the `.bin`/`.bits` pairs and the `PACKET-WIRE-ALGORITHM.md` §6 proof list). No fixture byte may be hardcoded in the generator, the runtime or the test: every golden is read from disk at test time and compared, and every negative control mutates a temp copy, never a checked-in fixture.

## THE TASK

Fill the `p02-int-bits` slot. The Go hook is `slot_p02-int-bits.go` (`registerSlot(Slot{Name: "p02-int-bits", Hook: ...})`); the runtime portion is `internal/codegen/python2/runtime/slot_p02-int-bits.py`, imported by the emitted fragment; the carrier is `compiler/carries_python2_p02-int-bits.go` (`registerCarried` in slot order). The test `slot_p02-int-bits_test.go` calls `python2run` and nothing else, and proves, over one corpus:

- the positive round-trip: write the type and read it back bit-identical, matching the `.bin` bytes and the `.bits` count against `examples/Wire.schema (bits 9/33/64); testdata/wire/probebits.bin/.bits; bench_bits.bin/.bits`.
- the refusals: truncated final byte; write value not fitting declared width.
- the negative control: Truncate probebits by one byte in a temp copy; reads past the end must refuse.

The two tests are `TestSlot_Python2_P02IntBits` and `TestSlot_Python2_P02IntBitsNegativeControl`, both run by the `TEST`/`DONE-WHEN` command above.

## PUBLIC TEXT

The `p02-int-bits` slot of the `python2` target now carries its construct per `docs/PORT-PYTHON2.md` and the cited sections: the generated module emits the construct and reads it back under the named refusals, held by `TestSlot_Python2_P02IntBits` and its `NegativeControl`. No fixture byte is hardcoded; every oracle is read from the corpus and every refusal is raised by name.

## REPORT

This is one of the 36 python2 slot briefs in `docs/briefs/python2/`. Report the slot green under `TEST`/`DONE-WHEN` above, list the four files in PATHS as the edited set, and name any refusal the corpus added.
