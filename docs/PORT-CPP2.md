# PORT-CPP2 — the clean-room C++20 target

This page specifies the `cpp2` target: a clean-room C++20 port of the schema
compiler, written from the standard alone and never from the reference `cpp`
backend. It is the port brief. It states what `cpp2` emits, how the emission is
shaped into files, how the slots are wired, and how the harness proves the
result against the oracle.

The port lives under one build tag and one package:

- `//go:build schema_leg_cpp2` — the target is gated out of the builtins until
  its packet surface has claims in `compiler/*_test.go`, exactly as the
  scaffolding in `compiler/newleg.go` states. `go build -tags schema_leg_cpp2`
  is `schema generate --lang cpp2`.
- package `internal/codegen/cpp2` — the emitter, beside its own `runtime/`
  directory of C++20 headers and its per-slot tests.

The compiler-side registration lives in `compiler/target_cpp2.go`; the
construct gate is wired through one `compiler/carries_cpp2_<slot>.go` per slot.

## THE OVERVIEW

`cpp2` is a second C++ backend, independent of the shipped `cpp` reference. The
reference is not the specification: it has accidents, and a port that
transliterates it inherits them as law. `cpp2` implements every algorithm from
the standard pages — `docs/SPEC.md`, `docs/SPEC-TABLES.md`,
`docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md` — and proves
itself against the shared `.schema` files and the binary and JSON fixtures under
`testdata/` and `examples/`. It opens the reference only for a byte question.

The target is named `cpp2` and answers `--lang cpp2`. It is a distinct language
row in the compiler, not an alias of `cpp`: its reserved-word table is its own,
its emitter is its own, and it is registered from its own `init` so that a new
target is one file and one registration (`compiler/target_cpp2.go`).

Three surfaces, in the order a port takes them:

1. **The packet wire** — `PACKET-WIRE-ALGORITHM.md`, the bit stream. Slots
   `p01`..`p08`.
2. **The table wire** — `SPEC-TABLES.md` §3, the byte-oriented form. Slots
   `t01`..`t22`.
3. **The fixed form** — `FIXED-FORM-ALGORITHM.md`, form `3`. Slots
   `f01`..`f06`.

A slot is the unit of work. Thirty-six slots, pre-wired and hyphenated, are
listed under `THE SLOTS`. Each slot is four files: a Go emitter fragment, a
C++20 runtime header, a Go test, and a compiler carries-registration. A slot is
"pre-wired" when those four files exist and its carries registration is
registered, so the compiler's central construct gate already answers for the
constructs the slot covers — before the slot's emission is filled in.

`cpp2` emits C++20. The harness compiles the emitted headers and sources with
`c++ -std=c++20 -O1 -Wall -Werror`; there is no C++11/14/17 compatibility
burden, so the port uses C++20 idioms (`constexpr`, `consteval`,
`std::span`, `std::bit_cast`, `[[likely]]`, concepts) wherever the standard
pages permit shape drift and never where they forbid contract drift.

## THE WIRE CONTRACT

The wire is three algorithms, and `cpp2` holds the contract of each exactly.
The contract is the bits, the bytes, the refusals, the zero-bit degenerate, the
two-rounding compressed float and the one-path promise; the shape is how `cpp2`
gets there.

### The packet wire

`PACKET-WIRE-ALGORITHM.md` §1 is the stream. A write buffer is a multiple of
8 bytes at least `T.MaxBytes`; a read allocation extends at least 8 bytes past
the data. `PUT_BITS`/`GET_BITS` have primitive width `[1,32]`, wider values
split into 32-bit groups least-significant first (§1.1, §1.4). `ALIGN`
zero-pads to a byte boundary and the reader refuses nonzero padding (§1.2).
`string(N)`/`bytes(N)` ride as length, align, then used bytes — the align
inside the primitive (§1.3). Bit order is LSB-first, nothing is aligned or
padded between fields unless the schema writes `align`.

