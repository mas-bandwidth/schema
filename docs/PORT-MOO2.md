# PORT-MOO2 — the `moo2` target

This is the clean-room specification for the `moo2` code generation target: a
schema backend that emits **Moo 1.3.0** source (`.moo` scripts) and its runtime,
and proves the packet wire and the table wire byte-for-byte against the shared
oracles. It is written from `docs/SPEC.md`, `docs/SPEC-TABLES.md`,
`docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md` alone, with
the Moo language reference under `docs/lang/moo/` (README.md, DESIGN.md,
DETERMINISM.md, PATCHES.md) as the statement of the language the generated
scripts are written in. It does not read or copy any existing backend.

## THE OVERVIEW

The `moo2` target is one built-in generator, registered the way every backend
is: a single target file behind a build tag and one emitter package.

- **Target name** `moo2`; build tag `//go:build schema_leg_moo2`; the target
  file `compiler/target_moo2.go` registers `moo2Target` through
  `registerBuiltin` and answers `--lang moo2`.
- **Emitter package** `internal/codegen/moo2` (import path
  `github.com/mas-bandwidth/schema/v3/internal/codegen/moo2`). Its `Generate`
  walks `ir.Unit` and returns the emitted files keyed by output name, in one
  call, deterministic to the byte (SPEC.md §6.1).
- **The language.** The emitted scripts are Moo 1.3.0 — the deterministic,
  fixed-point fork of Luau described in `docs/lang/moo/README.md`. Everything a
  generated codec must not depend on — addresses, clocks, the environment,
  platform libm — Moo already removes or pins (`docs/lang/moo/DETERMINISM.md`):
  object keys hash by a per-VM creation number, GC paces by allocation units,
  `number` is Q48.16 fixed point, and there is no float, no NaN, no infinity
  inside the VM. A generated codec therefore inherits determinism by
  construction: the same schema and the same bytes give bit-identical output on
  every supported platform, which is what the golden-wire gate pins.

The port is organized as **36 pre-wired slots** (see THE SLOTS). A slot is one
wire construct, or one coherent group of constructs, with exactly four files:
an emitter half, a runtime module, a test, and a carry declaration. The
foundation card lays all 36 down as named files; each later card fills one
slot. Nothing in the target is added or named outside the slot list.

The generated output mirrors SPEC.md §6.1's shape rule: **one generated file
per schema file**, `<Base>.moo`, deterministic to the byte, headed by the
do-not-edit line and the `Schema:` line in Moo's `--` comment. The runtime the
codecs call is emitted beside the unit from `internal/codegen/moo2/runtime/`,
and the unit stands alone: a generated module `require`s nothing outside its
own directory (PORTING.md M4b).

## THE WIRE CONTRACT

The target implements the two wires exactly as the algorithm pages state them,
and is held to the same oracles every other backend is. The contract is the
wire's bits, bytes, refusals and one-path promise; the shape (how the generated
`.moo` gets there) is the port's own, and the oracle decides.

**The packet wire.** `docs/PACKET-WIRE-ALGORITHM.md` §1 states the stream — the
bit cursor over a byte buffer, LSB-first, scratch flushed as little-endian
64-bit words, `PUT_BITS`/`GET_BITS` of width `[1, 32]`, quantities wider than
32 split low 32 bits first, `ALIGN`, and `BYTES` riding length-then-align-then-
payload. The field encodings are `docs/SPEC.md` §4.3: ranged integers encode
`value − min` in `bits_required(min, max)` bits in the unsigned domain, bare
`intN`/`uintN` ride exactly N raw bits, `float32`/`float64` ride their finite
IEEE-754 bit pattern (`-0` and subnormals bit exact, a NaN or an infinity
refused `non_finite_float`), `string(N)`/`bytes(N)` carry a ranged length then
the used bytes, a union is a tag then the selected arm, and `const`/`reserved`/
`align` are the primitive items. The two-rounding compressed float (§2.5/§3.4)
is the one construct whose arithmetic the port must not transliterate wrongly:
the generator folds the schema facts (`delta`, `steps`, `wire_bits`) at
generation time in float32, and the runtime never fuses the multiply and the
`+ 0.5` — Moo's number model makes FMA impossible inside the VM, and the
float32 rounding barrier is reached through Moo's exact float boundary
(`docs/lang/moo/DESIGN.md`, "Boundary"; `docs/lang/moo/DETERMINISM.md` item 18),
never through a platform libm.

