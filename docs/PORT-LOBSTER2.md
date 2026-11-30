# PORT-LOBSTER2 — the clean-room Lobster (v2026.8) port target

This page is the porting contract for the `lobster2` target. It is written from
the standard only — `docs/SPEC.md`, `docs/SPEC-TABLES.md`,
`docs/PACKET-WIRE-ALGORITHM.md`, `docs/FIXED-FORM-ALGORITHM.md`, and the bundled
Lobster language reference under `docs/lang/lobster/` — and it names no other
port. It is the document the slot cards (`docs/briefs/SLOT-DIGESTS.md`, rendered
per language) implement against. Where the standard and this page disagree the
standard is the law and this page is the bug.

## THE OVERVIEW

`lobster2` is a clean-room backend of the schema compiler that emits Lobster
source and runs it under the Lobster **v2026.8** toolchain. Its identity:

- **Build tag** `//go:build schema_leg_lobster2`, so the target is absent from
  the builtins until the packet surface has claims in `compiler/*_test.go`;
  `go build -tags schema_leg_lobster2` is `schema generate --lang lobster2`.
- **Package** `internal/codegen/lobster2` holds the emitter; the target is
  registered from `compiler/target_lobster2.go` by one `init` (one file per
  target, the discovered-registry skeleton).
- **Deterministic to the byte** (SPEC §6.1): generating twice yields the same
  bytes; the golden gate compares them, and a re-pin under an unchanged schema
  is stop-the-line (SPEC §3.1, §7.2 gate 7).

The port covers the two wires the standard states as algorithms:

1. **The packet wire** — `docs/PACKET-WIRE-ALGORITHM.md`, the bit-cursor codec
   that `docs/SPEC.md` §4.3–§4.12 states as the field-encoding table. A packet
   carries no form byte, no layout, no hash, no terminator: knowledge is in the
   generated code on both ends.
2. **The table wires** — `docs/SPEC-TABLES.md` §3 (the variable form, the
   message form, and the fixed form) and `docs/FIXED-FORM-ALGORITHM.md`
   §1–§4 (the fixed form as a layout + a one-path reader). The block and cook
   accelerators (`docs/SPEC-TABLES.md` §7 and §19) arrive with their slots.

Both are implemented from the algorithm pages, proved against the oracles named
there, never transliterated from any other backend's source. **The contract
must not drift; the shape may** (`docs/PACKET-WIRE-ALGORITHM.md` §8): the Lobster
port writes the codec the way Lobster is good at — `string` as a byte buffer,
64-bit `int` arithmetic, generated straight-line code — and lets the oracle
decide.

### The Lobster surface

The language facts the port is written against are the bundled reference:
`docs/lang/lobster/language_reference.md` (lexical structure, types, operators,
functions, enums, control flow, modules), `language_spec.md` (exact behaviour),
`type_checker.md` (flow-sensitive typing, nil, generics), and
`builtin_functions_reference.html` (the byte-level and numeric builtins). The
facts that shape the port:

- **`int` is a 64-bit signed integer on every platform**; there is no unsigned
  integer type. `float` is a 64-bit IEEE double.
- **`string` is the byte buffer**: a vector of byte-sized elements, indexed and
  sized in bytes, written in place through `write_int8_le` … `write_int64_le`,
  `write_float32_le`, `write_float64_le`, and `write_substring`; read through
  `read_uint8_le` … `read_uint64_le`, `read_int8_le` … `read_int64_le`, and
  `read_float32_le` / `read_float64_le`; grown through `string_with_capacity`
  and `ensure_size`.
- **Bitwise operators** `& | ^ ~ << >>` operate on `int`. Because `int` is
  signed 64-bit, `~` and `>>` are signed; every unsigned shift and complement
  the wire needs is masked to width.
- **`enum` / `enum_flags`** give the strongly-typed ordinal and bitmask
  vocabulary; a `switch` over an enum is exhaustive and `out_of_range` names
  values the enum does not define.
- **`struct`** is by-value (inline) storage and `class` is by-reference;
  `union struct` / `union class` are the discriminated unions. `struct` and
  `class` fields are the natural home for schema types and table values.

## THE WIRE CONTRACT

This section states which pages the port is contract-bound to, and the few
things a Lobster shape may do differently. The byte-for-byte law lives in the
cited pages; this page only fixes the Lobster reading of them.

### The packet wire

The stream, the primitives and the end-check come from
`docs/PACKET-WIRE-ALGORITHM.md`:

