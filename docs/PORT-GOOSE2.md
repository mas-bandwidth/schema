# PORT-GOOSE2

This is the port plan for the clean-room **goose2** target: the schema packet
and table codec emitted as Goose v2026.2 sources. It names the target, the
wire it must reproduce, the files it emits, the runtime that carries the
bit stream and the table plan, the 36 conformance slots the port is split
into, and the harness that compiles and executes the emitted code.

The target is `//go:build schema_leg_goose2`, package
`internal/codegen/goose2`, registered from
`compiler/target_goose2.go` behind the same tag so it stays out of the
builtins until the packet surface has claims. Everything below is a design
decision taken from the specification alone:
`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md`,
`docs/FIXED-FORM-ALGORITHM.md`, and the bundled Goose language reference
under `docs/lang/goose/` (`goose_spec.md`, `stdlib.md`, `packages.md`,
`testing.md`). The existing ports — `moo-v1.3.0-checked`, `lobster-src-*`,
and every live `internal/codegen/*/` directory and `generated/` tree — are
never read, inspected, or copied.

## THE OVERVIEW

Goose is the language the emitted code is written in, and its reference is
`docs/lang/goose/goose_spec.md`. The port emits one `.goose` file per schema
file, plus a runtime of `.goose` modules emitted beside it; the runtime
holds the stream primitives and the table-load plan, and the emitted files
hold the per-type storage and the straight-line codecs. Goose is a
**refusal-in-every-build** leg (`docs/SPEC.md` §5.1: the assert legs are a
closed list and every new language refuses in every build), so every write
contract and every read validation is a Goose-level refusal — a returned
`false` or `-1` with the reason latched — never a debug-only assertion and
never a clamp.

The port is organized as 36 hyphenated slots (below), the units of
conformance named in `docs/briefs/SLOT-DIGESTS.md`. Each slot owns one
generated-codec concern (a packet primitive, a table construct, or a fixed
form) and ships four artifacts: the Go code generator, the Goose runtime
module, the Go test, and the compiler carries registration. A slot is
"wired" when its generator emits, its Goose runtime compiles under the
harness, its Go test is green, and its carries registration admits the
construct.

The split is deliberate. The packet wire and the table wire are different
wires (`docs/PACKET-WIRE-ALGORITHM.md` §8: take nothing from the table
wire), and the fixed form is a third, plan-driven reader
(`docs/FIXED-FORM-ALGORITHM.md` §4). The slots keep the three surfaces from
crossing, so a packet slot never emits a per-field reference and a table
slot never emits an LSB-first scratch.

## THE WIRE CONTRACT

The contract the port must reproduce, cited from the standard, not from any
existing port.

**The packet wire.** `docs/PACKET-WIRE-ALGORITHM.md` is the document a port
implements the packet wire from; where it and `docs/SPEC.md` disagree, SPEC
is the law (§0). §1 of that page states the stream: a bit cursor over a
byte buffer, LSB-first (bit `i` lives in byte `i/8` at bit position `i%8`),
a 64-bit scratch flushed as little-endian words, `PUT_BITS`/`GET_BITS` with
primitive width `[1,32]`, `ALIGN`, `BYTES`, and quantities wider than 32
bits sent low 32 bits first (§1.1–§1.4). The reader's `END` runs once after
the top-level object and refuses a whole byte left over or nonzero unused
bits in the final byte; a read allocation extends at least 8 bytes past the
data. §6 states the oracle: the `.bin`/`.bits` pairs under `testdata/wire/`,
the paired `bench_mixed` record, `testdata/wire/packet-defaults/`, the
classic serialize twins, the negative controls one per named refusal, and
the bit-flip sweeps — prove against them, in that order, and never re-pin a
golden under an unchanged schema. `testdata/wire/packet-end/README.md` is
the smallest proof: `PacketEnd.schema` declares one type `End` whose only
field is `value uint8 | max = 5` (three wire bits), and the three vectors
`exact.bin` (accepted), `trailing.bin` (refused, one whole byte left) and
`padding.bin` (refused, the final byte's five unused bits set) pin the
logical bit count and the end verdict. `docs/SPEC.md` §4.3 states the same
wire as the field-type encodings — LSB-first bit order, low-32-first for
all wider-than-32 quantities, ranged integers as `value − min` in
`bits_required(min,max)` bits, finite-only floats as their IEEE-754 pattern
with `-0` and subnormals bit-exact, and the per-row classic twins — and is
the law the algorithm page defers to.

**The table wire.** `docs/SPEC-TABLES.md` §3 states the wire as neutral,
byte-oriented, little-endian, nothing aligned or padded, opening with the
form byte: variable form `1` (form byte + root body + id table), message
form `2` (a batch of bitpacked bodies under one announced vocabulary), and
fixed form `3` (a hash and a record of values under a layout). The fixed
form's algorithm is `docs/FIXED-FORM-ALGORITHM.md`: §1 the layout (the
pre-order walk of `Entry { id, kind, size, children }`, the closed kind set,
the seven rules), §2 the file and the framings (form byte, seven zero
reserved bytes, the layout hash, the layout length, then records of hash +
root body), §3 the record and the writer (declared storage image,
little-endian, a zeroed template and a straight line of live-extent stores,
the whole write contract per `docs/SPEC.md` §5.1), and §4 the reader — ONE
path over ONE plan, the identity plan baked as static data, the prefill of
unwritten ranges, the run, the scatter, and the bounds pass. Reads validate
everything in every build; nothing is clamped; a dead byte that is not zero
refuses the whole load as `wire_damaged`.

