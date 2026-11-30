# The js2 port

**This page is the specification of the `js2` codegen target.** It states what the target
generates and how it is proved, so the leg can be written clean-room against the standard
pages alone. It names no implementation of the `javascript` target and reads none: every
decision below is derived from `docs/SPEC.md`, `docs/SPEC-TABLES.md`,
`docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`, and the wire is proved
against the corpus those pages name. Where any two standard pages disagree, `SPEC.md` and
`SPEC-TABLES.md` are the law and this page is the bug.

## THE OVERVIEW

`js2` is the second JavaScript leg: a clean-room target that emits **plain ES2024
JavaScript as ES modules (`.mjs`), with zero TypeScript**. There is no `.ts`, no `.d.ts`,
and no build step between the compiler and the runtime: the emitted text is the program
Node runs. The target is registered from its own init under the build tag
`//go:build schema_leg_js2`, package `internal/codegen/js2`, exactly as the other
discovered-registry legs are scaffolded, and it is reached with
`go build -tags schema_leg_js2` / `schema generate --lang js2`. The tag keeps the target
out of the builtins until the packet surface has claims in `compiler/*_test.go`; it is
dropped when the port joins the builtins.

The leg is one target with three surfaces, and the three are the three wires
`SPEC-TABLES.md` §3 names — never one wire read as another:

- **the packet wire** — the bitpacked type wire, `PACKET-WIRE-ALGORITHM.md` whole, one
  ES module per schema file emitting `Write`/`Read` free functions;
- **the fixed table** — form byte `3`, the layout, the record and the one-path reader,
  `FIXED-FORM-ALGORITHM.md` §1–§4;
- **the variable table** — form byte `1`, the id table, the read report and the
  evolution verdicts, `SPEC-TABLES.md` §3.

The three are decomposed into **36 slots** (§THE SLOTS), each a self-contained unit of
generation, runtime and test, laid down as four files per slot so the work is
independently checkable and independently refutable. A slot is written, its fixture runs
under `node` through the harness (§THE HARNESS), and only then is the next one started;
the carrier registry (§THE SLOTS) is what the compiler refuses a unit by.

## THE WIRE CONTRACT

The contract is stated once in the standard pages and inherited whole. This section lists
the sources and the few shape decisions the leg makes; it invents no wire.

**The packet wire** is `PACKET-WIRE-ALGORITHM.md` §1 (the stream, LSB-first into a
little-endian scratch, `PUT_BITS`/`GET_BITS` of width `[1,32]`, `ALIGN`, `BYTES`, and the
low-32-first rule for every quantity wider than 32) and is proved against
`PACKET-WIRE-ALGORITHM.md` §6 (the oracle fixtures, in that order). The field encodings
are `SPEC.md` §4.3's table, each row named by its classic serialize twin; a packet carries
no form byte, no layout, no hash, no kind byte, no terminator and no trailer, and the
verdict of the end-of-packet conformance battery is
`testdata/wire/packet-end/README.md`: a value that fills exactly its three bits is
accepted, one whole byte left over is refused, and a final byte whose unused bits are set
is refused. The reader holds the padding-zero rule and the exhaustion rule in every build.

**The table wire** is `SPEC-TABLES.md` §3: the form byte read first, the header
`form | 7 zero bytes | hash(8, LE) | body` for the forms that carry a hash, the
byte-oriented little-endian neutral wire for the variable form (form byte `1`: body, then
id table), the message form (form byte `2`), and the fixed form (form byte `3`). The
leg refuses every other form by name and never reads one form as another.

**The fixed form** is `FIXED-FORM-ALGORITHM.md` §1–§4: the pre-order layout and the closed
kind set (§1), the form byte and framings (§2), the record as declared storage image in
declared order (§3), and the one reader path — the plan, the prefill, the run, the scatter
and the bounds pass (§4). The identity plan for the build's own hash is baked; a stranger's
layout is looked up by hash and never parsed on the load path.