- **§1** — the stream and the primitives. The cursor is a **bit cursor over a
  byte buffer**, not a byte array of fields. Bits are **LSB-first**: bit `i` of
  the stream lives in byte `i/8` at bit position `i%8`. Integers wider than one
  byte are little-endian. `PUT_BITS`/`GET_BITS` have width `[1,32]`; wider
  values split into 32-bit groups, low group first (§1.4). `ALIGN` zero-pads to
  the next byte boundary and a reader refuses nonzero padding. `BYTES`
  (string/bytes payloads) aligns **inside** the primitive, not as a separate
  schema item. A read allocation extends at least 8 bytes past the data (§1);
  a write buffer is a multiple of 8 bytes, at least `MaxBytes`.
- **§6** — the oracle fixtures, in the order given: the paired runner's packet
  fixtures (`bench_mixed.bin` and its `.bits`), the pinned packet goldens with
  their `.bits` counts, `packet-defaults/`, classic serialize's shared corpora,
  selected-arm construction (`ArmDefaults`, byte `0x51`), the packet check
  suites, the one-per-refusal negative controls, the bit-flip sweeps, and the
  examples corpus. A byte encoded differently is a byte that does not come back.
  The `.bits` file is a decimal logical bit count; matching the bytes and
  missing the bit count is still red.

The field encodings the generated code walks come from **`docs/SPEC.md` §4.3**:
the wire-model bullet list (LSB-first, the 64-bit scratch flushed little-endian,
low-32-first for every quantity wider than 32 bits, ranged integers as
`value − min` in `bits_required(min,max)` bits with no zigzag, the finite-only
float rule with `-0` and subnormals bit-exact and NaN/infinity refused as
`non_finite_float`) and the encoding table (each row names its classic serialize
twin). The Lobster port is bound by both: `SPEC.md` is the law, the algorithm
page is the steps.