The two wires never borrow from each other (`docs/PACKET-WIRE-ALGORITHM.md`
§8; `docs/FIXED-FORM-ALGORITHM.md` §8 is the reverse — the fixed form takes
its shape from the packet codec).

## NAMES

**Generated files.** One `.goose` file per schema file, deterministic to the
byte (`docs/SPEC.md` §6.1): `Constants.schema` emits `Constants.goose`, the
`<Base>.goose` name being the schema file's base with the extension
replaced. Every emitted file opens with the standard generated-code banner —
`// Code generated by the schema compiler from <Base>.schema. DO NOT EDIT.`
followed by the one repository line — and the protocol id, so a generated
unit names its package and its protocol id and nothing else is invented.

**Packet entry points.** Per `type`, per `union`, per target, the public
packet codec is the serialize twin pair: `Write<T>(buffer, value)` and
`Read<T>(buffer, value)` (the "generated public `Read<T>`" of
`docs/PACKET-WIRE-ALGORITHM.md` §3). `Write<T>` writes the straight-line
wire order, flushes, and answers the byte count; `Read<T>` validates
everything, ends with the `END` check, and answers `true`/`false` with the
refusal latched. The `bits`-count form — a `Read<T>` that also reports the
logical bits consumed, for framing a second object — is `read_<name>_bits`,
named like its Elixir twin in `docs/SPEC.md` §6.1, and is claimed as a
generated name so a schema type may not collide with it.

**Table entry points.** The normative table is `docs/SPEC-TABLES.md`,
"ENTRY POINTS, PER LANGUAGE"; Goose's row spells `<Name><Op>` unit
functions, with `<Name>` the table's own name:

| form | entry points |
|---|---|
| fixed form | `<Name>FixedMeasure`, `<Name>FixedSave`, `<Name>FixedLoad` |
| message batch | `<Name>MeasureMessages`, `<Name>SaveMessages`, `<Name>LoadMessages` |
| variable wire | runtime save and load over `<Name>Descriptor` |
| text (JSON) | `<Name>ToJson`, `<Name>FromJson` |

A refusal answers `false` or `-1`, with the reason in the report the caller
passed, never only in the return; a refused read never answers a partly read
value. `<Name>FixedSave` refuses an off-contract value in every build
(`docs/FIXED-FORM-ALGORITHM.md` §3.1: the Go fixed writer refuses, and
Goose is the same every-build tier).

**Casing and shape.** Names are the schema's own, exported as written; the
entry-point table fixes the spelling and the refusal idiom, and the port
adds no second spelling.

## THE RUNTIME

The runtime is Goose, emitted beside the generated unit as its own
`runtime/` modules, and it is what makes the emitted codec correct and
deterministic. It does not re-walk the schema: it carries the primitives
the straight-line codec calls, and the plan the table reader runs.

