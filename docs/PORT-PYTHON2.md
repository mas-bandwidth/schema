# The python2 target — a clean-room port

This page is the specification a port implements `python2` from. It is written
against the standard and the four algorithm pages only — `docs/SPEC.md`,
`docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and
`docs/FIXED-FORM-ALGORITHM.md` — and never against an existing
`internal/codegen/*/` directory or anything under `generated/`. The target is
clean-room by rule: every name, layout and refusal below is derived from those
pages, from scratch.

## THE OVERVIEW

The `python2` target is a legacy, opt-in backend: the build tag
`//go:build schema_leg_python2`, the target name `python2` (`schema generate
--lang python2`), the generator package `internal/codegen/python2`, and the
target registration file `compiler/target_python2.go`. The tag keeps the
target out of the builtins until its packet surface has claims in
`compiler/*_test.go`; building with `-tags schema_leg_python2` turns
`--lang python2` on.

The target emits **Python 3.11+ source** — one `.py` module per schema file,
plus a vendored runtime — and its tests execute the emitted modules with
`python3`. "python2" is the target's registry name and build tag; it is not a
language-version claim. The emitted code and the runtime are Python 3.11+ and
run under the interpreter the harness names (`python3`).

The target implements two surfaces:

- **The packet wire** (`docs/PACKET-WIRE-ALGORITHM.md`): the LSB-first bit
  cursor of `docs/SPEC.md` §4.3, one `type`/`union` at a time, with no form
  byte, no framing and no self-description on the wire. The generated code is
  the wire's own knowledge.
- **The table wire, fixed form** (`docs/FIXED-FORM-ALGORITHM.md` §1–§4, and
  `docs/SPEC-TABLES.md` §3's form `3`): the layout, the header, the positional
  record and the one reader path. Form `3` is the arm a fixed table saves and
  loads.

The target is **clean-room**, which means exactly what it says for a port:
every design decision is re-derived from the standard. It is not a
transliteration of the C++ reference, which has accidents that are not law
(`docs/PACKET-WIRE-ALGORITHM.md` §8). The reference is the oracle, not the
specification.

## THE WIRE CONTRACT

The python2 target writes one wire, and it is the wire the standard states
once and the algorithm pages restate as steps. This section is the contract
the generated code and the runtime answer to; the shape (how Python gets
there) may differ, the bytes and refusals may not.

**The packet stream.** `docs/PACKET-WIRE-ALGORITHM.md` §1 states the stream as
a bit cursor over a byte buffer: LSB-first bit order (bit `i` lives in byte
`i/8` at bit position `i%8`), every multi-byte integer little-endian in the
serialize sense, and nothing aligned or padded unless the schema writes
`align` or a `string`/`bytes` payload forces a byte boundary. The primitives
are `PUT_BITS`/`GET_BITS` (width in `[1,32]`), `ALIGN`, `BYTES`, and the
low-32-first splitting of quantities wider than 32 bits (§1.1–§1.4). A read
allocation extends at least 8 bytes past the data; a write buffer is a
multiple of 8 bytes sized from `MaxBytes`; the logical length is
`bits_written` and the packet size is `CEIL8(bits_written)` after `FLUSH`.
`REFUSE` is total: nothing after it has a defined position.

**The packet oracle.** `docs/PACKET-WIRE-ALGORITHM.md` §6 is the proof list,
in order: the paired `BenchMixed` golden and variants, the packet-wire goldens
with their `.bits` counts, the packet-defaults fixtures, classic serialize's
shared corpora, selected-arm construction, the check suites, the per-refusal
negative controls, the bit-flip sweeps and the examples corpus. Matching the
bytes and missing the `.bits` count is still red (§6).

**The packet-end conformance vectors.** `testdata/wire/packet-end/README.md`
pins the three-way packet-end verdict on one type, `End`, whose only field is
`value uint8 | max = 5` (three wire bits), read by the generated public
`read_<T>`:

| file | bytes | bits | verdict |
|---|---|---|---|
| `exact.bin` | `03` | 3 | accepted |
| `trailing.bin` | `03 ff` | 3 | refused: one whole byte left after the object |
| `padding.bin` | `fb` | 3 | refused: the final byte's five unused bits are set |

These three are the minimal oracle the packet reader must hold: accept the
exact packet, refuse a trailing whole byte, refuse non-zero padding in the
final byte.

**The field encodings.** `docs/SPEC.md` §4.3 is the normative wire model, and
every row of its table is a packet-wire fact: ranged integers encode
`value − min` in exactly `bits_required(min, max)` bits; `align` pads zero and
the reader verifies the padding is zero; length prefixes are ranged integers;
a bare float is finite and rides as its IEEE-754 pattern (`-0` and subnormals
bit exact, NaN and each infinity refused as `non_finite_float`); `const` and
`reserved` are compared and refused; enums ride `[0, variant count]`; unions
ride a minimal tag then the selected arm alone. A ranged or union value above
the span is rejected, never clamped.

**The table wire.** `docs/SPEC-TABLES.md` §3 states the table wire and its
three forms. The fixed form is form byte `3`, an eight-byte hash, the layout,
then positional records; a packet carries no form byte at all (the one
exception, §3's "THE FIRST BYTE"). The python2 target reads and writes form
`3` through the algorithm pages below, and takes nothing from the variable
form's per-field reference framing — no kind byte, no id table, no terminator
(`docs/PACKET-WIRE-ALGORITHM.md` §8).

**The fixed-form algorithm.** `docs/FIXED-FORM-ALGORITHM.md` §1–§4 state the
form `3` steps the target implements:

- §1 — the layout: the writer's whole type flattened as
  `u32 count, count * Entry` (17 bytes each), walked pre-order, with the
  closed kind set and the synthetic children's ids. The seven layout rules
  (§1.1) and the size/shape table (§1.2) are the lock's and the oracle's
  validation; a layout arriving on the wire is looked up by hash and compared,
  never walked.
- §2 — the file and the framings: the form byte, seven reserved zero bytes,
  the hash, the layout's byte length, the layout, then records back to back.
  The reserved bytes are refused nonzero; the two `u32`s at offset 16 are the
  layout length then the entry count.
- §3 — the record and the writer: fields in declared order at their declared
  storage width, little-endian, nothing padded, no per-field reference; a
  write stores the live extent onto a zeroed template and stops.
- §4 — the reader, ONE path: one loop over one plan, prefill, run, scatter and
  the bounds pass; a count, length, present flag or union tag past its bound
  refuses by name before any destination byte lands, and every dead byte is
  held to zero.

The three forms' framing (form byte, header, hash) is `docs/SPEC-TABLES.md`
§3's own rule, cited here so the target reads and writes the fixed form under
it.

## NAMES

Generated names are deterministic to the byte (`docs/SPEC.md` §6.1): two runs
over the same unit yield the same bytes, and the golden gate pins them.

**Files.** One module per schema file: `<Base>.py`, where `<Base>` is the
schema file's base name — `Constants.schema` emits `Constants.py`,
`Wire.schema` emits `Wire.py`. The extension is `py`, never `python`
(`compiler/newleg.go`'s recipe). Every emitted file opens with the
"Code generated by the schema compiler … DO NOT EDIT." line and the standard
header.

**Packet entrypoints.** For every `type` and every `union`, the module exports
one encode and one decode entrypoint per declared name, in snake_case with the
package/type words attached so the type name is always in the function name
(`docs/SPEC.md` §6.1):

- `write_<name>(stream, value)` — encode; returns the bytes written after
  `FLUSH`, or refuses by raising the runtime's named refusal.
- `read_<name>(stream)` — decode; returns the value, or refuses by raising the
  runtime's named refusal.
- `write_<name>_bits(value)` / `read_<name>_bits(data, num_bits)` — the framed
  forms, as the second entry the way a binary-without-position target needs it:
  the `_bits` reader returns `(value, bits_read)` so a second object frames
  behind the first at `(bits_read + 7) // 8` bytes. The name is claimed like
  any generated name, so a `type FrameBits` beside a `type Frame` is refused
  rather than silently merged.

Per module, the size constants and the protocol id ride beside the codec:
`max_bits_<name>`, `max_bytes_<name>` (rounded up to the 8-byte write-buffer
granularity), and the unit's `protocol_id`.

**Table entrypoints.** For every fixed `table` the module exports a save/load
pair, the form-`3` codec's surface:

- `save_<name>(table) -> bytes` — the fixed-form write: header, layout, then
  records, returning the file image; refuses a value off its declared range by
  name, and clamps nothing.
- `load_<name>(data) -> table` — the one reader path, form `3`, returning the
  decoded record; refuses by name on the conditions `docs/FIXED-FORM-ALGORITHM.md`
  §4 enumerates.

**The runtime module.** The vendored runtime is `serialize.py`, imported by
every emitted module, never inlined into it. It carries the stream cursor, the
refusal values (including `non_finite_float`) and the shared table-form
helpers the generated code calls. The generated modules are thin: the wire
knowledge lives in them, the mechanics in `serialize.py`.

**Refusal names.** The read-side refusal names the standard fixes are the
target's own strings, reported by name and not compared across languages:
`non_finite_float`, `count_over_bound`, `length_over_bound`, `out_of_range`,
`wire_damaged`, `reserved_not_zero`, `layout_malformed`, `layout_unknown`,
`truncated`, and the packet-side refusals (`docs/PACKET-WIRE-ALGORITHM.md`
§6's negative controls). A write-side refusal raises `InvalidValue` naming the
field (`docs/SPEC.md` §4.3).

## THE RUNTIME

The runtime is `serialize.py`, a single vendored module the generator ships
beside the emitted files and never regenerates. It is the shared mechanics the
packet and table codecs call, written once for the target and proved against
the oracle like any generated code.

**The packet stream.** `serialize.py` owns the two stream objects the
generated packet code passes around:

- `WriteStream(data, scratch, scratch_bits, bits_written, word_index)` — the
  scratch qword packed low-to-high, flushed as little-endian words, with the
  `PUT_BITS`/`ALIGN_WRITE`/`PUT_BYTES`/`FLUSH` primitives of
  `docs/PACKET-WIRE-ALGORITHM.md` §1 as methods.
- `ReadStream(data, num_bytes, bits_read)` — the 64-bit window load with at
  least 8 bytes of slack, and `GET_BITS`/`ALIGN_READ`/`GET_BYTES` as methods,
  each refusing on exhaustion.

The buffer contract is the standard's own: a write buffer is a multiple of 8
bytes, a read allocation extends at least 8 bytes past `num_bytes`
(`docs/PACKET-WIRE-ALGORITHM.md` §1). The primitive width is `[1,32]`; wider
values split low-32-first, and a bit count of 0 emits no call.

**The float rule.** `serialize.py` enforces the finite rule
(`docs/SPEC.md` §4.3): a bare `float32`/`float64` carries its IEEE-754
pattern bit-exact, `-0` and the subnormals included, and a NaN (any sign, any
payload) or either infinity is refused on read with `non_finite_float` and on
write with `InvalidValue` naming the field. The compressed float's exact
formulas — `steps = ceil(clamp((max-min)/res, 1, 4294967040))`, the two
roundings, the quantization clamp only, no FMA — are
`docs/PACKET-WIRE-ALGORITHM.md` §2.5/§3.4.

**The table mechanics.** The runtime carries the fixed form's shared pieces:
the layout walk and hash (`fnv1a64` over the layout's bytes, count included,
then the definitions digest), the header parse and the refusal order of
`docs/FIXED-FORM-ALGORITHM.md` §2, the positional record write of §3.1, and
the one reader path's plan run, scatter and bounds pass of §4. The generated
code supplies the type-specific facts (offsets, sizes, bounds, the plan); the
runtime supplies the loop.

**Python is a single-owner interpreter.** The runtime is pure Python 3.11+,
no native extensions, no third-party imports. Every refusal is a raised,
named exception of a fixed class (the target's own `Refuse` type carrying the
name), caught only at the surface, so a refused read lands no partial value
and moves no counter.

## THE SLOTS

The target's work is pre-wired into **36 hyphenated slots**, one per named
feature area, declared up front and ticked as each is proved. A slot is a
unit of the coverage matrix (`docs/PACKET-WIRE-ALGORITHM.md` §7): it exists
as four files from the start, and it stays blank until its corpus ticks.

Each slot `<slot>` (a hyphenated name such as `p03-ranged-int`) is four files:

- `slot_<slot>.go` — the slot's generator module inside
  `internal/codegen/python2`, emitting that construct's `.py` fragment.
- `runtime/slot_<slot>.py` — the runtime's portion for that construct, one
  module beside `serialize.py`, imported by the fragment.
- `slot_<slot>_test.go` — the slot's Go test, holding the corpus against the
  emitted module through the harness.
- `compiler/carries_python2_<slot>.go` — the slot's carrier registration: its
  `init` runs after the base `carries_python2.go` and calls `registerCarried`
  for the constructs that slot carries, in slot order (`compiler/carries.go`).

The 36 slots, in pre-wired order, are the shared slot digests
(`docs/briefs/SLOT-DIGESTS.md`) rendered for this target — six fixed-form,
eight packet, twenty-two table:

| family | slots |
|---|---|
| fixed form (6) | `f01-fixed-form-core`, `f02-fixed-form-evolution`, `f03-block-form`, `f04-cook-form`, `f05-reflection-descriptors`, `f06-cards-table` |
| packet (8) | `p01-const-enum-flags`, `p02-int-bits`, `p03-ranged-int`, `p04-floats-compressed`, `p05-int128-fixed`, `p06-strings-bytes`, `p07-packet-arrays`, `p08-packet-structs-unions` |
| table (22) | `t01-table-scalars`, `t02-table-floats`, `t03-table-int128-fixed`, `t04-table-strings-bytes`, `t05-table-blobs`, `t06-table-by-value-pointers`, `t07-table-fixed-counted-arrays`, `t08-table-unbounded-lists`, `t09-table-pointer-lists`, `t10-table-keyed-arrays`, `t11-table-maps`, `t12-table-optionals`, `t13-table-unions-table-arms`, `t14-table-unions-any-arm`, `t15-table-packet-types`, `t16-table-64bit-id-vocab`, `t17-table-defaults-renames`, `t18-table-widening-evolution`, `t19-table-retain-unknown`, `t20-table-message-form`, `t21-table-json-read`, `t22-table-json-write` |

The order is load-bearing: `f01-fixed-form-core` is the base the other fixed
slots need, and `t15-table-packet-types` embeds the packet wire whole, so the
packet slots must hold their refusals before the table slot that hosts them.
A slot that cannot be laid fails at generate time, naming the table, and
never meets the case at read.

## THE HARNESS

The harness is `python2run`, the target's Go test helper that compiles and
executes the emitted modules. It is the one path by which a slot's `_test.go`
runs the target's code: emit, install, run, compare.

`python2run(t, unit, fixture)` does, in order:

1. **Generate.** Run the emitter over the checked unit and collect the
   `map[string][]byte` of `<Base>.py` modules.
2. **Install.** Write the emitted modules and the vendored `serialize.py`
   into `t.TempDir()` — a fresh, empty directory, never the repository tree —
   so the modules import the runtime by relative path.
3. **Run.** Execute `python3` (3.11+) over the fixture script with the child
   bounded as `internal/testproc` requires: its own process group, killed when
   the test ends, killed a margin before the test binary's deadline. The run
   has a **60-second timeout**; a fixture that does not answer fails its slot
   by name rather than hanging the binary.
4. **Compare.** The fixture asserts the verdict — accepted bytes and bit
   count against the `.bin`/`.bits` oracle, or a named refusal against the
   negative control — and `python2run` returns the child's outcome to the
   test.

The harness is a command, not a codec: it decides nothing about the wire. The
fixture it runs is the proof; the oracle is the `.bin`/`.bits` pair or the
named refusal, never the harness's own opinion. A fixture that flips one bit
in a temp copy and observes the named refusal is a slot's negative control,
held through `python2run` exactly as the accepted case is.

Every slot's `_test.go` calls `python2run` and nothing else for execution, so
a child that escapes the interpreter or loops past its timeout is caught in
one place, and no emitted module is ever executed from the repository tree.
