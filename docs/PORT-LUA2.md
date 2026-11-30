# PORT-LUA2.md — the `lua2` target

## THE OVERVIEW

`lua2` is the clean-room Lua 5.4 target of the schema compiler. It is a distinct
target from the existing `lua` target: it is built only from the four standard
documents — `docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md`
and `docs/FIXED-FORM-ALGORITHM.md` — with no inspection of any
`internal/codegen/*/` directory or of `generated/`. Every design decision is
taken from those pages.

It is gated behind the build tag `//go:build schema_leg_lua2` and lives in
package `internal/codegen/lua2`, registered by `compiler/target_lua2.go`. It
emits Lua 5.4.8 modules (one `<Base>.lua` per schema file) plus a shared runtime,
and it proves the packet wire and the table wire against the standard's oracle
fixtures. The target is built slot by slot, one slot at a time (THE SLOTS), each
slot a self-contained emit + runtime + test + carry-registration unit.

Language facts the port relies on, all present in stock Lua 5.4:

- a native 64-bit integer (`lua_Integer`) with the bitwise operators
  `& | ~ << >>` — the packet and fixed-form codecs ride these;
- one number type (`lua_Number`, a double) for `float32`/`float64` and the
  compressed float, each arithmetic operator a rounding of its own, so the
  two-rounding rule holds without a fused multiply-add;
- 128-bit and `fixed(I,F)`/`ufixed(I,F)` quantities are two 64-bit lanes, low
  lane first, exactly as the standard's group rule states.

Lua sits in the **refusal-in-every-build** tier of the write contract
(`SPEC.md` §5.1): every write-side contract violation is a refusal naming the
reason, never a debug-only assertion and never a silent clamp.

## THE WIRE CONTRACT

This page restates the wire as steps for the packet and the table forms; where
the two disagree, the standard is the law and this page is the bug. The target
takes its shape freely — the contract is the bits, the bytes, the refusals and
the one-path promise; the shape is how Lua 5.4 gets there.

### The packet wire — `docs/PACKET-WIRE-ALGORITHM.md` §1, and the oracle §6

§1 fixes the stream. A write buffer is a multiple of 8 bytes at least
`T.MaxBytes`; a read allocation extends at least 8 bytes past the data, because
the reader loads an unconditional 64-bit window at byte granularity. The stream
is a bit cursor, not a field array: bit `i` lives in byte `i/8` at bit position
`i%8` (LSB-first), every multi-byte integer little-endian, nothing aligned or
padded between fields unless the schema writes `align` or a `string`/`bytes`
payload forces a byte boundary.

The primitives the runtime must hold, verbatim in effect:

- `PUT_BITS`/`GET_BITS`, width `[1,32]`; wider values split low-32-first (§1.4);
- `ALIGN` (§1.2) — zero bits to a byte boundary, nonzero padding refused on read;
- `BYTES` (§1.3) — length, then align inside the primitive, then the used bytes;
- `PUT_VALUE`/`GET_VALUE` (`[1,64]`) and `PUT_GROUPS32`/`GET_GROUPS32`
  (`[1,128]`), the 128-bit family generalized to full 32-bit groups from the
  least significant upward;
- `bits_required(min, max)` — `0` iff `min == max`, else `bitlen(max - min)`
  in the range's own width.

The writer (§2) is a straight line of field operations in declared order; a
ranged integer rides `value - min` in the unsigned domain, an enum its ordinal
over `[0, Max]`, a `flags` mask `W` raw bits, a union its tag in
`bits_required(0, variant_count)` bits then only the selected arm, a compressed
float the step index under the two-rounding rule (no fused multiply-add), and a
bare float its finite IEEE-754 bit pattern — a NaN or an infinity is refused on
write and on read as `non_finite_float` (`SPEC.md` §4.3).

The reader (§3) validates everything in every build: ranges, enum bounds, union
tags, alignment padding, constants, reserved bits, counts, lengths, interior
nulls, UTF-8, non-finite floats and buffer exhaustion, and it **rejects, never
clamps**. `END` runs once after the top-level object and refuses a whole byte
left over or a final byte whose unused bits are not zero — the packet-end
contract pinned by `testdata/wire/packet-end/README.md`:

| file | verdict |
|---|---|
| `exact.bin` (`03`, 3 bits) | accepted: the value 3 and no other bits |
| `trailing.bin` (`03 ff`, 3 bits) | refused: one whole byte left after the object |
| `padding.bin` (`fb`, 3 bits) | refused: the final byte's five unused bits are set |