The read side is §3's one rule: validate everything in every build, reject
never clamp, and refuse a final byte whose unused bits are non-zero. The
`testdata/wire/packet-end/README.md` vectors pin that rule: `exact.bin`
accepts, `trailing.bin` (a whole byte left) refuses, and `padding.bin`
(nonzero unused bits) refuses — the reader's `END` check.

The proof order is `docs/PACKET-WIRE-ALGORITHM.md` §6: the paired
`bench_mixed` golden and variants, the packet goldens beside their `.bits`
counts, the packet-defaults, the classic serialize twins (`string.txt`,
`int128.txt`, `fixed.txt`, …), the selected-arm byte `0x51`, the check suites,
the negative controls (one per named refusal), the bit-flip sweeps, and the
examples corpus.

**The table wire.** `docs/SPEC-TABLES.md` §3 states the three live forms and
the registry. The fixed form — form byte `3`, the seven reserved bytes, the
eight-byte hash, the layout, then records — is the algorithm in
`docs/FIXED-FORM-ALGORITHM.md` §1–§4: the layout and its synthetic children and
closed kind set (§1), the file framings and the load in order (§2), the record
and its writer with the one live-extent rule (§3), and the one reader path —
the plan, the prefill, the run, the scatter, and the bounds pass, dead bytes
checked for zero, ranges and ordinals refused by name (§4). The variable form
(form byte `1`) and the message form (form byte `2`) are the same three-part
framing `docs/SPEC-TABLES.md` §3 states, and the evolution of the fixed table
is `docs/FIXED-FORM-ALGORITHM.md` §5 (the monotone `BASELINE` law, `COMPILE`
from the lock, `LOAD` by hash).

**Determinism and canonical encoding.** Equal post-quantization values produce
identical bytes, deterministically, across compiler versions (SPEC.md §6.1;
`docs/PACKET-WIRE-ALGORITHM.md` §4). Because Moo gives the same program the
same bits everywhere, the codec's canonical encoding reduces to the wire being
a pure function of the value and the schema facts — which is exactly what the
golden gate compares. A canonicalization slip is a correctness bug, not a size
regression.

## NAMES

Generated names are deterministic and follow SPEC.md §6.1's family —
`WriteX`/`ReadX`, the type name in the function name in every target, the
package as the module namespace.