The stream primitive is the `docs/PACKET-WIRE-ALGORITHM.md` §1 struct in
Goose types (`docs/lang/goose/goose_spec.md` §3): a `u8[]` buffer, a `u64`
scratch, `scratch_bits`, `bits_written`, and a `word_index`, with
`PUT_BITS`/`GET_BITS` over `[1,32]`, `PUT_VALUE`/`GET_VALUE` over `[1,64]`,
`PUT_GROUPS32`/`GET_GROUPS32` over `[1,128]` (low group first), `ALIGN`,
`PUT_BYTES`/`GET_BYTES`, and `FLUSH`. Arithmetic is done on unsigned types
so modular wrap is the definition and bit manipulation is exact
(`goose_spec.md` §6.2); bitwise operators are the language's `~ & | ^ <<
>>` with Rust precedence (`goose_spec.md` §6.1). The reader loads an
unconditional 64-bit window at byte granularity and masks it, the way §1.1
writes, so a read allocation is `n + 8` bytes and the slack is loaded and
never interpreted.

The table runtime carries the fixed-form plan (`docs/FIXED-FORM-ALGORITHM.md`
§4): the `Op` record, the identity plan baked as static data, the prefill
image, the run loop split into unguarded and guarded halves, the scatter
(`copy`/`count`/`text`/`ordinal`/`widen`/`widenf`/`const`/`present`), and
the bounds pass. It refuses by name — `out_of_range`, `count_over_bound`,
`length_over_bound`, `wire_damaged`, `layout_*`, `non_finite_float` — and
moves no counter for a dead byte. The codec never allocates; the plan's
storage is the caller's, declared by capacity.

Refusal in every build is the Goose tier (`docs/SPEC.md` §5.1): the runtime
returns `false` or `-1` and latches the reason in the report, and generated
code returns on the first failure without reaching later items
(`docs/PACKET-WIRE-ALGORITHM.md` §3). The runtime is ordinary Goose — a
`namespace schema;` file that imports only `std` and its own sibling runtime
modules (`goose_spec.md` §11.1), so a generated unit is self-contained and
loads nothing outside its own directory.

## THE SLOTS

The port is 36 pre-wired hyphenated slots, the conformance digest names in
`docs/briefs/SLOT-DIGESTS.md`. Each slot owns exactly four artifacts, in the
same shapes across all 36:

| artifact | path | what it is |
|---|---|---|
| generator | `internal/codegen/goose2/slot_<slot>.go` | the Go code that emits this slot's Goose surface |
| runtime | `internal/codegen/goose2/runtime/slot_<slot>.goose` | the Goose runtime module this slot's codec calls |
| test | `internal/codegen/goose2/slot_<slot>_test.go` | the Go test that proves the slot against its oracle |
| carries | `compiler/carries_goose2_<slot>.go` | the compiler carries registration admitting this slot's construct |

The `<slot>` is the hyphenated digest name. The 36 slots, in order:

1. `f01-fixed-form-core`
2. `f02-fixed-form-evolution`
3. `f03-block-form`
4. `f04-cook-form`
5. `f05-reflection-descriptors`
6. `f06-cards-table`
7. `p01-const-enum-flags`
8. `p02-int-bits`
9. `p03-ranged-int`
10. `p04-floats-compressed`
11. `p05-int128-fixed`
12. `p06-strings-bytes`
13. `p07-packet-arrays`
14. `p08-packet-structs-unions`
15. `t01-table-scalars`
16. `t02-table-floats`
17. `t03-table-int128-fixed`
18. `t04-table-strings-bytes`
19. `t05-table-blobs`
20. `t06-table-by-value-pointers`
21. `t07-table-fixed-counted-arrays`
22. `t08-table-unbounded-lists`
23. `t09-table-pointer-lists`
24. `t10-table-keyed-arrays`
25. `t11-table-maps`
26. `t12-table-optionals`
27. `t13-table-unions-table-arms`
28. `t14-table-unions-any-arm`
29. `t15-table-packet-types`
30. `t16-table-64bit-id-vocab`
31. `t17-table-defaults-renames`
32. `t18-table-widening-evolution`
33. `t19-table-retain-unknown`
34. `t20-table-message-form`
35. `t21-table-json-read`
36. `t22-table-json-write`

The `f` slots are the fixed-form core and its table constructs, the `p`
slots the packet primitives, the `t` slots the table wire and text forms.
Each carries its own negative control: a slot is wired only when its
refusal is watched fail — a validation nobody watched fail is a validation
nobody has (`docs/PACKET-WIRE-ALGORITHM.md` §6.7). A `t` slot that carries
a construct the compiler must refuse by name registers it through its
`carries_goose2_<slot>.go` file, so a unit using that construct is admitted
or refused exactly as the slot's claim states (`docs/SPEC-TABLES.md` §2.3,
§2.8, §2.11–§2.14).

## THE HARNESS

`goose2run` is the Go test helper that turns emitted sources into a running
Goose program. It takes the emitted `.goose` files and the `runtime/`
modules, writes them into a fresh `t.TempDir()`, and compiles and executes
them with the Goose v2026.2 toolchain found at
`$HOME/sdk/goose-v2026.2/goose` on `PATH` (`goose run <root>.goose`,
`docs/lang/goose/packages.md` §1), with a 60-second timeout. The harness
never shells out to a port of the wire itself: the oracle is the golden
`.bin`/`.bits` byte, and Goose is only the vehicle that runs the emitted
codec against it.

A slot's test is a Go test that invokes `goose2run` over the slot's corpus,
checks the emitted byte against the pinned golden, and checks the slot's
negative control refuses. The harness writes nothing outside the temp dir,
sets `GOOSE_PROGRESS=plain` so a non-terminal run logs plainly, and fails
the test on a nonzero exit or on output that does not match the slot's
expectation. The `.goose` sources are Goose v2026.2 — the version named by
the toolchain path — and the harness resolves the toolchain from `PATH`
alone, so a machine without the SDK skips the slot rather than faking a
pass.