The packet-end conformance vectors in **`testdata/wire/packet-end/README.md`**
pin `END`, the one check that runs once after the top-level object
(`docs/PACKET-WIRE-ALGORITHM.md` §3): `exact.bin` (the value and no other bits)
is accepted; `trailing.bin` (a whole byte left after the object) and
`padding.bin` (the final byte's unused bits set) are refused. The reader reports
the logical bit count at the end of the object, which includes in-object
alignment and excludes the final byte's unused bits.

### The table wires

The framing and the fixed form come from `docs/SPEC-TABLES.md` §3 and
`docs/FIXED-FORM-ALGORITHM.md` §1–§4:

- **`docs/SPEC-TABLES.md` §3** — "THE FIRST BYTE": every schema file begins
  with the form byte, and the form-byte registry is the only place a value is
  assigned; byte `0` and any unassigned value are refused by name; a form's
  header is the form byte, seven reserved zero bytes (a reader refuses a nonzero
  one as `reserved_not_zero`), the eight-byte hash, and the body. The variable
  form (`1`) is the form byte alone, then the root body, then the id table (a
  zero-reference-terminated field sequence over unsigned-LEB128 references);
  the message form (`2`) and fixed form (`3`) are their own framings. The Lobster
  port reads the magic first and the form byte second, exactly as §3 states.
- **`docs/FIXED-FORM-ALGORITHM.md` §1–§4** — the fixed form as an algorithm:
  §1 the layout (a `u32` count and `17`-byte entries, id from `fnv1a64`, the
  closed kind set, the seven rules before a single record byte, and what a size
  and a shape must be); §2 the file and the framings (form byte, reserved bytes,
  hash, layout length, layout, then `hash + body` records); §3 the record and
  the writer (fields in declared order at their declared storage width,
  little-endian, no per-field reference, no padding, the live-extent-only write
  onto a zeroed template); §4 the reader — **one path**, a plan of copy/count/
  text/ordinal/widen/const/present ops over the writer's own bounds, a prefill
  of the unwritten ranges, the run, the scatter, and the bounds pass. **A
  record is a positional image; the read loop moves bytes and the bounds pass
  holds what the declaration bounds; reject, never clamp; every dead byte is
  checked for zero.**

The cross-form refusal vocabulary — `truncated`, `reserved_not_zero`,
`layout_malformed`, `layout_kind_unknown`, `count_over_bound`,
`length_over_bound`, `out_of_range`, `wire_damaged`, `non_finite_float`, and
the rest — is the standard's, named in `docs/SPEC-TABLES.md` §6.5 and
`docs/FIXED-FORM-ALGORITHM.md`. The Lobster port uses those names in its
verdicts and diagnostics and never clamps a value into a lawful one.

## NAMES

### Generated filenames

One generated file per schema file, deterministic to the byte (SPEC §6.1):

- `Constants.schema` → `Constants.lobster`
- `Wire.schema` → `Wire.lobster`
- `Ludicrous.schema` → `Ludicrous.lobster`

`<Base>` is the schema file's base name, verbatim. The emitter returns the whole
unit's files from one traversal, keyed by output name (`<Base>.lobster`), so a
target's files are only consistent if emitted together.

### Public entrypoints

Schema types, enums, flags and tables are emitted as Lobster `struct`/`class`/
`enum`/`enum_flags` declarations carrying the schema's own names; a schema name
that collides with a Lobster keyword or builtin is escaped deterministically
(the runtime reserves a documented prefix). The public codec functions are
snake_case, following the Lobster style guide:

- **Packet**, per named packet type `T`:
  - `write_<T>` — the writer; returns the packet as a `string` of
    `CEIL8(bits_written)` bytes after `FLUSH`.
  - `read_<T>` — the one-packet reader; returns the decoded value and the
    logical bit count, and refuses (returns a refusal verdict) on the first
    failure or at `END`.
  - `<T>_max_bytes` / `<T>_max_bits` — the sizing constants (§4 of
    `docs/PACKET-WIRE-ALGORITHM.md`), usable directly to size a write buffer.
- **Fixed-form table**, per table `T`:
  - `<T>_fixed_save` — the fixed-form writer (the §3.1 template write).
  - `<T>_fixed_load` — the one-path fixed-form reader (§4); returns the value
    and a verdict (`read` / `refused`) per `docs/SPEC-TABLES.md` §4, and never
    a partial value.
- **Block** (`docs/SPEC-TABLES.md` §19) and **cook** (§7), as their slots
  carry them: `block_open` / `block_load` and the cook's node-dump surface.

The write-side bound checks use Lobster's own idiom — the packet assertion with
assertions on (SPEC §5.1's per-leg table; `docs/rulings.json` `write-refusal`)
— and the read side refuses in every build, in every packet target
(`docs/PACKET-WIRE-ALGORITHM.md` §3, §5).

## THE RUNTIME

The runtime is checked-in Lobster source under
`internal/codegen/lobster2/runtime/`, imported by the generated
`<Base>.lobster` files, never generated. It is the port's one place for the
wire primitives, so every slot and every generated file shares one cursor and
one refusal discipline. It is organized as one module per slot plus a core
(`runtime/slot_<slot>.lobster`, `runtime/core.lobster`), so a slot's runtime
ships with the slot that needs it and the whole runtime compiles when the slots
are wired.

The core provides:

- **The byte-buffer abstraction.** A packet or fixed-form record is a Lobster
  `string`; writes go through `string_with_capacity` + the `write_*_le`
  builtins, reads through the `read_*_le` builtins. The runtime owns the
  mapping so generated code never reaches a raw builtin.
- **The bit cursor** (§1 of `docs/PACKET-WIRE-ALGORITHM.md`): a 64-bit scratch
  word and a scratch-bit count over the `string` buffer, with `put_bits` /
  `get_bits` (width `[1,32]`), `put_value` / `get_value` (width `[1,64]`,
  low-32 first), `put_groups32` / `get_groups32` (up to 128 bits), `align_write`
  / `align_read`, `put_bytes` / `get_bytes`, and `flush` / `bytes_written`. The
  scratch word is held in a 64-bit `int` and every unsigned shift and mask is
  masked to width, because `int` is signed.
- **Unsigned-domain integer arithmetic.** Ranged integers compute
  `offset = unsigned(value) − unsigned(min)` and compare against
  `unsigned(max) − unsigned(min)` in the unsigned domain, in the range's own
  width (32, 64, or 128). Lobster's signed 64-bit `int` performs the two's
  complement subtraction; the runtime carries the masks that make the offset,
  the span and the comparison behave as unsigned, including ranges that cross
  zero and spans above `2^31`, and the four-group 128-bit path.
- **The finite-float law.** `float32` / `float64` read their raw bits (through
  `read_uint32_le` / `read_uint64_le`), test the IEEE-754 pattern, and refuse a
  NaN or an infinity as `non_finite_float` before materializing the value;
  `-0` and subnormals stay bit-exact. `write_float32_le` / `write_float64_le`
  carry the finite pattern.
- **`bits_required(min,max)`** — zero bits when `min == max`, else the bit
  length of `max − min` in the range's own width (§2.1 of the packet page).
- **The compressed-float arithmetic** (§2.5 write, §3.4 read of the packet
  page): the fold, the two roundings with no FMA, and the quantization clamp
  that is not a value clamp.
- **Text content** (§3.6 of the packet page): interior-null over the used
  bytes, then UTF-8 well-formedness under Unicode Table 3-7 (overlongs,
  surrogates, `> 10FFFF`, `0xFE`/`0xFF`, truncations refuse). The runtime's own
  validator is the one place these checks live; no target traps or aborts on a
  malformed payload.
- **The fixed-form engine** (`docs/FIXED-FORM-ALGORITHM.md` §1–§4): `fnv1a64`
  over the layout's bytes with the definitions digest; the layout walk and the
  seven pre-record rules; the plan compile (`copy`/`count`/`text`/`ordinal`/
  `widen`/`const`/`present`), the prefill, the run, the scatter, and the bounds
  pass; the dead-byte zero check; and the refusal verdict naming each reason.
- **The refusal discipline.** A read failure is terminal and the output is
  unspecified; the runtime returns a verdict, never traps, panics or aborts on
  hostile bytes. `REFUSE` in the algorithm pages is a return of the refusal
  verdict with the named reason; `ASSERT` is write-side and debug-only where
  Lobster has that idiom.

The runtime imports nothing outside Lobster's standard modules; anything the
harness must supply beyond the language (the `modules` directory) is passed via
`--import` (see THE HARNESS).

## THE SLOTS

The port is built as **36 pre-wired, hyphenated slots**, one per digest in
`docs/briefs/SLOT-DIGESTS.md`. A slot is the atomic unit of wiring: it names a
construct or a closed set of constructs, the corpus that proves it, its
refusals, and its negative control. A slot is *wired* only when its test is
green against that corpus and its negative control goes red where the digest
says it must.

Each slot owns four files:

- **`slot_<slot>.go`** — in `internal/codegen/lobster2`, the emitter for the
  slot's constructs: it walks `ir.Unit` for exactly the constructs the digest
  names and emits the Lobster declarations and codec bodies into the unit's
  files.
- **`runtime/slot_<slot>.lobster`** — in `internal/codegen/lobster2/runtime/`,
  the checked-in Lobster runtime for the slot's primitives, imported by the
  generated `<Base>.lobster` files.
- **`slot_<slot>_test.go`** — in `internal/codegen/lobster2`, the Go test that
  generates the slot's corpus unit, runs it through `lobster2run` (THE HARNESS),
  and asserts the refusals and the negative control.
- **`compiler/carries_lobster2_<slot>.go`** — the slot's carry registration: it
  declares the constructs from `compiler/carries.go`'s `carryConstructs` that
  this slot carries, via `registerCarried("lobster2", construct)`, so the
  central construct gate refuses only what lobster2 does not yet carry. The
  base registration is `compiler/carries_lobster2.go` (`registerCarries`);
  Go's init order — file-name order — runs the base before the per-slot
  `registerCarried` files.

The 36 slots, in the order `SLOT-DIGESTS.md` lists them:

| # | slot | surface |
|---|---|---|
| f01 | `f01-fixed-form-core` | fixed-form core, layout identity from lock/lineage |
| f02 | `f02-fixed-form-evolution` | reads layouts recorded in the lineage lock |
| f03 | `f03-block-form` | block form rows and the block dump oracle |
| f04 | `f04-cook-form` | cook framing and the canonical node dump |
| f05 | `f05-reflection-descriptors` | descriptors agree with generated code |
| f06 | `f06-cards-table` | `Card.schema` composition (fixed identity, then table constructs) |
| p01 | `p01-const-enum-flags` | `const` / `reserved` / enum / flags |
| p02 | `p02-int-bits` | `bits(N)`, bare `intN`/`uintN`, `bool` |
| p03 | `p03-ranged-int` | `PUT_RANGED` / `GET_RANGED`, unsigned domain |
| p04 | `p04-floats-compressed` | finite floats and the compressed float |
| p05 | `p05-int128-fixed` | `uint128`, ranged `int128`, `fixed`/`ufixed` |
| p06 | `p06-strings-bytes` | `string(N)` / `bytes(N)` length + align + bytes + text checks |
| p07 | `p07-packet-arrays` | `[N]T`, `[Min..N]T`, `[..N]T` |
| p08 | `p08-packet-structs-unions` | nested types, `if`/`else`, unions |
| t01 | `t01-table-scalars` | table scalar fields, §3 wire + §4 verdict |
| t02 | `t02-table-floats` | table floats, non-finite rule |
| t03 | `t03-table-int128-fixed` | table 128-bit and scaled encodings |
| t04 | `t04-table-strings-bytes` | table strings/bytes content rules |
| t05 | `t05-table-blobs` | counted byte content, the blob encoding |
| t06 | `t06-table-by-value-pointers` | id-table references, dangling/wrong-kind refusals |
| t07 | `t07-table-fixed-counted-arrays` | fixed and counted arrays, bounded counts |
| t08 | `t08-table-unbounded-lists` | count-then-elements, hostile counts refuse |
| t09 | `t09-table-pointer-lists` | list count, then references through the id table |
| t10 | `t10-table-keyed-arrays` | enum-keyed arrays, key + element pairs |
| t11 | `t11-table-maps` | count then key/value pairs, repeated keys refuse |
| t12 | `t12-table-optionals` | presence marker, present + truncated refuses |
| t13 | `t13-table-unions-table-arms` | tag then the selected table arm |
| t14 | `t14-table-unions-any-arm` | any-arm payloads decoded by their own rules |
| t15 | `t15-table-packet-types` | packet-typed fields, bit-packed LSB-first inside |
| t16 | `t16-table-64bit-id-vocab` | full 64-bit id vocabulary |
| t17 | `t17-table-defaults-renames` | defaults initialize storage, renames by lineage |
| t18 | `t18-table-widening-evolution` | widening accepts older layouts, §4 report classes |
| t19 | `t19-table-retain-unknown` | retain-unknown byte-exact rewrite |
| t20 | `t20-table-message-form` | message form resave, batch shape/verdict |
| t21 | `t21-table-json-read` | §16 JSON read, json-hostile verdicts |
| t22 | `t22-table-json-write` | §16 JSON write, canonical text |

The digests name dependency edges (e.g. `f06` needs `f01`, `t01`, `t06`, `t07`,
`t15`; `t15` needs the packet slots). A slot's test may only rely on slots the
digest names; the pre-wiring order is the dependency order, and a slot whose
dependency is not yet wired stays red, not skipped.

## THE HARNESS

`lobster2run` is the Go test helper that executes emitted Lobster source plus
the runtime, inside `internal/codegen/lobster2`. It is the port's one way to
run generated code, so every `slot_<slot>_test.go` drives it and never shells
out on its own.

- **Input.** The generated `<Base>.lobster` files (from `Generate`) plus the
  checked-in `runtime/*.lobster` modules for the slot under test, and the
  slot's test program (a small `.lobster` main that reads a golden, decodes it,
  and asserts the verdict, or writes and round-trips).
- **Directory.** It writes those files into a fresh `t.TempDir()` and runs the
  toolchain there, so no run touches the repository.
- **Toolchain.** It locates the Lobster **v2026.8** binary at
  `$HOME/sdk/lobster-v2026.8/bin/lobster` (available on `PATH`), and invokes it
  with the test program as `FILE`. When the program or the runtime imports
  modules, it passes `--import` to `$HOME/sdk/lobster-v2026.8/modules` (the
  reference `modules` directory the language ships), as
  `docs/lang/lobster/command_line_usage.md` describes.
- **Timeout.** Each run is bounded to **60s**; exceeding it fails the test
  rather than hanging the suite.
- **Assertions.** The helper returns the program's exit status and stdout;
  the test asserts accept/reject verdicts, the logical bit count against the
  `.bits` oracle, and the negative control's refusal. A green run means the
  slot's corpus is accepted exactly, its refusals refuse by name, and its
  negative control goes red where `SLOT-DIGESTS.md` says it must.

The harness is the port's conformance entry point: the packet slot tests prove
against `docs/PACKET-WIRE-ALGORITHM.md` §6 in its order, the fixed-form slot
tests against `docs/FIXED-FORM-ALGORITHM.md` §1–§4, and the table slot tests
against `docs/SPEC-TABLES.md` §3 and the §4 verdict. A slot is wired only when
its `lobster2run` invocation is green; the coverage matrix cell
(`docs/PACKET-WIRE-ALGORITHM.md` §7) is ticked for a construct only then.
