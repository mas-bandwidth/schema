# PORT-JAVA2: the clean-room Java 21 target

This is the specification a `java2` backend is written from. It is a clean-room
port: every design decision below is drawn from the standard documents only —
`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and
`docs/FIXED-FORM-ALGORITHM.md` — and never from an existing
`internal/codegen/*/` directory or from `generated/`. Where the standard
documents and this page disagree, the standard document is the law and this page
is the bug. The oracle is the pinned bytes and bit counts, never another port's
source.

## THE OVERVIEW

`java2` is a Java 21 backend for the schema compiler, registered behind the
build tag `//go:build schema_leg_java2` in the package
`internal/codegen/java2`. It is a **leg**: it ships behind its tag and joins the
builtins only when its surfaces have claims, on the same terms every leg
follows.

One target, three surfaces, one wire law each:

- **The packet surface** — the bit stream of `docs/PACKET-WIRE-ALGORITHM.md`,
  stated as steps, implementing `docs/SPEC.md` §4.3 field by field.
- **The table surface** — the variable wire, the message form and the fixed
  form of `docs/SPEC-TABLES.md` §3 and `docs/FIXED-FORM-ALGORITHM.md`.
- **The fixed form** — form `3`, the layout, the framings, the record writer and
  the ONE reader path of `docs/FIXED-FORM-ALGORITHM.md` §1–§4.

`java2` differs from a self-contained Java packet port in one stated way: it has
**a runtime** (`THE RUNTIME`, below). The packet, table and fixed halves all ride
the same runtime, so there is one bit reader/writer, one table wire runtime and
one fixed-form plan interpreter in the unit, shared by every generated file.

The port is **slotted** (`THE SLOTS`, below): its work is cut into 36 pre-wired
slots, each with a Go generator file, a Java runtime file, a Go test file and a
compiler registration file. A slot is the unit of claim and the unit of landing.

Generated output is **deterministic to the byte** for identical input, one
`<Base>.java` file per schema file for the packet half, with the table half
fanning out into one public type per file as Java requires (`NAMES`, below).
No external formatter runs in the build or test path.

## THE WIRE CONTRACT

`java2` implements the wire exactly as the standard states it. The contract must
not drift; the shape may (`docs/PACKET-WIRE-ALGORITHM.md` §8). A byte `java2`
encodes differently is a byte that does not come back.

**The packet stream.** From `docs/PACKET-WIRE-ALGORITHM.md` §1: the stream is a
bit cursor over a byte buffer, not a byte array of fields. Bit order is LSB-first
— bit `i` of the stream lives in byte `i/8` at bit position `i%8`. Every integer
wider than one byte is little-endian in the serialize sense. The primitive width
is `[1, 32]` (`PUT_BITS`/`GET_BITS`); wider values split into 32-bit groups,
least-significant group first (`§1.4`). `ALIGN` inserts zero bits to the next
byte boundary and a reader refuses nonzero padding. `string(N)`/`bytes(N)` ride
as a ranged length, then an align inside the primitive, then the used bytes
(`§1.3`). A write buffer is a multiple of 8 bytes sized from `MaxBytes`; a read
allocation extends at least 8 bytes past the data so the reader's unconditional
64-bit window never reads unbacked memory.

**The writer and reader.** From `docs/PACKET-WIRE-ALGORITHM.md` §2 and §3, which
`java2` follows step for step: `bits_required(min, max)` is `0` when `min == max`
and `bitlen(max − min)` otherwise; `PUT_RANGED`/`GET_RANGED` project by
`value − min` in the unsigned domain; the compressed float applies two roundings,
never an FMA; a bare float is finite and rides as its IEEE-754 bit pattern with
`-0` and the subnormals bit-exact; reads validate everything in every build and
reject, never clamp. Write assumes trusted data; read faces untrusted bytes
(`docs/PACKET-WIRE-ALGORITHM.md` §5). The field-by-field encodings are
`docs/SPEC.md` §4.3's normative table, each row naming its classic serialize
twin.

**Packet end and the logical bit count.** `testdata/wire/packet-end/README.md`
is the conformance vector for the packet boundary: the value, then nothing else.
`exact.bin` (3 bits) is accepted; `trailing.bin` (one whole byte left over) and
`padding.bin` (nonzero unused bits in the final byte) are refused. A successful
read reports the logical bit count at the end of the object, excluding the final
byte's unused bits even when `END` reads them to check they are zero. The `.bits`
file is a decimal logical bit count; matching the bytes and missing the count is
still red.

**The table wire.** From `docs/SPEC-TABLES.md` §3: the wire is neutral —
little-endian, byte-oriented, nothing aligned, nothing padded — and a third
party could implement it from that section alone. Every schema file begins with
its form byte (`1` variable, `2` message, `3` fixed); the form byte is read
first, an unknown form refuses by name, and the reserved header bytes are
written zero and refused nonzero. A saved variable-form table is the form byte,
the root body, then the id table. The message form is a batch of bitpacked bodies
under an announced vocabulary. The fixed form is a layout hash and a record of
values at their bounds.

**The fixed form.** From `docs/FIXED-FORM-ALGORITHM.md` §1–§4: the layout is the
writer's whole type flattened, sent once per carrier, never in a record; a record
carries only its hash and is never self-describing. The writer stores each field
at its declared storage width, little-endian, nothing padded between fields
(`§3`). The reader is ONE path — one loop over one plan, no strict flag, no fast
path, no second reader (`§4`); a count or length past its bound refuses by name
before any destination byte is written, and every dead byte is checked for zero
before any record lands. Reads refuse, never clamp; the plan's bounds are the
writer's own, never the reader's.

**The oracle.** `java2` proves against the fixtures in
`docs/PACKET-WIRE-ALGORITHM.md` §6, in that order: the paired runner's packet
fixtures, the rest of the packet wire goldens with their `.bits` counts,
`testdata/wire/packet-defaults/`, the classic serialize twins, the selected-arm
construction byte, the packet check suites, the one-refusal-per-name negative
controls, the bit-flip sweeps, and the examples corpus. A golden is never
re-pinned under an unchanged schema.

## NAMES

Output is one public type per file, deterministic to the byte, the file headed by
the source file's BASENAME (never an invocation-relative path), the protocol id,
and the do-not-edit line.

**Generated filenames.** One `<Base>.java` file per schema file for the packet
half, in `package <package>`; `<Base>` is the source file's basename
(`examples/Constants.schema` → `Constants.java`). The packet file holds the
type's storage and its codecs as `static` methods over a caller-owned `byte[]`.
Because a public Java type lives in a file of its own name, the table half fans
out into one file per declaration: `<Name>Variable.java`, `<Name>Fixed.java` and
`<Name>Message.java` for each table, `<Name>Row.java` for every blittable record
in the closure, and `<Name>Block.java` / `<Name>Cook.java` for the two
accelerators. The shared runtime types are one file per type (`THE RUNTIME`,
below).

**Packet encode and decode entrypoints.** For every `type` and every `union`
(`docs/SPEC.md` §6.1, the Java second-entry rule):

| entrypoint | charge |
|---|---|
| `write<Name>(value, data)` | offset-0 write; writes the value from bit 0 of `data`, returns the bytes written after the flush |
| `write<Name>Bits(value, data, bitOffset)` | writes the value from any bit offset |
| `read<Name>(value, data, numBits)` | offset-0 read; returns the bit position after the value, or `-1` on a refusal |
| `read<Name>Bits(value, data, bitOffset, numBits)` | reads from any bit offset; returns the bit position after the value, or `-1` |

A `-1` is the read's `boolean` refusal idiom, folded into the position. `read`
is the offset-0 form of `read<Name>Bits`, `write` of `write<Name>Bits`. Read
validates everything in every build; a refusal is terminal and the output object
is unspecified. Write assumes trusted data.

**Bounds constants.** `<NAME>_MAX_BYTES` sizes write buffers (a multiple of 8),
`<NAME>_MAX_BITS` is the longest path through the type; `ProtocolId` is the
unit's protocol id. There is no generated measure function: `write` returns the
actual size.

**Table encode and decode entrypoints.** `java2` spells its table entry points as
`docs/SPEC-TABLES.md`'s Java row states — one class per table and form,
lowerCamelCase static methods (`Ship` a fixed root, `Fleet` a variable one):

| surface | entrypoints |
|---|---|
| variable wire | `FleetVariable.save`, `FleetVariable.load` |
| fixed form | `ShipFixed.save`, `ShipFixed.load` |
| message batch | `ShipMessage.measureMessages`, `ShipMessage.saveMessages`, `ShipMessage.loadMessages` |
| JSON | `FleetVariable.toJson`, `FleetVariable.fromJson` |

A refusal answers `null` for a value or bytes, `-1` for a count, with the reason
in the report the caller passed — never only in the return, and never a partly
read value.

## THE RUNTIME

`java2` is a runtime target. The runtime is the Java source every generated file
imports, compiled and shipped beside the generated code as one unit. It is
slotted: each of the 36 slots contributes `runtime/slot_<slot>.java`, the
runtime support for that slot's constructs, and a slot lands its runtime file in
the same change that lands its generator, its test and its compiler
registration. A slot that is not yet landed has no runtime file and no generated
call reaches it.

The runtime carries, and the generated code calls:

- **The bit stream** — `docs/PACKET-WIRE-ALGORITHM.md` §1's `PUT_BITS`/`GET_BITS`
  primitive over a `byte[]`, the 64-bit scratch with little-endian flush, the
  LSB-first window load, `ALIGN`, and the 32-bit-group split for quantities
  wider than 32 (`§1.4`). This is the one reader/writer the packet surface and
  the message form both ride.
- **The value codecs** — `PUT_VALUE`/`GET_VALUE`, `PUT_RANGED`/`GET_RANGED`, the
  compressed-float two-rounding arithmetic, the finite-float and UTF-8 /
  interior-null checks (`docs/PACKET-WIRE-ALGORITHM.md` §2.4–§2.5, §3.3–§3.6).
- **The table wire** — the form byte and id-table framing of
  `docs/SPEC-TABLES.md` §3, the reference resolution and the report the reader
  fills.
- **The fixed-form plan** — the layout walk, the plan the reader runs, the
  scatter ops (`copy`, `count`, `text`, `ordinal`, `widen`, `widenf`, `const`,
  `present`), the prefill and the bounds pass (`docs/FIXED-FORM-ALGORITHM.md`
  §4). A leg that cannot lay a plan fails at generate time, naming the table; it
  never meets the case at read.
- **The JSON text form** — the canonical writer and the reader of
  `docs/SPEC-TABLES.md` §16.

The runtime and the generated code come from the same build; a generated file is
never paired with a runtime from another unit. The runtime names are claimed
(`docs/SPEC-TABLES.md` §11), so a schema declaration may not collide with them.

## THE SLOTS

The port is 36 pre-wired slots, hyphenated, grouped by surface: six fixed-form
(`f`), eight packet (`p`), twenty-two table (`t`). Each slot lands four files in
the same change:

- `slot_<slot>.go` — the generator for that slot, package
  `internal/codegen/java2`;
- `runtime/slot_<slot>.java` — the runtime support for that slot;
- `slot_<slot>_test.go` — the Go test that proves the slot against its fixture;
- `compiler/carries_java2_<slot>.go` — the compiler registration that records
  which constructs `java2` carries as that slot lands (`registerCarried`), on
  the file-name-order rule that runs the target's `carries_java2.go`
  registration before its per-slot files.

A slot is pre-wired: its four files exist from the start, so a new slot adds no
boilerplate and a filled slot has exactly one place to hold its claim. A slot's
negative control is the one named refusal it must make fail against the oracle —
a validation nobody watched fail is a validation nobody has.

| slot | surface | charge |
|---|---|---|
| `f01-fixed-form-core` | fixed | form-3 layout identity, settled offsets, the base the other fixed slots need |
| `f02-fixed-form-evolution` | fixed | lineage reads under writer-range rules; invented layouts refuse |
| `f03-block-form` | fixed | rows in blocks; the canonical row-dump oracle |
| `f04-cook-form` | fixed | cook framing and canonical node dump; cook-write endian files byte-exact |
| `f05-reflection-descriptors` | fixed | descriptors agree with generated code exactly; unknown constructs refuse by name |
| `f06-cards-table` | fixed | cards compose the table form; the cards testdata oracle |
| `p01-const-enum-flags` | packet | `const`, `reserved`, enum wire range `[0, Max]`, `flags` raw bits |
| `p02-int-bits` | packet | `bits(N)`, bare `intN`/`uintN`, `bool`; the `[1,32]` primitive |
| `p03-ranged-int` | packet | `bits_required`, `PUT_RANGED`/`GET_RANGED`, unsigned domain, degenerate zero bits |
| `p04-floats-compressed` | packet | finite IEEE-754 bits, `-0`/subnormals exact; compressed float two roundings |
| `p05-int128-fixed` | packet | `uint128` low-half first; ranged `int128`; `fixed`/`ufixed` groups from the bottom |
| `p06-strings-bytes` | packet | length + align + bytes; interior-null then UTF-8; bulk only at a proved boundary |
| `p07-packet-arrays` | packet | `[N]T` and `[Min..N]T`; count bounded before iteration |
| `p08-packet-structs-unions` | packet | nested types in place; `if`/`else`; union tag + selected arm |
| `t01-table-scalars` | table | per-field references on the table wire; the §4 verdict |
| `t02-table-floats` | table | table float with the non-finite rule |
| `t03-table-int128-fixed` | table | table 128-bit and scaled encodings, never clamp |
| `t04-table-strings-bytes` | table | table string interior-null then UTF-8; bytes neither |
| `t05-table-blobs` | table | counted byte content under the blob encoding |
| `t06-table-by-value-pointers` | table | references name id-table slots, never invented offsets |
| `t07-table-fixed-counted-arrays` | table | fixed arrays and counted arrays, count bounded |
| `t08-table-unbounded-lists` | table | hostile counts refuse before any allocation |
| `t09-table-pointer-lists` | table | count rule first, then each reference through the id table |
| `t10-table-keyed-arrays` | table | key+element pairs in declared order |
| `t11-table-maps` | table | count then key/value pairs; a repeated key is damage |
| `t12-table-optionals` | table | presence marker, payload only when present |
| `t13-table-unions-table-arms` | table | tag then the selected table arm |
| `t14-table-unions-any-arm` | table | any-arm payloads by their own rules at the table position |
| `t15-table-packet-types` | table | embedded packet value bit-packed LSB-first |
| `t16-table-64bit-id-vocab` | table | ids are full 64-bit vocabulary values, never truncated |
| `t17-table-defaults-renames` | table | defaults initialize storage, never elide; renames under lineage |
| `t18-table-widening-evolution` | table | widening accepts older layouts; the report class is law |
| `t19-table-retain-unknown` | table | unknown content retained byte-exact where the case says retain |
| `t20-table-message-form` | table | message form resave under its framing |
| `t21-table-json-read` | table | member names, number/text rules, hostile verdicts are law |
| `t22-table-json-write` | table | canonical §16 text byte-exact; unrepresentable values refuse |

## THE HARNESS

`java2run` is the Go test harness that proves an emitted unit compiles and runs.
For a generated unit it writes the emitted Java 21 sources and the runtime into
a `t.TempDir()`, compiles them together with `javac --release 21`, and runs the
result with `java`, all inside a 60-second timeout. It answers red when `javac`
refuses the output, when the program exits nonzero, or when the timeout
expires — a unit that generates is a unit that must compile and run.

The harness is the gate every slot proves against: a slot's test emits its
construct, runs it through `java2run`, and checks the verdict against the slot's
oracle. The packet end vectors of `testdata/wire/packet-end/README.md` and the
goldens of `docs/PACKET-WIRE-ALGORITHM.md` §6 ride through the same harness, so
"compiles and runs" and "reads the byte and reports the bit count" are one test.