**Files.** One generated file per schema file, named `<Base>.moo` from the
source file's basename (never an invocation-relative path), so the same input
produces the same bytes wherever the compiler runs. The header is two `--`
comment lines: the `Code generated by the schema compiler … DO NOT EDIT.` line
and the `Schema: https://github.com/mas-bandwidth/schema …` line. A unit that
declares tables grows the table-side files on the same basename (`<Base>` for
the packet codecs and the table/fixed-form/block/cook/json codecs), plus the
per-unit runtime home, all named for the package so file order never relocates
a shared module (SPEC.md §6.1; SPEC-TABLES.md §19.2's rule for every port).

**Packet entrypoints.** Per declared `type` and per `union`:

- `Write<Name>(stream, value)` — straight-line write in wire order; returns the
  stream, its size read from the stream's own running count after `Flush`.
- `Read<Name>(stream, value)` — straight-line read with full validation,
  returning `true`/`false` (the Moo idiom for a latched verdict); the refusal
  is terminal and the output object is unspecified on failure (SPEC.md §5).
- `MaxBits<Name>` / `MaxBytes<Name>` — the constants that size a write buffer
  (`MaxBytes` rounded to the 8-byte write-buffer granularity).
- For a `union`: `Write<Union>` / `Read<Union>` with the tag framing, the
  `<Union>Type` tag table (`None = 0`, variants dense from 1, `Max` the variant
  count), and the debug-name function.
- `ProtocolId` — one constant per unit.

**Table entrypoints.** Per declared table the name-first surface
`docs/SPEC-TABLES.md` §11 states, in Moo's own spelling: `<name>_load`,
`<name>_save`, `<name>_measure` for the variable form, the fixed form's
`<name>_fixed_load`/`<name>_fixed_save`, the block form's `<name>_block_open`
and the cook form's `<name>_cook_open`, and the text form's
`<name>_from_json`/`<name>_to_json`. The read entry returns the verdict and the
value; the write entry returns the bytes or a refusal. The name is claimed like
any other generated name, so a schema field that collides with it is refused at
generate time rather than silently rebound.

Moo has no static types, so the storage mapping (SPEC.md §6.1's table,
translated to Moo) is fixed by the runtime and stated there: the integer family
to a Q48.16 `number` where the value fits, 64-bit and 128-bit and fixed-point
values to composed 32-bit lanes where it does not, a float to its raw IEEE bit
pattern, a `type` to a Moo table, an enum to an integer `number`, a union to a
tagged table, and `string(N)`/`bytes(N)` to a Moo byte string.

## THE RUNTIME

The runtime lives in `internal/codegen/moo2/runtime/` and is emitted beside
every unit byte-identically, one module per concern, so a generated module
`require`s only its own directory (PORTING.md M4b). It is written in Moo
1.3.0's standard library, never a sibling checkout.

**The bitstream (`stream.moo`).** The packet wire's `WriteStream`/`ReadStream`
over a `buffer`: `PUT_BITS`/`GET_BITS` of width `[1, 32]` with a 64-bit
scratch, LSB-first, flushed little-endian; `PUT_VALUE`/`GET_VALUE` up to 64
bits with the low-32-first split; `PUT_GROUPS32`/`GET_GROUPS32` for the 128-bit
family and fixed point; `ALIGN`; `PUT_BYTES`/`GET_BYTES`; and `bits_required`.
Bit-level access rides Moo's `buffer.readbits`/`buffer.writebits`, and byte
access rides `buffer.readu8`/`writeu8` and `string.byte`/`string.char`, all
with the integer-valued argument rule Moo imposes (`docs/lang/moo/DESIGN.md`,
"Exact integers"). The read slack — at least 8 bytes past the data — is the
caller's allocation, sized at `n + 8` (`docs/PACKET-WIRE-ALGORITHM.md` §1).

**The value rules (`scalar.moo`).** Ranged integers with the unsigned-domain
offset and the reject-never-clamp read; the enum ordinal over `[0, Max]`;
flags as raw bits; `string(N)`/`bytes(N)` with the interior-null and UTF-8
(Unicode Table 3-7) checks over the used bytes only; the finite-float check on
the raw IEEE pattern (exponent all-ones refuses `non_finite_float`); and the
compressed float's two-rounding quantization, its step constants folded in the
generator.

**The table runtime.** One module per form, named for the package where the
unit has tables: the fixed-form reader/writer and its plan, prefill, scatter
and bounds pass (`docs/FIXED-FORM-ALGORITHM.md` §4); the variable-form node
table and id table (`docs/SPEC-TABLES.md` §3); the message form's batch; and
the block, cook and text (JSON) walks where the port carries them.

**The storage mapping.** Moo's `number` is Q48.16 signed fixed point; every
integer below 2^47 in magnitude is exact. The integer family (`int8..uint32`,
and `int64`/`uint64` whose value fits) is a `number`. Full-range `int64`/
`uint64`, `int128`, `uint128`, `fixed(I,F)` and `ufixed(I,F)` are composed
32-bit lanes (low half first), following PORTING.md M2, because Moo has no
64-bit boxed integer; a 64-bit word on the wire is read and written as two
composed 32-bit halves. `float32`/`float64` are their raw IEEE-754 bit patterns
held as a `number` (the 32- or 64-bit pattern), read and written bit-exact
through the bitstream, the finite check on the pattern itself. A `type` is a
Moo table with one entry per field in declared order; an enum is an integer
`number`; a `flags` mask is a `number` (or two lanes above 2^47); a union is a
table with a tag field and the selected arm's payload; `string(N)`/`bytes(N)`
are Moo byte strings.

**Determinism.** Nothing in the runtime reads a clock, an address, the
environment or the locale. Moo's own guarantees — creation-number hashing and
`tostring`, GC pacing by allocation units, the exact formatter and parser — are
the ones `docs/lang/moo/DETERMINISM.md` states, and the runtime adds no source
of its own. A codec's output is a pure function of the value and the schema
facts, which is what makes the canonical-encoding contract hold.

## THE SLOTS

The target is built as 36 pre-wired slots. The slot names are the hyphenated
keys of `docs/briefs/SLOT-DIGESTS.md`, one digest per construct group, shared
across every language. Each slot names exactly four files, all pre-wired by the
foundation card and filled by later cards:

- `internal/codegen/moo2/slot_<slot>.go` — the emitter half: the `ir.Unit`
  walk for that construct group and the emission of its `.moo` codec. `Generate`
  dispatches to the slots a unit's declarations reach.
- `internal/codegen/moo2/runtime/slot_<slot>.moo` — the runtime module that
  construct's generated codec calls, emitted byte-identically beside the unit.
- `internal/codegen/moo2/slot_<slot>_test.go` — the Go test that generates the
  corpus fixture, runs it under `moo2run`, compares against the oracle, and
  holds the slot's negative control (a planted defect that must go red).
- `compiler/carries_moo2_<slot>.go` — the carry declaration: the target's
  per-slot claim of the constructs that slot carries, registered through the
  carry registry in `compiler/carries.go` (`registerCarries`/
  `registerCarried`), behind `//go:build schema_leg_moo2`, so a unit that uses a
  construct the slot does not carry is refused by name and a conformance case
  that names it answers ABSENT (test/conformance/README.md).

The 36 slots, with the spec each implements and its corpus and refusals, are
the rows of `docs/briefs/SLOT-DIGESTS.md`:

| # | slot | surface | spec |
|---|---|---|---|
| 1 | `f01-fixed-form-core` | fixed | `docs/FIXED-FORM-ALGORITHM.md` §1–§4 form-3 core |
| 2 | `f02-fixed-form-evolution` | fixed | `docs/FIXED-FORM-ALGORITHM.md` §5 evolution; `docs/SPEC-TABLES.md` §21 |
| 3 | `f03-block-form` | fixed | `docs/SPEC-TABLES.md` §19; `docs/FIXED-FORM-ALGORITHM.md` §2 framings |
| 4 | `f04-cook-form` | fixed | `docs/SPEC-TABLES.md` §7; `docs/FIXED-FORM-ALGORITHM.md` §2 framings |
| 5 | `f05-reflection-descriptors` | fixed | `docs/SPEC-TABLES.md` §8 |
| 6 | `f06-cards-table` | fixed | `docs/FIXED-FORM-ALGORITHM.md` §1–§4; `tables/cards` |
| 7 | `p01-const-enum-flags` | packet | `docs/SPEC.md` §4.8, §4.10; `docs/PACKET-WIRE-ALGORITHM.md` §2.2, §2.4 |
| 8 | `p02-int-bits` | packet | `docs/SPEC.md` §4.3, §4.6; `docs/PACKET-WIRE-ALGORITHM.md` §1.1, §1.4, §2.4 |
| 9 | `p03-ranged-int` | packet | `docs/SPEC.md` §4.3; `docs/PACKET-WIRE-ALGORITHM.md` §2.1, §2.4, §3.2 |
| 10 | `p04-floats-compressed` | packet | `docs/SPEC.md` §4.3; `docs/PACKET-WIRE-ALGORITHM.md` §2.5, §3.4 |
| 11 | `p05-int128-fixed` | packet | `docs/SPEC.md` §4.3; `docs/PACKET-WIRE-ALGORITHM.md` §2.4, §3.3 |
| 12 | `p06-strings-bytes` | packet | `docs/SPEC.md` §4.3, §5; `docs/PACKET-WIRE-ALGORITHM.md` §1.3, §2.4, §3.3, §3.6 |
| 13 | `p07-packet-arrays` | packet | `docs/SPEC.md` §4.6; `docs/PACKET-WIRE-ALGORITHM.md` §2.3, §3.3 |
| 14 | `p08-packet-structs-unions` | packet | `docs/SPEC.md` §4.8; `docs/PACKET-WIRE-ALGORITHM.md` §2.2, §2.6, §3.1, §3.5 |
| 15 | `t01-table-scalars` | table | `docs/SPEC-TABLES.md` §3, §4 |
| 16 | `t02-table-floats` | table | `docs/SPEC-TABLES.md` §3 floats, §4 |
| 17 | `t03-table-int128-fixed` | table | `docs/SPEC-TABLES.md` §3 int128/fixed |
| 18 | `t04-table-strings-bytes` | table | `docs/SPEC-TABLES.md` §3 strings/bytes |
| 19 | `t05-table-blobs` | table | `docs/SPEC-TABLES.md` §3 blobs |
| 20 | `t06-table-by-value-pointers` | table | `docs/SPEC-TABLES.md` §3 pointers |
| 21 | `t07-table-fixed-counted-arrays` | table | `docs/SPEC-TABLES.md` §3 arrays |
| 22 | `t08-table-unbounded-lists` | table | `docs/SPEC-TABLES.md` §3 lists |
| 23 | `t09-table-pointer-lists` | table | `docs/SPEC-TABLES.md` §3 pointer lists |
| 24 | `t10-table-keyed-arrays` | table | `docs/SPEC-TABLES.md` §3 keyed arrays |
| 25 | `t11-table-maps` | table | `docs/SPEC-TABLES.md` §2.8, §3 |
| 26 | `t12-table-optionals` | table | `docs/SPEC-TABLES.md` §3 optionals |
| 27 | `t13-table-unions-table-arms` | table | `docs/SPEC-TABLES.md` §3 unions (table arms) |
| 28 | `t14-table-unions-any-arm` | table | `docs/SPEC-TABLES.md` §3 unions (any arm) |
| 29 | `t15-table-packet-types` | table | `docs/SPEC-TABLES.md` §3 packet-typed fields |
| 30 | `t16-table-64bit-id-vocab` | table | `docs/SPEC-TABLES.md` §3 64-bit id vocabulary |
| 31 | `t17-table-defaults-renames` | table | `docs/SPEC-TABLES.md` defaults/renames |
| 32 | `t18-table-widening-evolution` | table | `docs/SPEC-TABLES.md` evolution, §4 |
| 33 | `t19-table-retain-unknown` | table | `docs/SPEC-TABLES.md` retain-unknown |
| 34 | `t20-table-message-form` | table | `docs/SPEC-TABLES.md` message form |
| 35 | `t21-table-json-read` | table | `docs/SPEC-TABLES.md` §16 JSON read |
| 36 | `t22-table-json-write` | table | `docs/SPEC-TABLES.md` §16 JSON write |

The dependencies are the ones `docs/briefs/SLOT-DIGESTS.md` states: the
fixed-form core (`f01`) is the base the other fixed slots need; the table slots
need the table scalars and the construct they compose. A slot's `NEEDS` chain
is the order its card lands, and the foundation card pre-wires every file so a
later card edits a slot rather than adding one.

A slot is "done" when its generated codec passes the oracle its row names and
its negative control goes red — and the four files exist and are wired, not
before.

## THE HARNESS

`moo2run` is the Go test helper that executes emitted Moo 1.3.0 scripts and the
runtime under the `moo` interpreter, and it is the one place a slot's test runs
generated code.

- **The interpreter.** `moo` is located through `$HOME/sdk/moo-v1.3.0/bin/moo`
  on `PATH`. `moo2run` refuses any other binary: it never runs `moo-checked` or
  any checked build, because the conformance verdict is the release behaviour
  and a checked build's overflow errors are not the contract (write-side checks
  follow `docs/rulings.json` `write-refusal`, a refusal in every build in Moo).
  A missing interpreter fails the test by name, never by a silent skip.
