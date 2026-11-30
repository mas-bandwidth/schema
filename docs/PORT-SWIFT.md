# The Swift port: the design

This page is the Swift leg's design. Every layer of the leg is built to it,
and a layer that needs to depart from it changes this page first. The leg is
the Swift 6.4.2 port: `compiler/target_swift.go` (behind the `schema_leg_swift`
build tag), `internal/codegen/swift` (the type surface), `internal/codegen/swifttable`
(the table surface), `internal/codegen/swift/swiftrun` (the harness helper),
`make/swift.mk` and `test/conformance/swift/` (the conformance leg). The
compiler is the source of truth; the generated Swift carries the wire, never
a second front end.

The leg is built to the one-read contract from its first line:

- **One read.** A read returns the whole value or refuses, with no partial
  value. The leg has no tolerant read.
- **The verdict is the cross-language contract.** An input is accepted, and
  its value written back is byte-identical to the canonical wire, or it is
  refused. Refusal reasons, counters and sizes are Swift's own diagnostics and
  are never compared across languages.
- **Writes are deterministic.** The binary and JSON writers produce one
  encoding per value.

## THE DECISIONS

| | decision | ruling |
|---|---|---|
| D1 | what runs | **Apple Swift 6.4.2, the standard library only.** No third-party package, no Swift Package Manager dependency beyond the toolchain's own standard library, and the core runtime does not import Foundation |
| D2 | which Swift | **One pin: Apple Swift 6.4.2**, compiled in Swift 6 language mode (`-swift-version 6`), generated code and runtime using nothing newer than what 6.4.2 ships |
| D3 | the toolchain | **The swift.org toolchain, pinned by checksum, staged into `dist/`**, run as `swift test` in a temporary directory; no toolchain is found on `PATH` |
| D4 | the bit layer | **The runtime's own bit cursor**, implemented from [PACKET-WIRE-ALGORITHM.md](PACKET-WIRE-ALGORITHM.md), not a serialize-family sibling and not Foundation's `Data`/`JSONSerialization` |
| D5 | packaging | **The runtime ships beside the generated code**, one Swift Package Manager package per unit, nothing to publish, nothing to install |
| D6 | errors | **A read returns the value or throws `SchemaRefused`; a write throws `SchemaInvalidValue`**, both in every build, and a refusal carries no partial value |
| D7 | text storage | **Wire strings are validated UTF-8 bytes, never `String`.** Swift's `String` cannot hold a lone surrogate, so text is `[UInt8]` end to end, validated under Unicode Table 3-7 (SPEC.md §4.7) |
| D8 | the release | **Swift does not block v3.0.0.** It is held to the same bar as every leg, on its own schedule |

## THE PIN AND THE TOOLCHAIN

