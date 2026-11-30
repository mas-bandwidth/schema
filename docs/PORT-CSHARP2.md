# PORT-CSHARP2 — the clean-room `csharp2` target

Technical specification for the `csharp2` port: a clean-room C# backend that
emits the packet wire, the table forms and the fixed form from the standard
alone. It is a fresh target, not the existing `cs` (modern C#) target: it is
implemented from `docs/SPEC.md`, `docs/SPEC-TABLES.md`,
`docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`, and it
reads no existing `internal/codegen/*/` directory and nothing under
`generated/`.

## THE OVERVIEW

The `csharp2` target is a Go generator package plus a C# runtime. The Go side
lives in package `internal/codegen/csharp2`, gated behind the build tag
`//go:build schema_leg_csharp2`, so it joins the compiler only when the binary
is built with `-tags schema_leg_csharp2`. The generated C# targets .NET 10.

The port is split into two surfaces, matching the standard's own split:

- **The packet wire** — bit-packed, LSB-first, low-32-first, no form byte,
  no layout, no framing, no terminator. The contract is
  `docs/PACKET-WIRE-ALGORITHM.md`; the field encodings are `docs/SPEC.md` §4.3.
- **The table forms and the fixed form** — the variable form (form byte `1`),
  the message form (form byte `2`) and the fixed form (form byte `3`) of
  `docs/SPEC-TABLES.md` §3, and the fixed-form reader/writer of
  `docs/FIXED-FORM-ALGORITHM.md` §1–§4.

Every design decision is made from those four documents. The compiler walks the
schema once (the `ir.Unit`), and the emitter lays the finished codec down as
static data; the runtime supplies the bit/byte primitives the generated code
emits against. The proof is the oracle: `testdata/wire/packet-end/README.md`
and the packet wire fixtures of `docs/PACKET-WIRE-ALGORITHM.md` §6.

## THE WIRE CONTRACT

The `csharp2` wire is the standard's wire, nothing added and nothing taken.
The following are the normative sources the port implements, in the order the
port consults them.

- **The packet stream and its primitives** — `docs/PACKET-WIRE-ALGORITHM.md` §1.
  A bit cursor over a byte buffer, not a byte array of fields: `PUT_BITS` /
  `GET_BITS` over width `[1,32]`, the 64-bit scratch flushed as little-endian
  words, `FLUSH` after the last field, `ALIGN`, `PUT_BYTES` / `GET_BYTES`, and
  `PUT_GROUPS32` / `GET_GROUPS32` (low 32-bit group first) for every quantity
  wider than 32 bits. Write buffers are a multiple of 8 bytes, at least
  `MaxBytes`; a read allocation extends at least 8 bytes past the packet's
  `num_bytes`. `REFUSE` is total and terminal.
- **The packet field encodings** — `docs/SPEC.md` §4.3. Ranged integers encode
  `value − min` unsigned in `bits_required(min, max)` bits; `min == max` costs
  zero bits. A bare float rides as its finite IEEE-754 bit pattern (`-0` and
  subnormals bit exact; NaN and each infinity refused as `non_finite_float`).
  A compressed float is the two-rounding step index. An enum rides `[0, Max]`
  with `None = 0`; a `flags` mask rides `W` raw bits; a `string(N)` /
  `bytes(N)` rides length, align, then the used bytes; a union rides its tag
  then only the selected arm.
- **The packet reader** — `docs/PACKET-WIRE-ALGORITHM.md` §1 `GET_BITS`,
  `END`, and the read rules of §3 (reject, never clamp; a value that controls
  iteration is bounded before it is used). The one-packet read ends with `END`:
  a whole byte left after the object refuses, and the final byte's unused bits
  must be zero. `testdata/wire/packet-end/README.md` is the smallest oracle for
  exactly that rule: `exact.bin` is accepted, `trailing.bin` refuses (one whole
  byte left), and `padding.bin` refuses (the final byte's unused bits are set).
  Each port reads these packets with its generated public `Read<T>` and holds
  the verdict.
- **The table wire** — `docs/SPEC-TABLES.md` §3. Little-endian, byte-oriented,
  nothing aligned, nothing padded. Every schema file begins with the form byte;
  the form-byte registry is §3.4. The variable form is the form byte, the root
  body and the id table; the message form is a batch of bitpacked bodies under
  one announced vocabulary; the fixed form is a hash and a record of values at
  their bounds under a layout. A read produces the §4 verdict (read/refused).
- **The fixed form** — `docs/FIXED-FORM-ALGORITHM.md` §1–§4. §1 is the layout:
  `u32 count, count * Entry` in pre-order, the closed kind set, and the seven
  layout rules before a single record byte. §2 is the file and the framings:
  the form byte and the layout once per carrier, a record carrying only its
  hash. §3 is the record and the writer: fields at constant offsets in declared
  order, the zeroed template, the live-extent stores. §4 is the reader: one
  loop over one plan — prefill, run, scatter, bounds pass — with every refusal
  by name and nothing clamped.

The port's generated code must satisfy the oracle of
`docs/PACKET-WIRE-ALGORITHM.md` §6 in order: the paired runner's packet
fixtures, the packet wire goldens, the packet-defaults corpus, classic
serialize's shared corpora, selected-arm construction, the packet check suites,
the per-refusal negative controls, the bit-flip sweeps, and the examples
corpus. Matching the bytes and missing the logical bit count is still red.

## NAMES

Generated output is deterministic to the byte: the same schema unit produces
the same files and the same bytes on every run (SPEC §6.1).

- **Filenames** — one `<Base>.cs` per schema file, where `Base` is the schema
  file's base name: `Constants.schema` emits `Constants.cs`, `Wire.schema`
  emits `Wire.cs`. The `package` ident maps to the C# namespace verbatim; the
  generated surface is a `static class Schema` in `namespace <Package>`.
- **Packet entrypoints** — per declared `type` and per `union`:
  `Write<Name>` and `Read<Name>`. `Write<Name>` returns the actual bytes
  written after `Flush` (there is no generated measure function);
  `Read<Name>` returns `bool` and latches the sticky `Error`. The constants
  `MaxBits`, `MaxBytes` (rounded up to the 8-byte write-buffer granularity)
  and `ProtocolId` accompany each unit. The consumed size surfaces as a bits
  count beside the verdict, per the standard's idiom.
- **Table entrypoints** — the variable form is `Save` / `Load`; the fixed form
  is `FixedSave` / `FixedLoad` with a named refusal (`FixedSaveReason`); the
  message form is `MessageSave` / `MessageLoad`. Each returns or fills the
  §4 report (the read/refused verdict and its counters), zeroed in full before
  a read begins.
- **Storage** — fixed, never dynamically sized (SPEC §6.1): the integer family
  names its storage directly (`sbyte/short/int/long`,
  `byte/ushort/uint/ulong`), `int128` / `uint128` ride as the emulated
  two-lane pair (`Int128Value` / `UInt128Value`), `string(N)` / `bytes(N)`
  are a pre-allocated `byte[]` of capacity `N` plus a `int` length, and every
  array is fixed at its declared capacity with a used count beside it.

## THE RUNTIME

The generated C# emits against a sealed, self-contained runtime — no
third-party dependency and no network. The runtime is the packet wire's
primitives and the table/fixed form's readers and writers, implemented from
`docs/PACKET-WIRE-ALGORITHM.md` §1 and `docs/FIXED-FORM-ALGORITHM.md` §1–§4.

- **Streams** — `sealed` `WriteStream` / `ReadStream`, passed by `ref`, with
  `bool` returns and a sticky `Error` latched on the stream. A write buffer is
  a multiple of 8 bytes and a write overrun throws; the reader takes
  `(buffer, numBytes)` and needs no slack past the payload. Counts are checked
  before loops, and every validation refusal returns `false` without latching
  (callers tell the two channels apart exactly as the standard's C# row says).
- **Primitives** — the runtime carries `PUT_BITS` / `GET_BITS`,
  `PUT_VALUE` / `GET_VALUE`, `PUT_GROUPS32` / `GET_GROUPS32`, `ALIGN_WRITE` /
  `ALIGN_READ`, `PUT_BYTES` / `GET_BYTES`, `PUT_RANGED` / `GET_RANGED`, and
  `FLUSH` / `BYTES_WRITTEN`, plus the finite-float read test that refuses NaN
  and each infinity as `non_finite_float` before the field is written.
- **Layout** — the runtime source is one file per slot:
  `internal/codegen/csharp2/runtime/slot_<slot>.cs`. The shared stream types
  and the common primitives sit in `internal/codegen/csharp2/runtime/` beside
  them; a slot's file holds only the runtime helpers that slot's emitted code
  calls, so a slot can be landed and proved independently.

## THE SLOTS

The target is built as 36 pre-wired slots, one per construct family, named by
the hyphenated digest in `docs/briefs/SLOT-DIGESTS.md`. Each slot owns four
files:

- `internal/codegen/csharp2/slot_<slot>.go` — the Go emitter for that slot,
  in package `csharp2`, walking `ir.Unit` and emitting the codec the slot owns.
- `internal/codegen/csharp2/runtime/slot_<slot>.cs` — the C# runtime helpers
  the slot's emitted code calls.
- `internal/codegen/csharp2/slot_<slot>_test.go` — the slot's Go tests, with
  a red test at the base that turns green only when the slot emits and its
  emitted code is proved against the slot's fixture.
- `compiler/carries_csharp2_<slot>.go` — the compiler registration that
  records which construct rules the slot carries for the `csharp2` target,
  using the `registerCarries` / `registerCarried` registration idiom.

The 36 slots, in dependency order, with their spec sources:

| slot | constructs | spec source |
|---|---|---|
| `f01-fixed-form-core` | fixed layout, layout identity from the lock/lineage, unheld layouts refuse | `docs/FIXED-FORM-ALGORITHM.md` form-3 core; `internal/fixedvector` |
| `f02-fixed-form-evolution` | lineage layouts, retired layouts, writer-range rules, invented layouts refuse | `docs/FIXED-FORM-ALGORITHM.md` evolution |
| `f03-block-form` | block rows, row pitch/count checks, `block/<name>.dump` | `docs/SPEC-TABLES.md` §19; `docs/FIXED-FORM-ALGORITHM.md` §2 |
| `f04-cook-form` | cook framing (little-endian `SCHMCOOK`), canonical node dump | `docs/SPEC-TABLES.md` §7; `docs/FIXED-FORM-ALGORITHM.md` §2 |
| `f05-reflection-descriptors` | descriptors agree with generated code; unknown constructs refuse by name | `docs/SPEC-TABLES.md` §8 |
| `f06-cards-table` | cards composition, packet-typed fields, `Card.schema` | `docs/FIXED-FORM-ALGORITHM.md` §1–§4; `tables/cards` |
| `p01-const-enum-flags` | `const(V,N)`, `reserved(N)`, enum `[0, Max]`, `flags` `W` raw bits | `docs/SPEC.md` §4.8, §4.10; `docs/PACKET-WIRE-ALGORITHM.md` §2.2, §2.4 |
| `p02-int-bits` | `bits(N)`, bare `intN`/`uintN`, `bool`, width `[1,32]`, low-32-first | `docs/SPEC.md` §4.3, §4.6; `docs/PACKET-WIRE-ALGORITHM.md` §1.1, §1.4, §2.4 |
| `p03-ranged-int` | `bits_required`, `PUT_RANGED`/`GET_RANGED`, unsigned domain | `docs/SPEC.md` §4.3; `docs/PACKET-WIRE-ALGORITHM.md` §2.1, §2.4, §3.2 |
| `p04-floats-compressed` | finite float32/64, compressed float two-roundings | `docs/SPEC.md` §4.3; `docs/PACKET-WIRE-ALGORITHM.md` §2.5, §3.4 |
| `p05-int128-fixed` | `uint128` low-half-first, ranged `int128`, `fixed`/`ufixed` zero-bit degenerate | `docs/SPEC.md` §4.3; `docs/PACKET-WIRE-ALGORITHM.md` §2.4, §3.3 |
| `p06-strings-bytes` | `string(N)`/`bytes(N)`, align-inside, interior null, UTF-8 Table 3-7 | `docs/SPEC.md` §4.3, §5; `docs/PACKET-WIRE-ALGORITHM.md` §1.3, §2.4, §3.3, §3.6 |
| `p07-packet-arrays` | `[N]T`, `[Min..N]T`, bounded count, bulk `[N]uint8` at a proven boundary | `docs/SPEC.md` §4.6; `docs/PACKET-WIRE-ALGORITHM.md` §2.3, §3.3 |
| `p08-packet-structs-unions` | nested types, `if`/`else` (zero the untaken side), unions | `docs/SPEC.md` §4.8; `docs/PACKET-WIRE-ALGORITHM.md` §2.2, §2.6, §3.1, §3.5 |
| `t01-table-scalars` | table scalar fields, per-field references, §4 verdict | `docs/SPEC-TABLES.md` §3, §4 |
| `t02-table-floats` | table float encoding, the non-finite rule | `docs/SPEC-TABLES.md` §3; `docs/PORTING.md` float row |
| `t03-table-int128-fixed` | table 128-bit and scaled encodings, never-clamp | `docs/SPEC-TABLES.md` §3 |
| `t04-table-strings-bytes` | string interior-null then UTF-8; bytes neither | `docs/SPEC-TABLES.md` §3 |
| `t05-table-blobs` | counted byte content, length above bound refuses | `docs/SPEC-TABLES.md` §3 |
| `t06-table-by-value-pointers` | id-table references, dangling/wrong-kind refuse | `docs/SPEC-TABLES.md` §3 |
| `t07-table-fixed-counted-arrays` | fixed arrays no count; counted arrays bounded | `docs/SPEC-TABLES.md` §3 |
| `t08-table-unbounded-lists` | count-then-elements, hostile counts refuse before allocation | `docs/SPEC-TABLES.md` §3 |
| `t09-table-pointer-lists` | list count first, then each reference through the id table | `docs/SPEC-TABLES.md` §3 |
| `t10-table-keyed-arrays` | key + element pairs, ranged keys | `docs/SPEC-TABLES.md` §3 |
| `t11-table-maps` | count then key/value pairs, repeated keys are damage | `docs/SPEC-TABLES.md` §2.8, §3 |
| `t12-table-optionals` | presence marker, payload only when present | `docs/SPEC-TABLES.md` §3 |
| `t13-table-unions-table-arms` | tag then only the selected table arm | `docs/SPEC-TABLES.md` §3 |
| `t14-table-unions-any-arm` | any-arm payloads, unknown arms per the report class | `docs/SPEC-TABLES.md` §3 |
| `t15-table-packet-types` | embedded packet value, packet refusals unchanged | `docs/SPEC-TABLES.md` §3; `docs/PACKET-WIRE-ALGORITHM.md` |
| `t16-table-64bit-id-vocab` | full 64-bit ids resolved via the id table | `docs/SPEC-TABLES.md` §3 |
| `t17-table-defaults-renames` | defaults initialize storage, never elide; renames | `docs/SPEC-TABLES.md` defaults/renames |
| `t18-table-widening-evolution` | widening accepts older layouts, reports widened | `docs/SPEC-TABLES.md` evolution; §4 LoadReport |
| `t19-table-retain-unknown` | retained byte-exact, honest LoadReport | `docs/SPEC-TABLES.md` retain-unknown |
| `t20-table-message-form` | message framing, batch shape/verdict | `docs/SPEC-TABLES.md` message form |
| `t21-table-json-read` | member names, number/text rules, json-hostile verdicts | `docs/SPEC-TABLES.md` §16 |
| `t22-table-json-write` | canonical §16 text, unrepresentable values refuse | `docs/SPEC-TABLES.md` §16 |

A slot is landed only when its red test at the base turns green, and its
emitted code is proved against the slot's fixture (the corpus and refusal rows
of `docs/briefs/SLOT-DIGESTS.md`). The fixed slots `f02`–`f06` need
`f01-fixed-form-core` first, and `f06-cards-table` needs the table slots
`t01`, `t06`, `t07` and `t15` as well; the packet slots `p01`–`p08` are the
packet wire; the table slots `t01`–`t22` are the table forms.

## THE HARNESS

The port proves itself through `csharp2run`: a Go test helper that compiles
and runs the emitted C# with the .NET 10 SDK, fully offline.

- **Project** — `csharp2run` writes the emitted `<Base>.cs` files into a
  temporary directory and adds a `.csproj` with
  `<TargetFramework>net10.0</TargetFramework>`.
- **Offline** — the helper sets `DOTNET_CLI_HOME` to a directory under
  `t.TempDir()`, so the SDK never touches the caller's home and never tries
  the network; every restore is satisfied from the local SDK only.
- **Build and run** — `dotnet build` compiles the emitted source (the compile
  gate); `dotnet run` executes the emitted probe and reads back the verdict
  (the run gate). Each is invoked with a 60-second timeout, and a timeout or
  a non-zero exit is a red test.
- **The oracle** — the probes read the fixtures named in
  `docs/PACKET-WIRE-ALGORITHM.md` §6 and `testdata/wire/packet-end/README.md`,
  and compare the bytes, the logical bit count and the verdict. A byte that
  does not come back, a bit count that differs, or a verdict that disagrees
  is red.

The harness is the one place the emitted C# meets the .NET toolchain; the
generator itself never depends on a compiler being present, and the Go build
of the `schema` binary needs no C# SDK.
