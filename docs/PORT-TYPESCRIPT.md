# The TypeScript port: the design

The request to support TypeScript as a standalone target starts this design.
This page is the TypeScript leg's design. Every layer of the leg is built to
it, and a layer that needs to depart from it changes this page first. The
layers, bottom up, and what secures each, are the roadmap work-set
`port/typescript` in `docs/roadmap.sexp`, one task per layer. This page is the
foundation card: the design is fixed here, and no TypeScript code in the tree
that does not follow it lands after it.

TypeScript is a **first-class `.ts` target**, not a dialect of the JavaScript
leg. The JavaScript leg (`internal/codegen/js`) emits `.js` and its `.d.ts`
declarations; the TypeScript leg (`internal/codegen/typescript`) emits `.ts`
that is its own source, compiled by the pinned `tsc` and executed natively by
the pinned Node. The two legs share the schema and the compiler walk and
nothing else: a TypeScript value is not a JavaScript value with annotations
bolted on, and the TypeScript codec is not a re-export of the JavaScript
codec.

The leg is built to the one-read contract from its first line, the contract
every leg is built to:

- **One read.** A read returns the whole value or refuses, with no partial
  value. The leg has no tolerant read.
- **The verdict is the cross-language contract.** An input is accepted, and
  its value written back is byte-identical to the canonical wire, or it is
  refused. Refusal reasons, counters and sizes are TypeScript's own
  diagnostics and are never compared across languages.
- **Writes are deterministic.** The binary and JSON writers produce one
  encoding per value.

## THE DECISIONS

| | decision | ruling |
|---|---|---|
| D1 | what runs | **Pure TypeScript, run natively by Node.** No native addon, no WASM, no third-party runtime dependency. The packet layer emits two code shapes for one type (straight-line code with locals bound, and a descriptor walk), measures them on the same byte-checked workload, and keeps whichever is faster |
| D2 | which Node and TypeScript | **Node 26** is the runtime: its native TypeScript execution runs the generated `.ts` and the `node --test` harness without a build step. **`tsc`** is the analyzer, run `--strict --noEmit`, the newest release pinned beside the Node it checks |
| D3 | the toolchain | **Node and `tsc` pinned into `dist/`**, none found on `PATH`, as the Lua and Squirrel legs build theirs. `$TS_TYPE_ROOTS` names the `typeRoots` the analyzer searches for ambient type packages when the caller sets it |
| D4 | the bit layer | **The packet wire itself, written and read directly** — the LSB-first bit stream of `docs/PACKET-WIRE-ALGORITHM.md` (§1) — over `Uint8Array`/`DataView`. There is no `serialize.ts` sibling: the packet wire has no framing a separate format standard would carry, and the table forms (§3, §3.4) are byte streams the runtime reads with its own cursor |
| D5 | packaging | **The runtime ships beside the generated code**, one module tree per unit, relative imports only, nothing to install. Publishing to npm is a separate, later decision |
| D6 | errors | **A read returns the value or throws `SchemaRefused`; a write throws `SchemaInvalidValue`.** Both extend `Error`, and both are thrown in **every build** — TypeScript has no debug-only assert, so the write contract is a refusal exactly as it is in Go, JavaScript, Elixir, Lua, Luau, Squirrel, MOO and Goose (SPEC §5.1) |
| D7 | the JSON reader | **A port of the engine's reader** (`internal/tabletext`), never `JSON.parse`. `JSON.parse` accepts `NaN` and `Infinity`, keeps the last duplicate key, and decodes lone-surrogate escapes, and none of the three can be caught from outside |
| D8 | the release | **TypeScript does not block v3.0.0.** It is held to the same bar as every leg, on its own schedule |

## THE TOOLCHAIN

Two executables under `dist/` (gitignored), none found on `PATH`. The
toolchain layer (`make/typescript-toolchain.mk`) holds the pins; the gates
over them are `make toolchain-typescript` (each pin resolves, or the gate
refuses by the leg's name and the pin's) and `make typescript-toolchain-check`
(each executable's own version is its pinned release, and no file of the leg
starts an executable from `PATH`), each with a negative control.