§6 is the proof order the target must satisfy, in order: the paired packet
fixtures (`bench_mixed.bin` and its 64-record variants), the remaining packet
wire goldens read-and-written-back byte- and bit-identical, `packet-defaults/`,
the classic serialize shared corpora, selected-arm construction
(`ArmDefaults.schema`, byte `0x51`), the packet check suites, one negative
control per named refusal, bit-flip sweeps, and the examples corpus. A byte a
port encodes differently is a byte that does not come back; goldens are never
re-pinned under an unchanged schema.

`SPEC.md` §4.3 states the normative wire model the algorithm page is a rendering
of, field type by field type with its classic twin, and it is the law on every
disagreement.

### The table wire — `docs/SPEC-TABLES.md` §3, and `docs/FIXED-FORM-ALGORITHM.md` §1–§4

§3 is the neutral, byte-oriented, little-endian table wire. Every schema file
begins with the form byte — the registry (§3.4) is the only place a value is
assigned, numbered forever, appended at the end, never reinserted. A saved table
is three parts in order: the form byte, the root body, then the id table
trailer. A body is a sequence of `id reference (unsigned LEB128), kind (u8),
payload`, terminated by a zero reference; references name id-table slots, never
invented byte offsets. A table-typed field on the packet wire is the message
form by rule, with no form byte of its own.

§3 carries the fixed form's own wire, which `docs/FIXED-FORM-ALGORITHM.md`
renders as steps in §1–§4:

- §1 — the **layout**: the writer's whole type flattened, `u32 count` then
  `count` entries of `id (u64) + kind (u8) + size (u32) + children (u32)`, walked
  pre-order. The closed kind set (`1..30`, `32`, `35`) and the seven validation
  rules that fire before a single record byte.
- §2 — the **framings**: the form byte and the layout once per carrier; a record
  carries only its hash and is never self-describing. The header, the hash, the
  layout length and the load order, each refusal by name.
- §3 — the **record and the writer**: fields at constant size in declared order,
  a compile-time template zeroed everywhere a value lands, then the live extent
  stored onto it. Dead bytes are zero; a compressed float's `-0` is `+0` on this
  wire.
- §4 — the **reader, ONE path**: one loop over one plan. The plan (copy, count,
  text, ordinal, widen, widenf, const, present entries, the guard chain), the
  prefill of unwritten ranges, the run, the scatter with its named refusals
  (`count_over_bound`, `length_over_bound`, `wire_damaged` for a non-zero dead
  byte or a bool/present byte outside `0`/`1`), and the bounds pass
  (`out_of_range` for a ranged scalar, a union tag or an enum ordinal). The
  reader rejects, never clamps, and dead bytes are checked for zero over every
  record before any record lands.

The report verdict (`read`/`refused`) and the reason field are the caller's
channel for every table refusal (`SPEC-TABLES.md` §4, §6.5); a refused case
decodes nothing further and answers the value its row names, never a partly-read
one.

## NAMES

Output is deterministic to the byte (`SPEC.md` §6.1). One generated module per
schema file:

```
examples/Constants.schema  ->  Constants.lua
examples/Wire.schema       ->  Wire.lua
```

The basename is the schema file's own `<Base>`; the emitted tree mirrors the
schema tree. Every generated module opens with the standard header line and the
`Schema: …` line in a Lua line comment.

**Packet entrypoints** — per `type` (and per `union`) `T`, in its `<Base>.lua`:

| name | surface |
|---|---|
| `Write<T>(value)` | encode; returns the packet as a Lua string, `CEIL8(bits)` bytes; a write-side contract violation refuses by name |
| `Read<T>(bytes, num_bits)` | decode; returns the value and the bits consumed, or `nil, reason` on refusal; `num_bits` is the packet's logical bit count (`8 * #bytes` when omitted) |
| `T.MaxBits` / `T.MaxBytes` | the longest-path constants (`MaxBytes` rounded to the 8-byte granularity) |
| `ProtocolId` | one per unit |

The `Write<T>`/`Read<T>` family is the standard's `Write`/`Read` with the type
name in the function name; the read is the one-packet read and ends with the
`END` check (`PACKET-WIRE-ALGORITHM.md` §3). Nested types read through a per-type
body that does not end.

**Table entrypoints** — the standard's `<Name><Op>` family (`SPEC-TABLES.md` §11),
the root named by its string, over the unit's tables module `T` and the runtime
modules `save`, `load`, `json`:

