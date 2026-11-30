# PORT-GO2 — the clean-room Go target

The `go2` target is the second Go backend of the schema compiler. It is a
clean-room port: it is written from the shared standard alone, not from any
other backend, and it exists beside the original `go` target rather than
replacing it. This page is the port's own spec — what it emits, what wire it
implements, how it is named, how its runtime is laid out, how its work is
slotted, and how its generated output is proved to compile and run.

## THE OVERVIEW

`go2` is a **leg** target. It is declared in `compiler/target_go2.go` behind
the build tag

```
//go:build schema_leg_go2
```

and its emitter lives in package `internal/codegen/go2`. The tag is the same
`schema_leg_<lang>` gate the `schema new-leg` scaffold lays down for every
new language: while the tag stands, `go2` is absent from the built-in target
set, and `go build -tags schema_leg_go2` is what turns `schema generate
--lang go2` on. The tag is dropped only once the port has real claims over
the packet surface in the compiler's tests.

The port is built to the **standard-only rule**. Every algorithm is
implemented from scratch from `docs/SPEC.md`, `docs/SPEC-TABLES.md`,
`docs/PACKET-WIRE-ALGORITHM.md`, and `docs/FIXED-FORM-ALGORITHM.md`, using
only the shared `.schema` files and the binary and JSON fixtures under
`testdata/` and `examples/`. Nothing is read from, or copied from, any other
`internal/codegen/*/` directory or from `generated/`. The contract must not
drift; the shape may (`docs/PACKET-WIRE-ALGORITHM.md` §8, `docs/FIXED-FORM-ALGORITHM.md` §7).

One target is one registration plus one emitter, the same shape the scaffold
names: `compiler/target_go2.go` registers the `go2Target` generator, and
`compiler/carries_go2.go` (with its per-slot `carries_go2_<slot>.go` files,
below) registers which of the constructs in `docs/SPEC-TABLES.md` §2 the
target carries. The emitter's `Generate` walks `ir.Unit` once and returns the
generated `.go` files; the same walk feeds the protocol-id and name checks.

The target spans all three surfaces of the schema wire, which is why it is
slotted: the **packet** wire (`docs/SPEC.md` §4.3–§4.12), the **table** wire
(`docs/SPEC-TABLES.md` §3), and the **fixed form** (`docs/FIXED-FORM-ALGORITHM.md`).
A unit's `table` and `table`-armed `union` declarations live in `ir.Unit.Tables`
and `ir.Unit.TableUnions`, apart from the packet projection, and the emitter
honours that split: the packet slots never see a table, and the table slots
never re-derive the packet walk.

## THE WIRE CONTRACT

The contract is stated in five places and none of them is the reference
implementation. `docs/PACKET-WIRE-ALGORITHM.md` §1 states the packet stream
and §6 the oracle fixtures; `testdata/wire/packet-end/README.md` pins the
packet-end verdicts; `docs/SPEC.md` §4.3 states the field types and their
wire encodings; `docs/SPEC-TABLES.md` §3 states the table wire; and
`docs/FIXED-FORM-ALGORITHM.md` §1–§4 state the layout, the file and its
framings, the record writer, and the one-path reader. Where they disagree,
`docs/SPEC.md` is the law.

### The packet wire

A packet carries **no form byte, no layout, no hash, no kind byte, no
self-describing framing, no terminator, no trailer** (`docs/PACKET-WIRE-ALGORITHM.md` §0).
Knowledge lives in the generated code on both ends; the bytes are the classic
serialize twins named in `docs/SPEC.md` §4.3, bit for bit.

- **Bit order is LSB-first**: bit `i` of the stream lives in byte `i/8` at
  bit position `i%8`. Multi-byte integers are little-endian in the serialize
  sense.
- **The stream is a bit cursor over a byte buffer** (`docs/PACKET-WIRE-ALGORITHM.md` §1).
  A write buffer is a multiple of 8 bytes, at least `T.MaxBytes`; a read
  allocation extends at least 8 bytes past the data so the reader can load an
  unconditional 64-bit window.
- **The primitives**: `PUT_BITS`/`GET_BITS` take widths in `[1, 32]`; wider
  values split into 32-bit groups, least-significant group first
  (`PUT_VALUE`/`GET_VALUE` to 64 bits, `PUT_GROUPS32`/`GET_GROUPS32` to 128).
  `ALIGN` zero-pads to the next byte boundary and a reader refuses nonzero
  padding. `PUT_BYTES`/`GET_BYTES` align inside the byte primitive. `FLUSH`
  runs after the last field, and `BYTES_WRITTEN = CEIL8(bits_written)`.