- **Node 26** runs the code. It is the release whose native TypeScript
  execution strips types from `.ts` and runs them directly, so there is no
  emit step between generation and execution: the generated `.ts` is the
  source, the tests, and the shipped artifact at once. `node --test` is the
  harness: it discovers and runs the generated `.ts` test files in one
  process per unit, and its assertions are the gate's. A Node that does not
  resolve fails the gate naming `make dist-typescript`; it never skips.
- **`tsc` checks the code.** The analyzer gate runs `tsc --strict --noEmit`
  over every generated tree and the runtime. `--strict` turns on the whole
  strict family (`strictNullChecks`, `noImplicitAny`,
  `exactOptionalPropertyTypes`, `noUncheckedIndexedAccess`, the lot), and a
  finding is a failure, never a warning. `--noEmit` keeps the gate a check
  and never a build: Node executes the source, and `tsc` only proves it.
- **`typeRoots` come from `$TS_TYPE_ROOTS`, when the caller sets it.** The
  generated code depends on no ambient type package: its types are the
  language's own (`Uint8Array`, `DataView`, `bigint`, `TextDecoder`) and the
  declarations it emits itself. When the caller's project declares ambient
  types (`@types/node`, an org's own), `$TS_TYPE_ROOTS` names the directories
  `tsc` searches, and the gate passes them through verbatim; unset, the search
  is empty and the generated code still checks, because nothing it emits
  names a package it did not declare.

Every Node the leg starts runs isolated: no `NODE_PATH`, no user `node_modules`
on the resolution path, and the test harness reads inputs from files beside
the program and writes answers as lowercase hex lines, as every leg's harness
does.

## THE VALUE & WIRE MODEL

The rule: **a TypeScript value is the schema value, exactly.** The storage is
JavaScript's own, mapped straight through, and a value of the wrong type or
outside its contract is refused on write, never coerced.

The one divergence from the JavaScript leg is the integer seam. A JavaScript
`number` is an IEEE double and holds every integer of 32 bits or fewer
exactly; everything wider needs `bigint`. So the leg has two integer storage
kinds and one rule:

- **`number`** holds `bool`, every integer of 32 bits or fewer (`int8` …
  `uint32`, ranged or bare), `bits(N)` with `N <= 32`, enums, flags masks of
  32 bits or fewer, and every float (`float32` and `float64` — a `float32`
  field holds the `number` that is exactly the float32 value).
- **`bigint`** holds the 64-bit integers (`int64`, `uint64`, bare or ranged),
  the 128-bit integers (`int128`, `uint128`), and the fixed-point kinds
  (`fixed(I,F)`, `ufixed(I,F)`) at every storage width, because the raw scaled
  integer the leg stores is a value a `number` cannot always hold exactly. A
  `bits(N)` with `N > 32`, a `flags` set wider than 32 bits, and a `timestamp`
  (an `int64`) store as `bigint` too.

### Packet types (SPEC §4)

| schema | TypeScript value | born as |
|---|---|---|
| `bool` | `boolean` | `false`, or the default |
| `int8` … `int32`, `uint8` … `uint32`, ranged or bare | `number` | `0`, or the default |
| `int64`, `uint64`, `timestamp` | `bigint` | `0n`, or the default |
| `int128`, `uint128` | `bigint` | `0n`, or the default |
| `bits(N)` | `number` for `N <= 32`, else `bigint` | `0` / `0n` |
| `fixed(I,F)`, `ufixed(I,F)` | `bigint`: the raw scaled integer | the default's raw value |
| `float32`, raw or compressed | `number` holding a value a float32 represents exactly | the default rounded to float32 |
| `float64` | `number` | `0`, or the default |
| an enum `E` | `number` | the default variant's number, else `0` |
| a `flags` set `F` | `number` for `W <= 32`, else `bigint`: the mask | `0`, or the default mask |
| `string(N)` | `string` | `""`, or the default |
| `bytes(N)` | `Uint8Array` | an empty `Uint8Array`, or the default |
| `[N]T` | `T[]` of exactly N | each element at its default |
| `[..N]T`, `[A..N]T` | `T[]`; its length is the count, in `[A, N]` | A elements at their defaults (SPEC §4.6) |
| a type `T` | an instance of the generated class `T` | `new T()` |
| a union `U` | an instance of `U`: `type`, the arm number, and one attribute per payload arm | `type = 0`, every payload arm built |
| `const` | a module constant, the schema expression in a trailing comment | — |
| `reserved`, `align` | no storage | — |
| `if` / `else` branches (§4.4) | both sides' fields are stored; a successful read sets the untaken side to its zero values, not its defaults (SPEC §5) | both at their defaults |

**Enums are plain numbers.** An enum is an object of `number` constants, one
per variant spelled as the schema spells it, from 1, beside `None = 0` and
`Max`, the spellings every leg uses (SPEC §4.2), with a name table. A read
refuses a value above `Max` (SPEC §4.2: no unnamed enum value exists), so a
plain `number` never holds one either. A flags set is an object of mask
constants with a name table, the same way.

**Classes.** Every type, table and union is a generated `class` whose fields
are declared properties. The constructor builds every field at its default
(SPEC §5), every nested value and union arm its own object, never one object
shared by two slots. Generated classes define value equality by the wire
(floats by their bits, so `-0.0` and `0.0` differ) and are not used as map
keys by value. The class is not the value's only spelling: a value is a plain
object of the class's shape, and the codec reads and writes that shape.

### Tables (SPEC-TABLES §2)

A table has the same value shape as a type; the rows below are what tables
add.

| schema | TypeScript value | born as |
|---|---|---|
| a table by value | an instance of its class | `new T()` |
| `*T` | an instance, or `undefined`/`null` | absent |
| `*bytes`, `*string` | a `Uint8Array` or `string`, or absent | absent |
| `?T` | the value, or absent | absent |
| `[]T`, text lists | `T[]` / `string[]` | `[]` |
| `[E]T` (§2.4) | the generated keyed-array class over a `T[]` of exactly `E.Max`, the element for variant k at index k − 1; its indexer refuses `None` and any key above `Max`, as §2.4 requires of every port | each element at its default |
| `map[K]V` | a `Map<K, V>`; the save writes it sorted by key | `new Map()` |
| a union with table arms | as a packet union | `type = 0` |

Each table class also carries its **descriptor**, the table as data
(SPEC-TABLES §8.1), as a module-level constant built once.

### The number model

- **Integers.** `number` below 2^32, `bigint` from 2^32 up. A write checks
  `typeof v === "number"` (or `"bigint"`) and the declared range, and throws
  `SchemaInvalidValue` naming the field when either fails. A `bigint` is never
  coerced to `number` and vice versa: the write of an `int64` refuses a
  `number` that happens to be integral, exactly as it refuses a wrong range.
- **Booleans.** A `bool` field takes `typeof v === "boolean"`; `0` and `1` are
  refused.
- **Floats.** A float field takes `typeof v === "number"`; a `bigint` is
  refused, as an integer where a float belongs is.
- **float32.** A float32 field holds the `number` that is exactly the float32
  value. A write first refuses a value that is not finite
  (`Number.isFinite`), then rounds it to float32 as Go's `float32(v)` does,
  with `Math.fround` (IEEE round to nearest, ties to even). No write refuses a
  double for having more precision than a float32: it rounds, as every leg's
  writer does.
- **Compressed float32.** The quantization (the float32 arithmetic of SPEC
  §4.3's step index, the two-rounding rule of `docs/PACKET-WIRE-ALGORITHM.md`
  §2.5 and §3.4) is carried by the runtime, with `Math.fround` as the
  force-round barrier so the product rounds to float32 before 0.5 is added and
  before `min` is added. Generated code never quantizes on its own.
- **Finite only.** A NaN or an infinity is refused on write as
  `SchemaInvalidValue`, and on read, by its raw bits, before any conversion,
  as `SchemaRefused` (`non_finite_float`). Negative zero and the subnormals
  ride bit for bit.
- **Bits.** A float's bits move through a `DataView` with an explicit
  little-endian flag at every call (`getFloat32(offset, true)`,
  `setBigInt64(offset, v, true)` and the rest), so no read or write consults
  the host's byte order.

### The wire

The packet wire is `docs/PACKET-WIRE-ALGORITHM.md`, implemented directly. The
write buffer is a `Uint8Array` sized to `MaxBytes` (a multiple of 8); the read
allocation extends **8 bytes past the data**, and the reader loads an
unconditional 64-bit window through the `DataView` at byte granularity, the
slack bytes loaded and never interpreted (§1). Bits are LSB-first, wider
values go low 32-bit group first (§1.4), and the read ends with the §6 `END`
check — trailing bytes and nonzero unused bits in the final byte refuse. The
port proves the whole packet surface against the §6 oracle, in the §6 order,
the paired runner's packet fixtures and `testdata/wire` goldens first.

The table wire is two forms, never mixed, exactly as a fixed and a variable
root each carries its own (SPEC-TABLES §3, §3.4):

- **Form 1, the variable wire** (SPEC-TABLES §3): full identities, canonical
  LEB128 for every length, count and index, first-use references into the id
  table, arm-kind framing, and flat node records for `*T`. The id table is
  bounded at **4096** entries (`kTableProbeBound`), and a value whose save
  would need more refuses. The load takes an optional **`LoadReport`** from
  the runtime, which receives the load's counters (`unknown`, `widened`,
  `retained`, `retain_lost`) on success only; a refused load leaves it as it
  was, and a packet read has no report.