**Shape is the leg's own; the contract is not.** The packet page's §8 states the split
exactly: bulk byte moves at a statically proved byte boundary, folded scalar packs, and
how a union is laid out in memory are shape; every bit, byte, refusal, zero-bit degenerate
and two-rounding compressed float is contract. The fixed page's §7 is the same rule on its
wire. The leg may therefore choose the JS-idiomatic shape (a `DataView` over a
`Uint8Array`, `BigInt` for widths above 32, a plain object for storage) and must not drift
one byte of the contract; the oracle decides.

## NAMES

**Generated filenames are deterministic to the byte** (`SPEC.md` §6.1): one ES module per
schema file, named `<Base>.mjs` — `Constants.schema` emits `Constants.mjs`. The module
declares the package and the unit's `ProtocolId`, and every name below is exported from it.
The same determinism holds across runs: identical unit, identical bytes.

**Public packet entrypoints.** Per `type` and per `union`, the generated module exports the
family's free functions, target-first:

- `Write<Name>(stream, value)` — straight-line write in declared order, returns the bytes
  written after `FLUSH`;
- `Read<Name>(stream, value)` — straight-line read with full validation, in the JS error
  idiom: `false` on a generated validation refusal (latching nothing), with the stream's
  own `error` latched for a stream failure, so callers tell the two channels apart
  (`SPEC.md` §6.3);
- `MaxBytes` and `ProtocolId` — the buffer bound (rounded to the 8-byte write-buffer
  granularity) and the unit constant.

**Public table entrypoints.** Per `fixed table` and per `table`, the module exports the
encode and decode pairs for its form:

- fixed: `<Name>FixedSave` / `<Name>FixedLoad` — form `3` out, and the one-path read with
  the bounds pass, a nonzero dead byte refusing `wire_damaged`;
- variable: `<Name>Save` / `<Name>Load` — form `1` out, and the read that returns the
  `SPEC-TABLES.md` §4 verdict with the evolution counters, plus the `ReadStrict` / retain
  forms the surface names.

**Storage names** follow the JS mapping `SPEC.md` §6.1: schema `object_id` is the member
`objectId`, its companions `textLength` and `itemsCount`, a union's tag `type` — the
first-letter-lowered PascalCase mapping, without initialisms. Two fields that collide
under that mapping are refused by the checker, which claims the JS-specific bindings
(Object.prototype members and the module-scope bindings every generated module declares).

**The runtime's names are the leg's own** and live in one module per slot under
`runtime/` (§THE RUNTIME); the generated modules import only those runtime modules, emitted
beside them, so a unit stands alone with nothing resolved outside its directory.

## THE RUNTIME

The runtime is emitted as plain ES2024 `.mjs` beside the generated modules, one module per
slot (`runtime/slot_<slot>.mjs`), and the generated code imports only those modules. It is
zero-TypeScript and dependency-free: no `serialize.js`, no vendored library, no package
manifest — the runtime is this leg's own translation of the stream primitives the standard
pages state.

The runtime's seams are the language's own:

- **the bit stream** over a caller-owned `DataView`/`Uint8Array`: the write buffer is a
  multiple of 8 bytes, the read allocation extends at least 8 bytes past the packet, and
  the primitive width is `[1,32]` with wider values split low-32-first; `PUT_BITS`,
  `GET_BITS`, `ALIGN` and the byte path are `PACKET-WIRE-ALGORITHM.md` §1 verbatim, the
  `GET_BITS` mask and the exhaustion check in every build;
- **the value domain seam** `SPEC.md` §6.1 names: `Number` for wire widths of 32 bits or
  fewer, `BigInt` for 64 and 128 — a bare float is the finite IEEE-754 bit pattern through
  the ordinary JS number, and a NaN or an infinity is refused `non_finite_float` on read
  before the field lands, the rule every packet target enforces;
- **the text and bytes checks**: interior 0x00 in used `string(N)` bytes, then UTF-8
  validity over the used bytes only (overlongs, surrogates, `> 10FFFF`, `0xFE`/`0xFF`);
  `bytes(N)` gets neither;
- **the table framing**: the form byte, the header, the id table, and the read report;
- **the fixed-form machinery**: the layout walk, the layout hash, the identity plan baked
  as static data, and the plan's run/scatter/bounds loop.