- **The working directory.** Every run happens in `t.TempDir()`. `moo2run`
  copies the emitted unit (the generated `.moo` files and the runtime modules)
  into the temp directory, writes the corpus input beside it, and runs the
  script there, so a generated module's `require` resolves inside the unit
  alone (PORTING.md M4b) and nothing leaks from the repository layout.
- **The timeout.** Each script run is bounded by a 60-second timeout; a run
  that exceeds it fails with the script and the deadline named.
- **The answer channel.** Moo has no file API a test can rely on, so a slot
  script prints its verdict and any bytes on stdout, and the shared parser
  `test/conformance/answer-lines.pl` turns those lines into the conformance
  answer files (test/conformance/README.md, "The driver's stdout"). The
  grammar is `<case> <lowercase hex>` or `<case> absent [<reason>]`; any other
  line fails the run.
- **The conformance leg.** `test/conformance/moo2/driver` answers `list` and
  the surfaces the port carries, and `test/conformance/moo2/ci.json` names the
  `moo` pin step, so the port's column on `docs/PORTING.md` is held to the tree
  like every other leg.

Every slot's test drives `moo2run` on the slot's corpus fixture and compares
the decoded bytes and verdict against the oracle the slot's row names; the
slot's negative control plants one defect in a copy of the emitted codec and
requires exactly that slot's row to go red while the rest stay green.