`SPEC.md` §4.3 is the wire model the stream implements, row by row: `bits(N)`,
bare `intN`/`uintN` (signed cast to same-width unsigned first), ranged integers
as `value − min` in `bits_required(min, max)` bits with no zigzag, `bool` as
one bit, a bare `float32`/`float64` as its finite IEEE-754 pattern (`-0` and
subnormals bit exact, a NaN and each infinity refused as `non_finite_float`),
quantized floats by the exact ceil/rounding formulas, enums as
`[0, variant count]`, `flags` as `W` raw bits, `const`/`reserved`/`align` as
emit-and-compare, `[N]T` back to back, `[Min..N]T`/`[..N]T` as a ranged count
then elements, nested types in place, and a union as a ranged tag then only the
selected arm. The 128-bit family and fixed point generalize the low-32-first
rule over up to four groups.

`PACKET-WIRE-ALGORITHM.md` §6 is the oracle. The port proves, in order: the
paired runner's `bench_mixed.bin` golden, the packet wire goldens read-back
byte-identical, the packet-defaults corpus, the serialize shared corpora, the
selected-arm `0x51` oracle, the packet check suites, one negative control per
named refusal, the bit-flip sweeps, and the examples corpus. A `.bits` file is
a decimal logical bit count and a `.bin` is `CEIL8(bits)` bytes; both are the
oracle, and matching bytes while missing the bit count is still red.

The packet-end vectors are the smallest complete refusal proof:
`testdata/wire/packet-end/README.md` declares one type `End` with
`value uint8 | max = 5` (three wire bits) and three files. `exact.bin` is the
single byte `03` and must be accepted; `trailing.bin` is `03 ff`, one whole byte
left after the object, and must be refused; `padding.bin` is `fb`, the same
value with the final byte's five unused bits set, and must be refused. Each
port reads these with its generated public `Read<T>` and holds the verdict.

### The table wire

`SPEC-TABLES.md` §3 is the byte-oriented wire, neutral of schema's packing
opinions: little-endian throughout, nothing aligned, nothing padded. Every
schema file begins with the form byte, and the registry is the only place a
value is assigned. A saved variable-form table is three parts in order — the
form byte `1`, the root body, and the id table — with a body of
`id reference, kind (u8), payload` fields terminated by a zero reference, and a
reference an unsigned LEB128 naming a slot of the id table counted from `1`.
`cpp2` takes nothing from the packet wire for this surface and nothing from the
table wire for the packet surface: no per-field reference, no kind byte, no
length prefix, no terminator, no id table, no clamp on the packet wire.

The fixed form's header rule, the message form's batch framing and the cook and
block accelerators are stated in `SPEC-TABLES.md` §3 and are each a named
follow-on; the fixed form itself is `FIXED-FORM-ALGORITHM.md`.

### The fixed form

`FIXED-FORM-ALGORITHM.md` §1–§4 is form `3`, implemented whole:

- **§1 The layout.** The writer's whole type flattened: `u32 count` then
  `count` entries of 17 bytes, `id` (fnv1a64 of the wire name), `kind`, `size`,
  `children`, walked pre-order. The closed kind set is `1..30`, `32`, `35`. The
  hash is fnv1a64 over the layout bytes (the 4-byte count included) and then the
  definitions digest.
- **§2 The file and the framings.** The form byte and the layout appear once
  per carrier; a record carries only its hash. A file is form byte `3`, seven
  reserved zero bytes (a reader refuses a nonzero one `reserved_not_zero`), the
  layout hash, the layout length, the layout, then records back to back. The
  load order is the §2 step list, refusal by direction for a foreign form byte.
- **§3 The record and the writer.** Every field rides as its declared storage
  image, little-endian, at its declared storage width, nothing padded. The
  writer writes a compile-time zero template and the live extent onto it:
  arrays write `count` elements, text and bytes `length` units, a union the tag
  and taken arm only, an absent optional flag `0` and no payload store. A
  compressed float's `-0` is `+0` on this wire.
- **§4 The reader.** ONE path, one loop over one plan, whether the writer is
  this build or a stranger. The plan is compiled from the layout, the prefill
  zeroes dead bytes, the run scatters values, and the bounds pass refuses a
  count, length, ordinal or ranged value past its bound. Dead bytes are zero on
  read and a nonzero dead byte refuses the whole load.