- **`REFUSE` is total** (`docs/SPEC.md` §5): a read failure is terminal,
  nothing after it has a defined position, and the output object is
  unspecified. `ASSERT` is write-side only and never a read-side check.
- **Field types** (`docs/SPEC.md` §4.3): `bits(N)` is `N` raw bits; a bare
  `intN`/`uintN` is exactly `N` raw bits; a ranged integer is `value - min`
  in `bits_required(min, max)` bits; `bool` is one bit; `float32`/`float64`
  are the IEEE-754 bit pattern of a **finite** value, `-0` and subnormals bit
  exact, and a NaN or either infinity is refused as `non_finite_float` on
  read and write; a compressed float rounds to `ceil((max-min)/res)` steps
  with no FMA; `string(N)`/`bytes(N)` are a ranged length, align, then the
  used bytes; `[N]T` is `N` elements back to back and a counted array rides
  its count; an enum is `PUT_RANGED` over `[0, variant count]`; `flags` is
  `W` raw bits; `const` and `reserved` emit a constant and zeros and a reader
  refuses any other value; `if`/`else` costs no bits; a union writes its tag
  in `bits_required(0, variant_count)` bits then only the selected arm.

### The packet-end verdicts

`testdata/wire/packet-end/README.md` pins three verdicts the reader must
hold, from `PacketEnd.schema` (one field, `value uint8 | max = 5`, three
wire bits):

| file | bytes | bits | verdict |
|---|---|---|---|
| `exact.bin` | `03` | 3 | accepted |
| `trailing.bin` | `03 ff` | 3 | refused: one whole byte left after the object |
| `padding.bin` | `fb` | 3 | refused: the final byte's five unused bits are set |

The matching `.bits` file holds each packet's logical bit count; both the
bytes and the bit count are the oracle.

### The table wire

`docs/SPEC-TABLES.md` §3 states the table wire: little-endian and
byte-oriented, nothing aligned and nothing padded, and neutral to the
compiler's packing opinions. Every schema file begins with the form byte; the
variable form (`1`) is a root body plus the id table, and a table field rides
a per-field reference on the table wire, never the packet layout. The fixed
form (`3`) carries the hash and a record of values at their bounds under a
layout. The port follows §3 exactly and takes nothing from one wire into
another (`docs/PACKET-WIRE-ALGORITHM.md` §8).

### The fixed form

`docs/FIXED-FORM-ALGORITHM.md` §1–§4 state the fixed form: a layout of
17-byte entries sent once per carrier, a form byte `3` with a header of
reserved zeros and the layout hash, and records that are a hash plus a body
at constant offsets, little-endian, at declared storage widths. The writer is
a straight line of stores into a zeroed template; the reader is ONE path over
ONE plan with no strict flag and no second reader. The layout identity comes
from the unit's lock and lineage, never from the wire bytes; an unheld layout
refuses.

### The oracle

`docs/PACKET-WIRE-ALGORITHM.md` §6 fixes the order of proof. The paired
`bench_mixed.bin` golden, the packet wire goldens beside their `.bits` counts,
the `packet-defaults/` corpus, the classic serialize twins of §6.4, the
`ArmDefaults.schema` `0x51` byte, the negative controls (one per named
refusal), the bit-flip sweeps, and the examples corpus. Read a file and write
it back; the bytes and the bit count must be identical, and each named
refusal must refuse with nothing further decoded.

## NAMES

Go spelling is a two-step map, and the two steps are shared so the checker
and the emitter cannot disagree.

- **`ir.GoExportName`** maps a schema member's `lower_snake_case` to
  `UpperCamelCase` — `object_id` becomes `ObjectId`. This is the one true
  mapping; the name checker and the Go backends must share it or the check
  lies.
- **`internal/goname`** applies Go's initialisms on top — `ObjectId` becomes
  `ObjectID`, `HttpUrl` becomes `HTTPURL`. Every identifier of the generated
  files, top-level names included, is respelled with the same initialisms
  after emission (`RespellFiles`, `RespellSource`), and so is the runtime the
  compiler derives from that output, so a unit and the runtime it imports
  always agree.

A collision the Go spelling creates (`object_id` beside `object_i_d`, or
`ProbeId` beside `ProbeID`) is refused by name rather than emitted. Every
generated file is `basename.go` — `Constants.schema` becomes
`Constants.go` — deterministic to the byte, with the package name from
`u.Package` and the protocol id from `u.ProtocolId`.