One toolchain, under `dist/` (gitignored), never found on `PATH`.
`make dist-swift` stages it; `make/swift-toolchain.mk` holds the pin. The pin
is the Apple Swift 6.4.2 toolchain (the swift.org release for the host
platform), checksum-checked before anything is unpacked, and any other
checksum is refused by name. A bench's SDK already carries the pin; `make
dist-swift` stages a pin from there with no download when the toolchain
reports exactly that release, and unpacks from the release archive only when
it does not.

- **Swift 6 language mode.** Generated code and the runtime compile with
  `-swift-version 6`, so the leg promises the Swift 6 language: strict
  concurrency, `any`-qualified existential types where the runtime holds one,
  and no reliance on a later language feature.
- **`swift test` in a scratch directory.** Every unit test generates into
  `t.TempDir()`, writes a `Package.swift` beside the generated sources, and
  runs `swift test` there with `dir` as the working directory. There is no
  network, no socket and no outside service in a unit test; `swift test`
  resolves only the toolchain's own standard library, which satisfies D1.
- **Zero third-party packages.** The generated `Package.swift` declares no
  dependency. The core runtime imports nothing but the Swift standard library:
  integers, arrays, `UnsafeRawBufferPointer` for byte movement, and its own
  UTF-8 validator. `Foundation` is not imported by the core runtime, so a
  value that is not finite, a lone surrogate, or an overlong UTF-8 form is
  refused by the runtime's own checks, never by a Foundation convenience that
  would coerce it.
- **Native `Int128`/`UInt128`.** Swift's standard library ships fixed-width
  `Int128` and `UInt128`, so the 128-bit kinds need no lanes and no wrapping
  helpers: an `int128` is an `Int128` in [-2^127, 2^127), a `uint128` a
  `UInt128` in [0, 2^128). The range check on write is what holds a value to
  its width, and the 128-bit wire groups split and join by `&*`/`&<<` on the
  unsigned type (THE NUMBER MODEL).

The gates over the pin are `make toolchain-swift` (the pin resolves, or the
gate refuses by the leg's name and the pin's), `make swift-toolchain-check`
(the toolchain's own `swift --version` is the pinned release, and no file of
the leg starts a toolchain from `PATH`), and the controls of both.

## IDENTIFIERS

Fields keep the schema's spelling (`max_players`), and types, tables and
unions keep theirs (`PlayerState`). Swift escapes a reserved word with
backticks rather than refusing it, so **the Swift target adds no row to
`internal/check`'s `reservedLanguages`, and the global language counts the
checker and `internal/languages` hold — seventeen languages and eighteen
targets — are unchanged.** The one place a Swift name is decided is
`internal/codegen/swift/names.go`, which maps a schema identifier to its Swift
spelling:

- **A Swift keyword is backtick-escaped.** Swift lets any keyword be spelled
  as an identifier between backticks, and the backticks are not part of the
  name — `` `class` `` and `class` are the same identifier in the two
  positions where each is legal. A field, type, union, enum, flags set,
  variant or arm named for a Swift keyword is emitted with backticks, so
  nothing is refused for being a keyword and nothing is renamed at the source.
- **A deterministic suffix where backticks do not help.** A small closed set
  has no escaped form in Swift (`self`, `Self`, `Type`, and the member names
  the generated classes define: `read`, `write`, `load`, `save`, `descriptor`,
  `toJson`, and the union tag member), and a declaration named for a standard
  library type the generated file names unqualified (`Int`, `UInt`, `String`,
  `Bool`, `Array`, `Dictionary`, and the other fixed-width integer names)
  would shadow it. These take a deterministic suffix — the schema name plus
  `_` — applied by `names.go`, never a fresh name and never a source rename.
- **The generated-helper prefix.** Generated helpers carry the `_s_` prefix,
  and the Swift target refuses a schema name that starts with it, so no
  schema name collides with a helper.
- **`None` and `Max`.** An enum's zero is `None` and its top is `Max`, the
  spellings every leg uses (SPEC.md §4.2); the checker already refuses a
  variant named for either. An enum or flags variant keeps its schema
  spelling, backtick-escaped if it is a keyword.
- **The package name** must be a Swift identifier, no keyword, and not the
  name of a standard library module the generated package would shadow. Two
  files whose names differ only in case are refused, because macOS and
  Windows fold case.

Every mapping is tested by name: `internal/codegen/swift/names_test.go` holds
a record whose fields are the whole Swift keyword list and the closed suffix
set, generates it, compiles it with the pinned toolchain, and reads each field
back through its escaped or suffixed spelling. A name that reaches the wire
with the wrong spelling is a generator bug, not a data bug.

## THE VALUE MAPPING

The rule: **a Swift value is the schema value, exactly. Integers of every
width are the native fixed-width type; floats are `Float` or `Double`; text
and bytes are `[UInt8]`. A value of the wrong Swift type, or outside its
contract, is refused on write, never coerced.**

### Packet types (SPEC.md §4.3)

| schema | Swift value | born as |
|---|---|---|
| `bool` | `Bool` | `false`, or the default |
| `int8` … `int64`, `uint8` … `uint64`, ranged or bare, `timestamp` | `Int8` … `Int64`, `UInt8` … `UInt64` at the declared width | `0`, or the default |
| `int128`, `uint128` | `Int128`, `UInt128` | `0`, or the default |
| `bits(N)` | `UInt32` for N ≤ 32, `UInt64` above | `0` |
| `fixed(I, F)`, `ufixed(I, F)` | the raw scaled integer in the narrowest signed/unsigned fixed-width type holding I+F bits, `Int128`/`UInt128` past 64 | the default's raw value |
| `float32` | `Float` holding a value a float32 represents exactly | the default rounded to float32 |
| `float32 \| min, max, resolution` | `Float` — the attributes describe the wire, not the storage | as `float32` |
| `float64` | `Double` | `0.0`, or the default |
| an enum `E` | a generated `enum` with an integer raw value, sized to the declared max; `None = 0`, variants dense from 1, and `Max` the variant count | the default variant's ordinal, else `None` |
| a `flags` set `F` | a generated `struct` wrapping a `UInt64` mask, with a mask constant per variant and a name table | `0`, or the default mask |
| `string(N)`, `bytes(N)` | `[UInt8]`, the used bytes | `[]`, or the default |
| `[N]T` | a fixed array of exactly N | each element at its default |
| `[..N]T`, `[A..N]T` | a counted array; its `count` is in [A, N] | A elements at their defaults (SPEC.md §4.6) |
| a type `T` | a value of the generated `struct` `T` | `T()` |
| a union `U` | a value of `U`: `type`, the arm number, and one payload per arm | `type = 0`, every payload arm built |
| `const` | a generated constant, the schema expression in a trailing comment | — |
| `reserved`, `align` | no storage | — |
| `if` / `else` branches (§4.4) | both sides' fields are stored; a successful read sets the untaken side to its zero values, not its defaults (SPEC.md §5) | both at their defaults |

**Enums are integer raw values.** An enum is a generated Swift `enum` with a
`RawValue` of the narrowest integer type that holds `Max`, one case per
variant from 1 (the schema's spelling, backtick-escaped if it is a keyword),
beside `none = 0` and a generated `Max`, and a frozen name table. It is a
plain tagged integer under the hood — one machine word, no heap object — so
construction and comparison stay on the hot path. A read refuses a value above
`Max` (SPEC.md §4.2: no unnamed enum value exists). A flags set is a
`struct` over a `UInt64` with a mask constant per variant and a name table.

**Structs.** Every type, table and union is a generated `struct` whose fields
are the schema's fields. Its `init` builds every field at its default (SPEC.md
§5), every nested value and union arm its own value, never one value shared by
two slots. Generated structs define `==` by value; a float compares by its
bits, so `-0.0` and `0.0` differ, as their bytes on the wire do. A union is a
`struct` with a `type` tag and one payload slot per arm, so every arm's
storage exists from construction and an unselected arm holds what it last
held — the reused-storage discipline every target shares.

### Tables (SPEC-TABLES.md §2)

A table has the same value shape as a type; the rows below are what tables
add.

| schema | Swift value | born as |
|---|---|---|
| a table by value | a value of its `struct` | `T()` |
| `*T` | an optional value, `nil` for absent | `nil` |
| `*bytes`, `*string` | `[UInt8]?`, `nil` for absent | `nil` |
| `?T` | the value, and `nil` for absent | `nil` |
| `[]T`, text lists | an `Array` | `[]` |
| `[E]T` (§2.4) | the generated keyed-array value over a fixed array of exactly `E.Max`; its indexer first requires a key in `1..E.Max` and then subtracts one, refusing `None = 0`, negative keys and keys above `Max` (SPEC-TABLES.md §2.4) | each element at its default |
| `map[K]V` | an `Array` of generated `(key, value)` entries; the save writes it sorted by key | `[]` |
| a union with table arms | as a packet union | `type = 0` |

Each table struct also carries its **descriptor**, the table as data
(SPEC-TABLES.md §8.1), built once when the unit's types load.

## THE NUMBER MODEL

- **Integers.** The declared fixed-width type everywhere. A write checks the
  Swift type and the declared range and throws `SchemaInvalidValue` naming the
  field when either fails.
- **Booleans.** A `bool` field takes `Bool`; `0` and `1` are refused.
- **Floats.** A float field takes `Float` (float32) or `Double` (float64);
  the wrong width is refused, as an integer where a float belongs is.
- **float32.** Swift's `Float` is float32. A write first refuses a value that
  is not finite, then converts `Float(v)` as Go's `float32(v)` does — IEEE
  round to nearest, ties to even — and refuses again if the conversion is not
  finite, because it is outside the float32 range. No write refuses a double
  for having more precision than a float32: it rounds, as every leg's writer
  does.
- **Finite only.** A NaN or an infinity is refused on write as
  `SchemaInvalidValue`, and on read, by its raw bits before any conversion, as
  `SchemaRefused` (`non_finite_float`). Negative zero and the subnormals ride
  bit for bit.
- **Bits.** A float's bits move through `Float(bitPattern:)`,
  `Double(bitPattern:)` and their inverses, and every multi-byte integer
  through an explicit little-endian load or store
  (`UInt64(littleEndian:)`, or `loadUnaligned`/`storeBytes`), so no read or
  write consults the host's byte order (PORTING.md M12).
- **Shift and overflow are explicit.** Swift's shift by a computed count of
  the width is a trap, so the codec guards every computed shift for 0 and the
  width, and uses `&<<`/`&>>` (the masking shifts) only where masking is the
  semantic. Arithmetic that must not trap uses `&+`, `&-`, `&*` or
  `*ReportingOverflow`; the codec never relies on signed overflow.

## TEXT AND BYTES

- **Text is `[UInt8]`, never `String`.** Swift's `String` is a Unicode string
  and cannot hold a lone surrogate, so a wire string that is not valid UTF-8
  has no `String` to be. The leg stores every `string(N)` and `*string` as
  validated UTF-8 bytes — an `Array<UInt8>` — validated by the runtime's own
  strict decoder under Unicode Table 3-7 (SPEC.md §4.7): overlong forms,
  surrogates encoded in UTF-8, code points above `10FFFF`, truncated
  sequences, bare continuations and the bytes `0xFE`/`0xFF` all refuse. A
  packet `string(N)` also refuses an embedded NUL, and its bound is N bytes of
  UTF-8, not N characters.
- **No wide text type.** `wstring` and every spelling derived from it are
  refused by the parser (SPEC.md §4.12). The leg carries only UTF-8 text;
  conversion from another encoding belongs at the application's boundary.
- **Bytes.** `bytes(N)` and `*bytes` are `[UInt8]`. A read returns a fresh
  array the caller owns, never a view that pins the input buffer.
- **No transcoding.** The runtime never calls `String(decoding:as:)` on wire
  bytes: that initializer replaces invalid sequences instead of refusing them.
  The runtime's own validator is the one place text becomes a value, and it
  refuses rather than repairs.

## ERRORS

```text
let p = try Snapshot.read(data)        // a packet: the value, or throws SchemaRefused
let data = try p.write()               // the bytes, or throws SchemaInvalidValue
let v = try Player.load(data)          // a table: the value, or throws SchemaRefused
let data = try v.save()                // the bytes, or throws SchemaInvalidValue
```

- A packet read takes the bytes and consumes exactly the encoded bits; a table
  load refuses input past the record as its form defines.
- `SchemaRefused` and `SchemaInvalidValue` are the two error types the runtime
  defines, one pair per unit. `SchemaRefused.reason` is the refusal's name
  (`past_end`, `non_finite_float`, `invalid_utf8`, …), a diagnostic. It is
  never compared across languages; only the verdict is.
- A refusal carries no value and does not touch the caller's objects. A read
  builds a new value and returns it only when the whole packet or table record
  has been read.
- A table load takes an optional `LoadReport` from the runtime, which receives
  the load's counters (`unknown`, `widened`, `retained`, `retain_lost`) on
  success only. A refused load leaves it as it was. A packet read has no
  report: the packet wire has nothing to count.
- A writer validates the whole value before it writes a byte.
  `SchemaInvalidValue` names the field path and the rule.

## THE PACKET WIRE

The type surface's codec is implemented strictly from
[PACKET-WIRE-ALGORITHM.md](PACKET-WIRE-ALGORITHM.md) and [SPEC.md](SPEC.md)
§4.3–§4.6, against the oracle fixtures that page names. The runtime carries
its own bit cursor — a `WriteStream` and a `ReadStream` in
`internal/codegen/swift/runtime/` — with the exact contract the algorithm
states:

- **LSB-first bit cursor.** Bit `i` of the stream lives in byte `i/8` at bit
  position `i%8`; the cursor packs into a scratch `UInt64` low bits first.
  Wider values split into 32-bit groups, least-significant group first
  (PACKET-WIRE-ALGORITHM.md §1, §1.4).
- **64-bit little-endian qword flush.** When the scratch word crosses 64 bits
  it is stored little-endian and the overflow carried (PACKET-WIRE-ALGORITHM.md
  §1.1), and `FLUSH` after the last field writes the final partial word.
- **8-byte read buffer slack.** A read allocation extends at least 8 bytes
  past the data, because `GET_BITS` loads an unconditional 64-bit window at
  byte granularity; the slack bytes are loaded and never interpreted
  (PACKET-WIRE-ALGORITHM.md §1).
- **`align` nonzero-padding refusal.** `ALIGN_READ` refuses a nonzero padding
  bit (PACKET-WIRE-ALGORITHM.md §1.2).
- **`finish` trailing-byte refusal.** The public read ends with `END`, which
  refuses a whole byte left after the object and a nonzero unused bit in the
  final byte (PACKET-WIRE-ALGORITHM.md §3).
- **Every-build refusal, both ways.** Swift has no build-removable check the
  wire can lean on — `assert` is compiled out under `-O` — so the leg joins
  the refusal tier of SPEC.md §5.1: a write contract violation throws
  `SchemaInvalidValue` in every build (a value off its width, a count past its
  bound, a length past `N`, a union tag past `Max`, an interior `0x00` or
  ill-formed UTF-8 in a `string`), and a read refuses in every build: ranges,
  enum bounds, union tags, alignment padding, constants, reserved bits,
  counts, lengths, interior nulls, UTF-8, non-finite floats, and buffer
  exhaustion. Reject, never clamp.
- **The reader refuses, never clamps**, latching the reason the way the
  refusal tier does: `value_out_of_range`, `invalid_utf8`, `embedded_nul`,
  `non_finite_float`, `nonzero_padding`, `past_end`, and the const/reserved
  mismatches. A read zeroes the untaken side of a branch and builds a union's
  selected arm at its declared defaults.

Every bit count is folded at generation time from the declaration. The gates
read the packet goldens byte-for-byte and write them back, matching both the
bytes and the `.bits` logical count, and each refusal has a negative control
that goes red when the rule it guards is broken.

## THE TABLE SURFACE

The table surface carries two forms, both from the same generated struct:

**Form 1, the variable form** (SPEC-TABLES.md §3), reads and writes the
form-byte `1`, a body of `reference, kind, payload` fields closed by a zero
reference, and the id table as the trailer:

- **Canonical unsigned LEB128.** Every reference, length, count and index is
  the same unsigned LEB128, seven value bits a byte, low group first, high bit
  set on every byte but the last. A non-minimal encoding (`0x80 0x00` for
  zero) is malformed, and an encoding past ten bytes, or a tenth byte with a
  bit above the 64th value bit, is malformed on the same rule (SPEC-TABLES.md
  §3).
- **First-use id table, at most 4096.** The trailer holds every id the body
  used, once each, in first-use order; a reader refuses an id-table entry that
  is unused or out of first-use order, and both reader and writer refuse a
  table whose save would need more than 4096 ids (SPEC-TABLES.md §3, §6.6).
- **Unknown-field skip.** An id this build cannot place reads the field as
  `None` and counts one `unknown` in the `LoadReport`, never a refusal; a
  reference above the entry count is framing damage, `wire_damaged`.
- **`LoadReport`.** The load's counters land on the report on success only.

**Form 3, the fixed form** (SPEC-TABLES.md §3.4), is implemented strictly from
[FIXED-FORM-ALGORITHM.md](FIXED-FORM-ALGORITHM.md): the form byte `3`, seven
zero reserved bytes, the layout hash, the layout length, the layout, then
records of hash plus body. The identity plan for this build's own hash is
baked as static data, and every other hash resolves through the lineage the
lock records — a stranger's layout is compared by hash and bytes, never
parsed. The read is one loop over one plan, with the prefill, the scatter's
per-op checks, the bounds pass, and the `wire_damaged` check over every dead
byte before any record lands, all as that page states.

In both forms, wire strings are stored as validated UTF-8 bytes (Unicode Table
3-7), refusing lone surrogates, exactly as the packet wire does, and a fixed
root reads form 3 alone, refusing a form-1 file as `previous_form`.

## THE RUNTIME LAYOUT

`schema generate --lang swift --out <dir> <unit>` writes one Swift Package
Manager package per unit, named for the unit's package:

| file | what it is |
|---|---|
| `compiler/target_swift.go` | the target, behind the `schema_leg_swift` build tag until the packet surface has claims; the shared refusal chain, then the emitters |
| `compiler/carries_swift.go` | the carried constructs, registered once from `swiftCarried`; a later layer adds `var _ = carrySwift(<construct>)` in its own file |
| `internal/codegen/swift` | the type surface's emitter (`Generate`), the identifier rules (`names.go`) and, from the packet layer, its codec |
| `internal/codegen/swift/runtime/` | the runtime, embedded and emitted verbatim: the errors, the bit cursor, the UTF-8 validator, and the table runtime |
| `internal/codegen/swift/swiftrun` | the test helper (THE HARNESS) |
| `internal/codegen/swifttable` | the table surface's emitter and codec, from the table layers |
| `internal/tablenames/swift.go` | the table runtime's claimed names, from the table layers |
| `make/swift-toolchain.mk`, `make/swift.mk`, `make/swift-*.mk` | the pin, the leg, and one fragment per gate |
| `test/conformance/swift/` | the conformance driver and `ci.json` |

- **One package per unit.** The generated `Package.swift` declares no
  dependency, and every module reaches its siblings and the runtime by
  relative module name inside the package, so the unit works wherever the
  caller puts it and two generated units never share or shadow each other's
  runtime.
- **`SchemaRefused` per unit.** Each unit's runtime defines its own
  `SchemaRefused` and `SchemaInvalidValue`, reached as `<Unit>.SchemaRefused`
  and `<Unit>.SchemaInvalidValue`. The runtime is not a top-level module: that
  name could belong to an unrelated installed package.

## THE HARNESS

Tests generate into `t.TempDir()`, run `swift test` there, and read answers
from stdout. **Inputs go in as files beside the program; answers come out as
lowercase hex lines.**

- **`swiftrun.Run(t, dir, main, inputs)`** writes each input as `dir/<name>`,
  writes the generated `Package.swift` beside the sources, runs `swift test`
  with `dir` as the working directory, and returns stdout; anything on stderr,
  a warning included, fails the test as an error does. A toolchain that does
  not resolve fails the test naming `make dist-swift`; it never skips.
- **No real time, no sockets, no network, no outside service** in a unit
  test. Anything timed is a functional test.
- Every test calls `t.Parallel()`.
- **The conformance driver** runs one toolchain per surface:
  `test/conformance/swift/main.swift` reads the manifest and its files and
  writes one answer file per case.

## THE REGISTER

The `swift` column of [PORTING.md](PORTING.md) marks a technique ✅ where the
leg carries it, naming the tests and targets that prove it; ❌ citing the
language list and the `port/swift` layer that carries it; or `—` with the
platform's reason. The techniques whose platform reason is already written are:

- **M2 and M3**: every Swift integer and float is a machine scalar by value;
  the fixed-width types, `Int128`/`UInt128` included, are unboxed, so there is
  no boxed form to avoid and no unboxed form to keep.
- **M10**: Swift's automatic reference counting owns allocation, and a
  pure-Swift codec has no allocator to hook; the leg allocates inside the
  runtime and says so.
- **M21**: retired by the finite-only rule, as for Lua and Python: the float32
  conversion only ever sees a finite value, and `Float(bitPattern:)` carries
  every finite float32 exactly.

A cell becomes ✅ when the layer that carries it lands with its proof.

## THE CARD MAP

The Swift leg is organized into thirty-six pre-wired slots, one per card
surface, each cut so that no card edits another's file. Every slot owns three
files named for its hyphenated slot: the Go emitter
`internal/codegen/swift/slot_<slot>.go`, the Swift runtime fragment
`internal/codegen/swift/runtime/slot_<slot>.swift`, and the Go test
`internal/codegen/swift/slot_<slot>_test.go`. The packet slots are `p01`–`p08`,
the table slots `t01`–`t22`, and the fixed/accelerator slots `f01`–`f06`.

| slot | surface | what it carries |
|---|---|---|
| `p01-const-enum-flags` | packet | `const`, `reserved`, `align`, enums and flags sets, with their name tables |
| `p02-int-bits` | packet | bare `intN`/`uintN` and `bits(N)` at every width |
| `p03-ranged-int` | packet | ranged integers, `bits_required` folded at generation time |
| `p04-floats-compressed` | packet | `float32`/`float64` and the compressed float's two roundings |
| `p05-int128-fixed` | packet | `int128`/`uint128` and `fixed(I,F)`/`ufixed(I,F)`, low half first |
| `p06-strings-bytes` | packet | `string(N)`/`bytes(N)`, the interior-null and UTF-8 rules |
| `p07-packet-arrays` | packet | fixed `[N]T` and counted `[A..B]T`, the count born at A |
| `p08-packet-structs-unions` | packet | nested types and unions, tag plus selected arm |
| `t01-table-scalars` | table | the base scalar kinds through the id table and LEB128 |
| `t02-table-floats` | table | floats on the table wire, finite-only |
| `t03-table-int128-fixed` | table | 128-bit and fixed-point kinds on the table wire |
| `t04-table-strings-bytes` | table | text and byte fields as validated UTF-8 bytes |
| `t05-table-blobs` | table | `*bytes` and `*string` over the flat node table |
| `t06-table-by-value-pointers` | table | a table by value, and `*T` pointers |
| `t07-table-fixed-counted-arrays` | table | `[N]T` and `[A..B]T` fields |
| `t08-table-unbounded-lists` | table | `[]T` and text lists |
| `t09-table-pointer-lists` | table | `[]*T` and its node numbering |
| `t10-table-keyed-arrays` | table | `[E]T`, indexed by key and refused at both ends |
| `t11-table-maps` | table | `map[K]V`, written sorted by key |
| `t12-table-optionals` | table | `?T` presence, and `\| required` |
| `t13-table-unions-table-arms` | table | unions whose arms are tables, by name |
| `t14-table-unions-any-arm` | table | unions whose arms hold any carried kind |
| `t15-table-packet-types` | table | a packet type held by value in a table closure |
| `t16-table-64bit-id-vocab` | table | the id table's 4096 bound and the 64-bit id vocabulary |
| `t17-table-defaults-renames` | table | declared defaults, `was =` renames and deprecation |
| `t18-table-widening-evolution` | table | the widening ladder and the evolution counters |
| `t19-table-retain-unknown` | table | retain-unknown on load and save |
| `t20-table-message-form` | table | the message form, form byte `2` |
| `t21-table-json-read` | table | the JSON text form's reader |
| `t22-table-json-write` | table | the JSON text form's writer |
| `f01-fixed-form-core` | fixed | form byte `3`, the layout, the identity plan |
| `f02-fixed-form-evolution` | fixed | the lineage, widening and every refusal by name |
| `f03-block-form` | fixed | the block form's builder and reflective read |
| `f04-cook-form` | fixed | the cooked form, `Cook` and `CookMeasure` |
| `f05-reflection-descriptors` | fixed | descriptors, doc comments, the unit registry and type view |
| `f06-cards-table` | fixed | the card ledger that pins each slot's verdict and control |

Each slot is secured before the one above it starts: its gates green, each
with a negative control that goes red when the rule it guards is broken.