`cpp2` consumes the schema the compiler already walked. It never walks the type
again in a private twin — a second wire that agrees today drifts tomorrow.

## NAMES

`cpp2` registers under its own reserved-word row. The compiler's registration
(`registerBuiltin` → `requireReservedWords`) panics when a target has no row in
the one reserved-word table (`internal/check`, SPEC §4.6), so the port adds its
row before it registers. The `cpp2` words are the C++20 keyword and literal
set — the C++ row of `reservedLanguages` already names them (`alignas` through
`xor_eq`, with the C++20 additions `char8_t`, `concept`, `consteval`,
`constinit`, `co_await`, `co_return`, `co_yield` and `requires`), plus the
predeclared names a generated declaration would shadow. The checker refuses a
schema name in any supported language's words whatever target is generated, and
an emitter tests its own mapped spellings from `ReservedIn`, never a copy.

Generated identifiers follow the emitter's own escaping, decided once and
documented in the emitter, not restated here. The rules the port must hold:

- The canonical `--lang` spelling is `cpp2`; `Names()` returns `["cpp2"]` only.
  It is not an alias of `cpp` and shares no registration.
- Every name the emitter writes is one the checker has already proven legal in
  C++20: the port does not invent a second escaping table.
- The target's construct declaration is the one source of its identity: the
  `registerCarries` call in `compiler/carries_cpp2.go` (or the per-slot
  `carries_cpp2_<slot>.go` files that call `registerCarried`) answers for
  exactly what `cpp2` carries, and the compiler's central gate
  (`compiler/carries.go`) refuses a unit that uses a construct the target did
  not declare, before the emitter runs.

`cpp2` emits one header per schema file (`Constants.schema` →
`Constants.h`), with sources where the surface needs them, deterministic to the
byte (SPEC §6.1). The output carries no user agent, no build version and no
people — it carries the protocol id, which is what governs compatibility.

## THE RUNTIME

The `cpp2` runtime is a set of C++20 headers emitted beside the generated code,
under `internal/codegen/cpp2/runtime/`, so a generated unit compiles standalone
against them. It is a clean-room runtime: it implements the stream, the reader,
the writer, the table codec and the fixed-form plan from the standard pages, and
never from the serialize library the reference `cpp` target links.

The runtime is split per slot, one header per slot —
`runtime/slot_<slot>.hpp` — so a slot's runtime half is reviewed and proved
beside its emitter half. The headers are header-only and compile under
`c++ -std=c++20 -O1 -Wall -Werror`; they hold no third-party dependency and no
network access, so the harness can compile them in a bare temp directory.

The runtime's public surface is the generated code's surface, named by the
wire: `Read<T>` and `Write<T>` for the packet wire, the table load/save entry
points for the table wire, and the fixed-form batch load/save for form `3`.
Storage is not the wire: a struct is padded and a body is not, a count precedes
its payload on the wire, and a `bool` in memory is not a license to write more
than one bit. The runtime does not transliterate the reference's accidents
(`SCHEMA_WRITE_INLINE`, generator-folded writes, bulk `PUT_BYTES` at a proven
boundary, the word-wise interior-null scan) — it implements the contract and
lets the oracle decide the shape.

## THE SLOTS

Thirty-six slots, pre-wired and hyphenated. Each slot `<slot>` is four files:

- `internal/codegen/cpp2/slot_<slot>.go` — the Go emitter fragment for the slot.
- `internal/codegen/cpp2/runtime/slot_<slot>.hpp` — the C++20 runtime header
  for the slot.
- `internal/codegen/cpp2/slot_<slot>_test.go` — the slot's Go test.
- `compiler/carries_cpp2_<slot>.go` — the slot's construct registration, one
  `registerCarried` (or a `registerCarries` in `carries_cpp2.go`) so the
  central gate answers for the slot's constructs.