| surface | names |
|---|---|
| variable wire | `save.Measure(T, name, value)`, `save.Save(T, name, value)`, `load.Load(T, name, bytes, report)` |
| fixed form | `T.FixedMeasure(name, n)`, `T.FixedSave(name, values)`, `T.FixedLoad(name, buf, cap)` |
| message batch | `T.MeasureMessages`, `T.SaveMessages`, `T.LoadMessages` |
| JSON / text | `json.ToJson(T, name, value)`, `json.FromJson(T, name, text, report)` |

A refused read answers `nil` (or `-1` for a size) with the reason in the report
the caller passed, never only in the return.

## THE RUNTIME

The runtime is emitted beside the unit, in
`internal/codegen/lua2/runtime/`, and is byte-identical across every unit that
carries its surface, so a planted byte in one unit's copy is caught. It is one
descriptor-driven body per wire, not per-table code, exactly as the fixed form
demands.

The modules:

- a **bit stream** module holding the packet primitives of
  `PACKET-WIRE-ALGORITHM.md` §1 — the scratch/`bits_written` write cursor and
  the window/`bits_read` read cursor over a Lua string, `PUT_BITS`/`GET_BITS`,
  `ALIGN`, `BYTES`, `PUT_VALUE`/`GET_VALUE`, `PUT_GROUPS32`/`GET_GROUPS32`,
  `bits_required` — on Lua 5.4's 64-bit integers and `& | ~ << >>`; 128-bit
  values as two 64-bit lanes, low first;
- a **variable-wire** reader/writer holding `SPEC-TABLES.md` §3 — form byte,
  LEB128 references, id table, kind/payload fields, the report verdicts;
- a **fixed-form** reader holding `FIXED-FORM-ALGORITHM.md` §4 — the plan, the
  prefill, the run, the scatter and the bounds pass, the guard chain, the dead
  byte check, on a plan laid once beside the identity plan and each lineage
  plan;
- a **descriptor + JSON/text** walk for `SPEC-TABLES.md` §16 (read and write);
- the **block** (§19) and **cook** (§7) accelerators.

The runtime never allocates per value on the fixed form: storage is caller-owned
and the plan's destination is the caller's table. Lua's number is a double, so a
`float32` rides its finite IEEE-754 pattern and a `float64` its pattern; the
non-finite rule is enforced by the runtime on both sides (`non_finite_float`).

## THE SLOTS

The target is delivered as **36 pre-wired hyphenated slots**, one per construct
family of the standard, taken in this order from the shared digest
(`docs/briefs/SLOT-DIGESTS.md`): the six fixed-form slots `f01`–`f06`, the eight
packet slots `p01`–`p08`, and the twenty-two table slots `t01`–`t22`.

Each slot is four files:

```
internal/codegen/lua2/slot_<slot>.go        the emitter source for the slot
internal/codegen/lua2/runtime/slot_<slot>.lua   the slot's runtime module
internal/codegen/lua2/slot_<slot>_test.go   the Go test: corpus + negative control
compiler/carries_lua2_<slot>.go             registers the slot's carried §2 constructs
```