## THE RUNTIME

The `go2` runtime is **embedded templates, not a library dependency**. The
generated `.go` files are self-contained: they carry no import of any
external module, and the runtime they need is embedded in the `go2` package
as `.go.tmpl` files, rendered to `.go` at generation time with the unit's
own package name and protocol id substituted in.

- The templates live under `internal/codegen/go2/runtime/`, one per slot
  (`runtime/slot_<slot>.go.tmpl`), and are pulled in with `go:embed`.
- Rendered, each template is a valid Go file with no external dependency, so
  a generated unit plus its rendered runtime forms a **standalone Go module
  whose `go.mod` has zero requirements**.
- The runtime owns exactly the shared codec surface the generated files
  reference: the stream primitives and the read/write entry points
  (`Read<T>`, `Write`, `MaxBits`/`MaxBytes`) named by the generated code,
  written once and shared, never re-derived per unit.

## THE SLOTS

The port's work is pre-wired into **36 hyphenated slots**, one digest each in
`docs/briefs/SLOT-DIGESTS.md`. A slot is the smallest claimable unit of the
port: it has a spec section, a corpus, a refusal list, and a negative
control. Each slot contributes four files:

| file | package / directory | what it holds |
|---|---|---|
| `slot_<slot>.go` | `internal/codegen/go2` | the slot's emitted-code logic |
| `runtime/slot_<slot>.go.tmpl` | `internal/codegen/go2/runtime` | the slot's runtime template, rendered to `.go` |
| `slot_<slot>_test.go` | `internal/codegen/go2` | the slot's own test, including its negative control |
| `carries_go2_<slot>.go` | `compiler` | the slot's construct-carry registration for the `go2` target |

The 36 slots, in order, are the six fixed-form slots, the eight packet slots,
and the twenty-two table slots:

**fixed form** — `f01-fixed-form-core`, `f02-fixed-form-evolution`,
`f03-block-form`, `f04-cook-form`, `f05-reflection-descriptors`,
`f06-cards-table`.

**packet** — `p01-const-enum-flags`, `p02-int-bits`, `p03-ranged-int`,
`p04-floats-compressed`, `p05-int128-fixed`, `p06-strings-bytes`,
`p07-packet-arrays`, `p08-packet-structs-unions`.

**table** — `t01-table-scalars`, `t02-table-floats`,
`t03-table-int128-fixed`, `t04-table-strings-bytes`, `t05-table-blobs`,
`t06-table-by-value-pointers`, `t07-table-fixed-counted-arrays`,
`t08-table-unbounded-lists`, `t09-table-pointer-lists`,
`t10-table-keyed-arrays`, `t11-table-maps`, `t12-table-optionals`,
`t13-table-unions-table-arms`, `t14-table-unions-any-arm`,
`t15-table-packet-types`, `t16-table-64bit-id-vocab`,
`t17-table-defaults-renames`, `t18-table-widening-evolution`,
`t19-table-retain-unknown`, `t20-table-message-form`, `t21-table-json-read`,
`t22-table-json-write`.

The order is load-bearing. `f01-fixed-form-core` is the base the other fixed
slots build on; `f06-cards-table` composes fixed identity (`f01`) with the
table constructs `t01`, `t06`, `t07` and `t15` in order, and a composition
error is a byte that differs, never a silently accepted one. Each slot's
digest names its spec section, its corpus, its refusals, and the negative
control that proves the reader refuses rather than clamps.

## THE HARNESS

`go2run` is the compile-and-run proof for a generated unit. It is a Go test
helper in `internal/codegen/go2` that takes the emitted `.go` files and the
embedded runtime templates and proves the whole thing builds and passes its
own tests in a clean module.

`go2run`:

1. **writes a standalone temporary Go module** in `t.TempDir()`, with a
   `go.mod` that has **zero external dependencies**;
2. **copies the emitted `.go` files** into that module;
3. **renders the embedded runtime `.go.tmpl` files as `.go`** and copies those
   in too, so the generated code and the runtime it references live in the
   same module;
4. **runs `go test -count=1 ./...`** in the module, under a **60-second
   timeout**, and fails the slot's test if the run does not exit 0.

The harness is the shape of the standard-only guarantee made concrete: the
generated code and its runtime are a complete Go program with no dependency
on any other backend or on the compiler itself, and `go test -count=1 ./...`
inside an otherwise empty module is what proves that the emitted files are
self-contained, format-canonical, and correct against their own tests.