- **Form 3, the fixed form** (`docs/FIXED-FORM-ALGORITHM.md`): the layout, its
  hash, and records of values at their declared width, read through one plan
  and refused by name (`previous_form`, `reserved_not_zero`,
  `layout_malformed`, `count_over_bound`, `out_of_range`, `wire_damaged`, and
  the rest). The lineage reads backward and never forward (§5), selected by
  hash and never by parsing a stranger's layout.

### Text and bytes

- **Text** is `string`, UTF-8 on the wire, encoded and decoded strictly. A
  read decodes through `new TextDecoder("utf-8", { fatal: true })`: a malformed
  sequence — overlong forms, surrogates encoded in UTF-8, code points above
  `10FFFF`, truncated sequences, bare continuations, `0xFE`/`0xFF` — makes the
  decoder throw, and the codec turns that into `SchemaRefused` (`invalid_utf8`).
  A write encodes through `TextEncoder`, but first checks the string for a
  **lone surrogate**: a JavaScript string holds UTF-16 code units, and
  `TextEncoder` silently replaces an unpaired surrogate with U+FFFD rather
  than refuse it, so the writer walks the code units and throws
  `SchemaInvalidValue` naming the field when it finds one that is not half of
  a valid pair. A packet `string(N)` refuses an embedded NUL, and its bound is
  N bytes of UTF-8, not N code units.