The hyphenated names are the shared spec digests of `docs/briefs/SLOT-DIGESTS.md`,
written once and rendered into every language's briefs. The three prefixes name
the three surfaces: `f` the fixed form, `p` the packet wire, `t` the table wire.

### The fixed-form slots

| slot | digest |
|---|---|
| `f01-fixed-form-core` | `FIXED-FORM-ALGORITHM.md` form-3 core; layout identity from the lock/lineage, unheld layouts refuse. The base the other fixed slots NEED. |
| `f02-fixed-form-evolution` | layouts recorded in the lineage lock, retired ones under writer-range rules; invented layouts refuse. NEEDS f01. |
| `f03-block-form` | `SPEC-TABLES.md` §19 block form; row pitch/count checks before any row read. NEEDS f01. |
| `f04-cook-form` | `SPEC-TABLES.md` §7 cook form; little-endian `SCHMCOOK` class, canonical node dump, byte-exact cook-write. NEEDS f01. |
| `f05-reflection-descriptors` | `SPEC-TABLES.md` §8 descriptors agree with generated code; unknown constructs refuse by name. NEEDS f01. |
| `f06-cards-table` | `FIXED-FORM-ALGORITHM.md` §1–§4 core over `tables/cards`; composition order and packet-typed fields. NEEDS f01, t01, t06, t07, t15. |

### The packet-wire slots

| slot | digest |
|---|---|
| `p01-const-enum-flags` | `SPEC.md` §4.8, §4.10; const/reserved emit-and-compare, enum ranged `[0, Max]`, flags `W` raw bits. |
| `p02-int-bits` | `SPEC.md` §4.3, §4.6; `bits(N)`, bare `intN`/`uintN`, `bool`; `PUT_BITS`/`GET_BITS` width `[1,32]`. |
| `p03-ranged-int` | `SPEC.md` §4.3; `value − min` in `bits_required`, read rejects above the span, unsigned end to end. |
| `p04-floats-compressed` | `SPEC.md` §4.3; raw IEEE-754 of a finite value, compressed float's two roundings, non-finite refusal. |
| `p05-int128-fixed` | `SPEC.md` §4.3; low-64-first `uint128`, ranged `int128`, `fixed`/`ufixed` exact round trip. |
| `p06-strings-bytes` | `SPEC.md` §4.3, §5; length then align then bytes; interior-null and UTF-8 refusal for string. |
| `p07-packet-arrays` | `SPEC.md` §4.6; `[N]T` back to back, `[Min..N]T`/`[..N]T` count bounded before iteration. |
| `p08-packet-structs-unions` | `SPEC.md` §4.8; nested in place, if/else zeroes the untaken side, union tag then selected arm. |

### The table-wire slots