The `compiler/carries_lua2_<slot>.go` file calls `registerCarried("lua2", …)`
for each `SPEC-TABLES.md` §2 construct the slot's codec brings online; it runs
after `compiler/carries_lua2.go`'s `registerCarries("lua2", …)` because Go runs
a package's `init` functions in file-name order, so the carries registry names
exactly what the target carries (the compiler's `carries`/`Carried` registry).
A slot's test proves the slot against its corpus and its one negative control,
which must turn the test red when the planted guard is removed.

The 36 slots, in wiring order:

| # | slot | standard it proves |
|---|---|---|
| 1 | `f01-fixed-form-core` | `FIXED-FORM-ALGORITHM.md` form-3 core |
| 2 | `f02-fixed-form-evolution` | `FIXED-FORM-ALGORITHM.md` evolution |
| 3 | `f03-block-form` | `SPEC-TABLES.md` §19; `FIXED-FORM-ALGORITHM.md` §2 |
| 4 | `f04-cook-form` | `SPEC-TABLES.md` §7; `FIXED-FORM-ALGORITHM.md` §2 |
| 5 | `f05-reflection-descriptors` | `SPEC-TABLES.md` §8 |
| 6 | `f06-cards-table` | `FIXED-FORM-ALGORITHM.md` §1–§4 |
| 7 | `p01-const-enum-flags` | `SPEC.md` §4.8, §4.10 |
| 8 | `p02-int-bits` | `SPEC.md` §4.3, §4.6 |
| 9 | `p03-ranged-int` | `SPEC.md` §4.3 |
| 10 | `p04-floats-compressed` | `SPEC.md` §4.3 |
| 11 | `p05-int128-fixed` | `SPEC.md` §4.3 |
| 12 | `p06-strings-bytes` | `SPEC.md` §4.3, §5 |
| 13 | `p07-packet-arrays` | `SPEC.md` §4.6 |
| 14 | `p08-packet-structs-unions` | `SPEC.md` §4.8 |
| 15 | `t01-table-scalars` | `SPEC-TABLES.md` §3, §4 |
| 16 | `t02-table-floats` | `SPEC-TABLES.md` §3 |
| 17 | `t03-table-int128-fixed` | `SPEC-TABLES.md` §3 |
| 18 | `t04-table-strings-bytes` | `SPEC-TABLES.md` §3 |
| 19 | `t05-table-blobs` | `SPEC-TABLES.md` §3 |
| 20 | `t06-table-by-value-pointers` | `SPEC-TABLES.md` §3 |
| 21 | `t07-table-fixed-counted-arrays` | `SPEC-TABLES.md` §3 |
| 22 | `t08-table-unbounded-lists` | `SPEC-TABLES.md` §3 |
| 23 | `t09-table-pointer-lists` | `SPEC-TABLES.md` §3 |
| 24 | `t10-table-keyed-arrays` | `SPEC-TABLES.md` §3 |
| 25 | `t11-table-maps` | `SPEC-TABLES.md` §2.8, §3 |
| 26 | `t12-table-optionals` | `SPEC-TABLES.md` §3 |
| 27 | `t13-table-unions-table-arms` | `SPEC-TABLES.md` §3 |
| 28 | `t14-table-unions-any-arm` | `SPEC-TABLES.md` §3 |
| 29 | `t15-table-packet-types` | `SPEC-TABLES.md` §3 |
| 30 | `t16-table-64bit-id-vocab` | `SPEC-TABLES.md` §3 |
| 31 | `t17-table-defaults-renames` | `SPEC-TABLES.md` defaults/renames |
| 32 | `t18-table-widening-evolution` | `SPEC-TABLES.md` evolution, §4 |
| 33 | `t19-table-retain-unknown` | `SPEC-TABLES.md` retain-unknown |
| 34 | `t20-table-message-form` | `SPEC-TABLES.md` message form |
| 35 | `t21-table-json-read` | `SPEC-TABLES.md` §16 |
| 36 | `t22-table-json-write` | `SPEC-TABLES.md` §16 |

Order is load-bearing: `f01-fixed-form-core` is the base the other fixed slots
need, `f06-cards-table` composes after it and the table scalar/pointer/array/
packet-typed slots, and the packet and table slots follow the digest's stated
`NEEDS` edges. A slot is wired (emitter + runtime + test + carry registration)
before the slots that need it are attempted.

## THE HARNESS

`lua2run` is the target's execution harness: a Go helper in the `lua2` test
package that runs an emitted unit end to end against a real Lua 5.4 interpreter.
It:

- writes the generated `<Base>.lua` modules and the runtime into `t.TempDir()`,
  so each run is isolated and nothing leaks outside the test;
- invokes `lua` (Lua 5.4.8, whose native 64-bit integers and bitwise operators
  `& | ~ << >>` are the target's value model) on the entry module, with
  `package.path` confined to the unit's directory and `package.cpath` empty, so
  the unit resolves only the runtime emitted beside it;
- enforces a **60-second timeout** on the subprocess, so a divergent runtime
  fails the test by timeout rather than hanging the suite;
- returns the captured stdout/stderr and exit code to the calling test, which
  compares them against the oracle (a golden `.bin`/`.bits` pair, a report row,
  or a pinned text form).

The harness is what makes every slot's `_test.go` an executable proof rather
than a source-only comparison: the slot test compiles a fixture schema, emits
Lua with `Generate`, runs it through `lua2run`, and requires the bytes, the bit
count, the report verdict or the negative control to match the standard's
oracle. `make/lua2.mk` wires `test-lua2` (the `go test` of the package) into the
build, and the build tag `schema_leg_lua2` keeps the target out of the builtins
until the packet surface has claims in `compiler/*_test.go`.