- **Bytes.** A read returns a fresh `Uint8Array` the caller owns, never a
  `subarray` view that pins the input buffer. A write accepts a `Uint8Array`
  (a `DataView` or an `ArrayBuffer` is refused rather than reinterpreted), so
  text is never silently read as bytes.

## ERRORS

```
const p = Snapshot.read(data);   // a packet: the value, or throws SchemaRefused
const out = p.write();           // the bytes, or throws SchemaInvalidValue
const v = Player.load(data);     // a table: the value, or throws SchemaRefused
const saved = v.save();          // the bytes, or throws SchemaInvalidValue
```

- A read takes a `Uint8Array` and reads all of it: a packet read ends with the
  §6 `END` check, so trailing bytes and a set padding bit refuse, and a table
  load refuses input past the record as its form defines.
- `SchemaRefused` and `SchemaInvalidValue` both extend `Error`, so code that
  catches `Error` catches both. Each unit's runtime defines its own pair,
  re-exported from the unit's module; a caller handling several units catches
  `Error`.
- `SchemaRefused.reason` is the refusal's name (`past_end`,
  `non_finite_float`, `invalid_utf8`, ...), a diagnostic. It is never compared
  across languages; only the verdict is.
- A refusal carries no value and does not touch the caller's objects. A read
  builds a new value and returns it only when the whole input has been read.
- A writer validates the whole value before it writes a byte.
  `SchemaInvalidValue` names the field path and the rule.

Throwing on the success path costs the leg nothing: the happy path returns,
and the thrown error is the refusal, so the try/catch boundary is at the
caller and not in the generated hot loop.

## THE RUNTIME LAYOUT

`schema generate --lang typescript --out <dir> <unit>` writes one module tree
per unit, named for the unit's package. `--lang ts` is the same target.

```
<dir>/<package>.ts        re-exports the unit's types, SchemaRefused and SchemaInvalidValue
<dir>/<Base>.ts           one module per schema file
<dir>/_schema.ts          the runtime: the errors, the bit stream, the table runtime
```