The runtime never allocates per value on the packet path and never on the fixed path
without a union; the caller owns every buffer, and a plan that does not fit its declared
capacity is `plan_too_large`.

## THE SLOTS

The target is decomposed into **36 pre-wired hyphenated slots**. Each slot is one named
unit of the standard — a construct or a group of constructs — with a spec source, a
corpus, the refusals it owes, and a negative control; the shared list is
`docs/briefs/SLOT-DIGESTS.md`, one digest per slot, rendered into every language's briefs.
Each slot is laid down as **four files**, so a slot is generated, runtime-backed, carried
and proved in four places that never touch the other slots' bytes:

- `slot_<slot>.go` — the emitter: walks `ir.Unit` for that slot's constructs and emits the
  generated `.mjs` for them;
- `runtime/slot_<slot>.mjs` — the runtime the emitted code imports for that slot's
  primitives;
- `slot_<slot>_test.go` — the Go test that generates a minimal unit, emits it, and runs it
  under `node` through the harness, asserting the corpus verdict and the negative control;
- `compiler/carries_js2_<slot>.go` — the `registerCarried` call that adds the slot's
  carried construct to the target's registration, so the compiler refuses a unit whose
  constructs the leg does not carry.

The slots, in the digest's order, are the six fixed-form slots (`f01-fixed-form-core`
through `f06-cards-table`), the eight packet slots (`p01-const-enum-flags` through
`p08-packet-structs-unions`), and the twenty-two table slots (`t01-table-scalars` through
`t22-table-json-write`):

```
f01-fixed-form-core        p01-const-enum-flags       t01-table-scalars
f02-fixed-form-evolution   p02-int-bits               t02-table-floats
f03-block-form             p03-ranged-int             t03-table-int128-fixed
f04-cook-form              p04-floats-compressed      t04-table-strings-bytes
f05-reflection-descriptors p05-int128-fixed           t05-table-blobs
f06-cards-table            p06-strings-bytes          t06-table-by-value-pointers
                           p07-packet-arrays          t07-table-fixed-counted-arrays
                           p08-packet-structs-unions  t08-table-unbounded-lists
                                                      t09-table-pointer-lists
                                                      t10-table-keyed-arrays
                                                      t11-table-maps
                                                      t12-table-optionals
                                                      t13-table-unions-table-arms
                                                      t14-table-unions-any-arm
                                                      t15-table-packet-types
                                                      t16-table-64bit-id-vocab
                                                      t17-table-defaults-renames
                                                      t18-table-widening-evolution
                                                      t19-table-retain-unknown
                                                      t20-table-message-form
                                                      t21-table-json-read
                                                      t22-table-json-write
```

A slot names its dependencies (`f02` needs `f01`; `f06` needs the fixed core and the
table scalar, pointer, array and packet-typed slots), and a slot is claimed only when its
fixture runs green and its negative control is seen to fail. A slot that has no generated
claim yet answers ABSENT; it is never silently skipped.

## THE HARNESS

`js2run` is the slot's proof harness: a Go helper in the js2 test files that takes the
generated `.mjs` module set and the runtime, writes them into `t.TempDir()`, and executes
them with **`node` (Node v26)** inside that directory, so the unit stands alone and
resolves nothing outside it. The harness:

- writes the emitted modules and the runtime into a fresh `t.TempDir()` — one directory
  per run, never the repository, never a shared path;
- runs `node` on a small driver module that imports the generated unit, performs the
  slot's operation, and prints the verdict;
- enforces a **60-second timeout**, a nonzero exit code or a timeout being a red run;
- captures stdout and stderr, and the test asserts the exit code and the printed verdict
  against the corpus expectation — the accepted byte, the refused byte, or the
  byte-for-byte round trip the slot's digest states.

The harness executes plain ES2024 JavaScript and nothing else: there is no TypeScript to
compile, no transpiler to run, and no build step between emission and execution — the
emitted `.mjs` text is what `node` parses, and a module that does not parse is a failure
the harness reports verbatim. The negative control each slot owes is run through the same
harness on a corrupted copy of the corpus file in `t.TempDir()`, and it must refuse; a
negative control nobody has watched fail is a validation nobody has.