| slot | digest |
|---|---|
| `t01-table-scalars` | `SPEC-TABLES.md` §3 table wire, §4 report; per-field references on the table wire, read/refused verdict. |
| `t02-table-floats` | `SPEC-TABLES.md` §3 floats; non-finite refusal, `-0`/subnormals bit exact, defaults initialize storage. |
| `t03-table-int128-fixed` | `SPEC-TABLES.md` §3 int128/fixed; never-clamp rule. |
| `t04-table-strings-bytes` | `SPEC-TABLES.md` §3 strings/bytes; interior-null then UTF-8 over used bytes only. |
| `t05-table-blobs` | `SPEC-TABLES.md` §3 blobs; counted byte content, length above bound refuses before payload. |
| `t06-table-by-value-pointers` | `SPEC-TABLES.md` §3 pointers; references name id-table slots, dangling or wrong-kind refuse. |
| `t07-table-fixed-counted-arrays` | `SPEC-TABLES.md` §3 arrays; fixed arrays carry no count, counted arrays bound the count first. |
| `t08-table-unbounded-lists` | `SPEC-TABLES.md` §3 lists; count bounded by the declared limit before allocation. |
| `t09-table-pointer-lists` | `SPEC-TABLES.md` §3 pointer lists; list count first, then each reference through the id table. |
| `t10-table-keyed-arrays` | `SPEC-TABLES.md` §3 keyed arrays; key+element pairs, keys are ranged values. |
| `t11-table-maps` | `SPEC-TABLES.md` §2.8 maps; count then pairs, repeated keys are damage and refuse. |
| `t12-table-optionals` | `SPEC-TABLES.md` §3 optionals; presence marker, payload only when present, absent = zero form. |
| `t13-table-unions-table-arms` | `SPEC-TABLES.md` §3 unions (table arms); tag then selected arm, tag above count refuses. |
| `t14-table-unions-any-arm` | `SPEC-TABLES.md` §3 unions (any arm); any-arm payloads by their own rules at the table position. |
| `t15-table-packet-types` | `SPEC-TABLES.md` §3 packet-typed fields; embedded packet value bit-packed LSB-first. |
| `t16-table-64bit-id-vocab` | `SPEC-TABLES.md` §3 64-bit id vocabulary; full 64-bit ids, never truncated to 32 bits. |
| `t17-table-defaults-renames` | `SPEC-TABLES.md` defaults/renames; defaults never elide wire fields, renames under lineage. |
| `t18-table-widening-evolution` | `SPEC-TABLES.md` evolution, §4 LoadReport; widening accepts older layouts and reports the class. |
| `t19-table-retain-unknown` | `SPEC-TABLES.md` retain-unknown; unknown content retained byte-exact, report states retained/retain_lost. |
| `t20-table-message-form` | `SPEC-TABLES.md` message form; batch shape and verdict per case, connection identities. |
| `t21-table-json-read` | `SPEC-TABLES.md` §16 JSON read; member names match fields, number/text rules, hostile verdicts. |
| `t22-table-json-write` | `SPEC-TABLES.md` §16 JSON write; canonical member order, number spelling and escaping byte-exact. |

Thirty-six in all: six fixed, eight packet, twenty-two table. Each slot is
pre-wired, and a slot is "done" only when its four files exist, its
carries-registration is registered, and its test is green against the corpus
the digest names. No slot is a skip: a blank slot is a cell nobody has ticked.

## THE HARNESS

The harness is `cpp2run`, the slot's proving ground. It is the driver that
turns emitted C++20 into a running verdict, and it is how a slot's test proves
its emission against the oracle.

`cpp2run` does the following, in order:

1. **Generate.** Run the `cpp2` emitter over the unit (or the slot's fixture
   `.schema`) and collect the emitted headers and sources.
2. **Stage.** Write the emitted files and the `runtime/` headers into a fresh
   `t.TempDir()`, so no build output and no generated byte lands in the
   worktree.
3. **Compile.** Compile the emitted C++20 headers/sources together with the
   runtime, using `c++ -std=c++20 -O1 -Wall -Werror`. `-Wall -Werror` is the
   gate: a warning in the emitted code or the runtime is a failure, and no
   warning is permitted to ship. `-O1` keeps the debug-only `ASSERT` path
   honest without a sanitizer's cost, matching the shape the write-side
   contract demands (SPEC §5.1).
4. **Run.** Run the resulting test binary. The binary reads the fixture's
   oracle files (`testdata/wire/…`, the `.bits` and `.bin` pairs, the
   conformance dumps) and prints its verdict.
5. **Bound.** The run has a **60-second timeout**. A compile or a run past the
   timeout is a failure, named, never a silent hang.

`cpp2run` is a command, not a binary, so a slot can be assembled from what the
backend already has rather than a second copy of it. It writes nothing to
stdout except the protocol, and its verdicts are the slot's verdicts: `refused`
for a named refusal, the re-saved bytes for a write, and an absence is never
credited as a pass.

The harness holds the wire to the oracle on every slot: the packet slots prove
against `PACKET-WIRE-ALGORITHM.md` §6 and the packet-end vectors
(`testdata/wire/packet-end/README.md`), the table slots against
`SPEC-TABLES.md` §3 and the conformance dumps, and the fixed slots against
`FIXED-FORM-ALGORITHM.md` §1–§4. Matching the bytes and missing the bit count
is still red; a re-pinned golden under an unchanged schema is stop-the-line.