- **Relative imports only.** A module reaches its siblings and the runtime as
  `import { Wire } from "./Wire.ts"` and `import { ... } from "./_schema.ts"`,
  so the unit works wherever the caller puts it, and two generated units never
  share or shadow each other's runtime.
- **`SchemaRefused` per unit.** Each unit's runtime defines its own
  `SchemaRefused` and `SchemaInvalidValue`, reached as
  `<Package>.SchemaRefused` and `<Package>.SchemaInvalidValue`. The runtime is
  not a top-level package: that name could belong to an installed library. A
  caller handling several units catches `Error`.
- **Module names.** A schema file's base name is its module name, so it must
  be a valid TypeScript identifier and no reserved word. Two files whose names
  differ only in case are refused, because macOS and Windows fold case. A
  file named for the runtime (`_schema`) is refused.

| file | what it is |
|---|---|
| `compiler/target_typescript.go` | the built-in target behind the `schema_leg_typescript` build tag until the packet surface has claims; the shared refusal chain, then the emitters |
| `compiler/carries_typescript.go` | the carried constructs, registered once from `typescriptCarried`; a later layer adds `var _ = carryTypeScript(<construct>)` in its own file |
| `internal/codegen/typescript` | the type surface's emitter (`Generate`), the identifier rules (`CheckNames`) and, from the packet layer, its codec |
| `internal/codegen/typescript/runtime/` | the runtime, embedded and emitted verbatim: the errors, the bit stream, and, from the table layer, the table runtime |
| `internal/codegen/typescript/tsrun` | the test helper (THE HARNESS) |
| `internal/codegen/typescripttable` | the table surface's emitter and codec, from the table layers |
| `internal/tablenames/typescript.go` | the table runtime's claimed names, from the table layers |
| `make/typescript-toolchain.mk`, `make/typescript.mk`, `make/typescript-*.mk` | the pin, the leg, and one fragment per gate |
| `test/conformance/typescript/` | the conformance driver and `ci.json` |

## THE 36 PRE-WIRED SLOTS

The leg lands one **slot** at a time. Each slot is the unit of work that
carries a construct from "refused by name" to "carried and proved against the
oracle", and each is pre-wired as three files named for the slot:

- `slot_<slot>.go` — the Go carrier: what the compiler registers as carried,
  and the emitter's claim, with the shared refusal still in force for every
  construct the slot does not carry;
- `runtime/slot_<slot>.ts` — the runtime codec, emitted verbatim into the
  unit's `_schema.ts` (or imported by it), the TypeScript that reads and
  writes the construct;
- `slot_<slot>_test.go` — the gate: the golden and the negative control, each
  proving the slot carries its construct and refuses the neighbour it does
  not.

The slot name is hyphenated: a two-letter tier, a zero-padded index, and the
constructs it carries. `p` is the packet wire, `t` the table wire (form 1),
and `f` the fixed form (form 3) and its accelerators. The 36 are:

**Packet (`p01`–`p08`):** the hardcoded wire of `docs/PACKET-WIRE-ALGORITHM.md`,
proved against the §6 oracle, C++ the reference writer.

| slot | carries |
|---|---|
| `p01-const-enum-flags` | `const`, enums (the wire range `[0, Max]`), and `flags` masks, with their name tables |
| `p02-int-bits` | the bare integers `int8`…`uint64` and `bits(N)` at every width, the `number`/`bigint` seam |
| `p03-ranged-int` | ranged integers, `min != max` and the zero-bit degenerate `min == max` |
| `p04-floats-compressed` | `float32`, `float64`, and the compressed `float32`, the two-rounding rule and the finite-only refusal |
| `p05-int128-fixed` | `int128`, `uint128`, `fixed(I,F)` and `ufixed(I,F)`, low 32-bit group first |
| `p06-strings-bytes` | `string(N)` and `bytes(N)`: length, align, payload; strict UTF-8, interior null, the bound in bytes |
| `p07-packet-arrays` | fixed `[N]T` and counted `[..N]T` / `[Min..N]T`, the count as a ranged integer, the tail rule |
| `p08-packet-structs-unions` | nested types, and unions: the tag, the selected arm, `None`, the void arm, the zero of the untaken side |

**Table (`t01`–`t22`):** the variable wire of SPEC-TABLES §3 and its text
form (§16), in the order the constructs layer, each on the canonical-LEB128 id
table bounded at 4096.

| slot | carries |
|---|---|
| `t01-table-scalars` | the base scalar kinds in a table field: bool, the integers, bits, enums, flags |
| `t02-table-floats` | `float32`, `float64`, compressed floats in table fields |
| `t03-table-int128-fixed` | `int128`, `uint128`, `fixed` and `ufixed` in table fields |
| `t04-table-strings-bytes` | `string(N)` and `bytes(N)` table fields |
| `t05-table-blobs` | `*bytes` and `*string`, the byte and string blobs |
| `t06-table-by-value-pointers` | a table by value, and `*T` pointers with their flat node table |
| `t07-table-fixed-counted-arrays` | `[N]T` and `[..N]T` / `[Min..N]T` table fields |
| `t08-table-unbounded-lists` | `[]T` unbounded arrays |
| `t09-table-pointer-lists` | `[]*T` and `[N]*T` pointer arrays |
| `t10-table-keyed-arrays` | `[E]T` enum-keyed arrays, indexed by key and refused at both ends |
| `t11-table-maps` | `map[K]V`, saved sorted by key |
| `t12-table-optionals` | `?T` over the base kinds, presence riding whole |
| `t13-table-unions-table-arms` | a union whose arms are table kinds |
| `t14-table-unions-any-arm` | a union whose arms may be packet types, and arrays of such unions |
| `t15-table-packet-types` | a packet `type` carried by value in a table field, element, map value or union arm |
| `t16-table-64bit-id-vocab` | the 64-bit id table and its vocabulary, first-use references, the 4096 bound |
| `t17-table-defaults-renames` | declared defaults and `was =` renames, the wire id unchanged |
| `t18-table-widening-evolution` | the widening ladder, one `widened` counter per site, never per element |
| `t19-table-retain-unknown` | retain-unknown, the opt-in that keeps what this build cannot name |
| `t20-table-message-form` | form 2, the message batch: the announcement, the vocabulary, the bitpacked bodies |
| `t21-table-json-read` | the JSON reader, a port of `internal/tabletext`, never `JSON.parse` |
| `t22-table-json-write` | the JSON writer, one encoding per value |

**Fixed (`f01`–`f06`):** the fixed form of `docs/FIXED-FORM-ALGORITHM.md` and
the accelerators beside it.

| slot | carries |
|---|---|
| `f01-fixed-form-core` | form 3: the layout, the hash, the record of values, the write template, the plan-driven read, the refusal names |
| `f02-fixed-form-evolution` | the lineage and the backward-only read: select by hash, never parse a stranger's layout |
| `f03-block-form` | the block form (SPEC-TABLES §19), the read half through a `DataView` at generated offsets |
| `f04-cook-form` | the cooked form (SPEC-TABLES §7), the read and write halves |
| `f05-reflection-descriptors` | the reflection surface: the descriptors (SPEC-TABLES §8.1), the type view and the unit registry |
| `f06-cards-table` | the cards corpus table, the deck that exercises every slot the leg carries |

Each slot is secured before the one above it starts: its gate green, its
negative control red when the rule it guards is broken. The order is the
order above: packet first (the wire the table forms stand beside), then the
variable table from scalars out to the text form, then the fixed form and its
accelerators.

## IDENTIFIERS

Fields keep the schema's spelling (`max_players`), and types, tables and
unions keep theirs (`PlayerState`). Nothing is mangled: SPEC §4.6's
target-name safety has every port refuse a reserved word, never escape it, so
**TypeScript joins the checker's one reserved-word table**
(`internal/check`, `reservedLanguages`) with a row of its own: the keywords and
literals a generated `.ts` binding cannot take, and the type keywords
TypeScript reserves on top of JavaScript's (`type`, `interface`, `namespace`,
`declare`, `abstract`, `module`, `keyof`, `infer`, `is`, `asserts`,
`readonly`, `override`, `satisfies`, `unique`, `global`), plus the predefined
type names a declaration that becomes a class or type cannot shadow (`any`,
`unknown`, `never`, `number`, `bigint`, `string`, `boolean`, `object`,
`symbol`, `void`).

The row refuses those names in every unit, whatever the target, as the other
rows do, and nothing is escaped. Then, by rule, in the TypeScript target:

- **A declaration named like a TypeScript predefined type** is refused by
  name where the generated code binds that name as a class or a type (a
  type, table, union or enum); a `const` is a value only, and flags bind no
  name of their own, so both keep the name.
- **A field named for a generated member** (`read`, `write`, `load`, `save`,
  `descriptor`, `constructor`, `prototype`) is refused by name. The emitter
  holds the list; the table layers claim their runtime's names in
  `internal/tablenames/typescript.go`, as every backend does.
- **Generated helpers** are named with the `_s_` prefix, and the TypeScript
  target refuses a schema name that starts with it, so no schema name
  collides with a helper.

## THE HARNESS

Tests generate into `t.TempDir()`, run the pinned Node there, and read answers
from stdout. **Inputs go in as files beside the program; answers come out as
lowercase hex lines.**

- **`tsrun.Run(t, dir, main, inputs)`** writes each input as `dir/<name>`,
  runs `$NODE --test` (or `$NODE <main>` for a probe) with `dir` as the
  working directory and a clean module resolution environment, and returns
  stdout. The probe `main` imports the generated unit by relative path; the
  one path the test chose, and nothing from the environment. A Node that does
  not resolve fails the test naming `make dist-typescript`; it never skips.
- **No real time, no sockets, no network, no outside service** in a unit
  test. Anything timed (the bench, a soak) is a functional test.
- Every test calls `t.Parallel()`.
- **The conformance driver** runs one Node per surface:
  `test/conformance/typescript/main.ts` reads the manifest and its files and
  writes one answer file per case.
- **The analyzer gate** runs `tsc --strict --noEmit` over every generated tree
  and the runtime, with `typeRoots` from `$TS_TYPE_ROOTS` when set. A finding
  is a failure.

## THE CARD MAP

| layer | what | roadmap task |
|---|---|---|
| T0 | this page, and no TypeScript code in the tree that does not follow it | `port/typescript/t0-design` |
| T1 | the pinned Node and `tsc`, `toolchain-typescript` and its control | `port/typescript/t1-toolchain` |
| T2 | the skeleton: the target behind its tag, the emitter package, the register and roadmap columns | `port/typescript/t2-skeleton` |
| T3 | the packet wire against the C++ goldens; the build tag dropped | `port/typescript/t3-packet` |
| T4 | fixed tables, form 3 | `port/typescript/t4-fixed` |
| T5 | variable tables: the one read | `port/typescript/t5-variable` |
| T6 | the message form and retain-unknown | `port/typescript/t6-message-retain` |
| T7 | JSON, the hand-editable text and base64 | `port/typescript/t7-text` |
| T8 | block and cook accelerators, the unit view, descriptors | `port/typescript/t8-accel` |
| T9 | the conformance driver, every surface | `port/typescript/t9-conformance` |
| T10 | the wire-fuzz differential | `port/typescript/t10-wirefuzz` |
| T11 | the hostile corpus runner and resource bounds | `port/typescript/t11-hostile` |
| T12 | the 36 slots, one at a time, in the order above | `port/typescript/t12-slots` |
| T13 | the strict analyzer gate and every negative control | `port/typescript/t13-lint-controls` |
| T14 | CI, nightly fuzz, readiness, bench legs, release tier | `port/typescript/t14-ci` |
| T15 | USAGE fragments, per-language prose, the register complete | `port/typescript/t15-docs` |

Each layer is secured before the one above it starts: its gates green, each
with a negative control that goes red when the rule it guards is broken.

## THE REGISTER

The `typescript` column of [PORTING.md](PORTING.md) marks a technique where
the leg carries it, naming the tests and targets that prove it; the citation
citing the language list and the `port/typescript` layer that carries it; or
the platform's reason. Two are decided by the language and stated here:

- **M2 and M3**: a JavaScript `number` is an IEEE double, so a 64-bit or
  128-bit integer cannot stay unboxed in it — the `bigint` seam is the leg's
  answer, and `bigint` is a heap value, so there is no unboxed form to keep.
- **M4**: TypeScript has no inlining directive; M4b, the self-contained codec,
  is the shape, and Node's JIT may inline at run time but the source states no
  directive the leg can carry.
- **M21**: retired by the finite-only rule, as for every leg: the float32
  conversion only ever sees a finite value, and `Math.fround` converts every
  finite float32 exactly.

A cell becomes marked carried when the layer that carries it lands with its
proof.
