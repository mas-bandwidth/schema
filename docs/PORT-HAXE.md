# The Haxe port: the design

The Haxe leg compiles one schema definition to Haxe 4.3.7 codecs and a
runtime, held to the same one-read contract every leg is built to:

- **One read.** A read returns the whole value or refuses, with no partial
  value. The leg has no tolerant read.
- **The verdict is the cross-language contract.** An input is accepted, and
  its value written back is byte-identical to the canonical wire, or it is
  refused. Refusal reasons, counters and sizes are Haxe's own diagnostics and
  are never compared across languages.
- **Writes are deterministic.** The binary writers produce one encoding per
  value.

The port is finished by 36 cards, one per slot (THE CARDS). This page is the
leg's design; every card builds to it, and a card that needs to depart from it
changes this page first.

## THE CARDS

The Haxe port is finished by 36 cards, one per slot, with the same slot ids in
every language of the wave. Each slot owns exactly its own files and edits
nothing shared:

| file | what it is |
|---|---|
| `internal/codegen/haxe/slot_<id>.go` | its Go hook (`slotTable`) |
| `internal/codegen/haxe/runtime/slot_<id>.hx` | its Haxe runtime class, emitted as `schemahx/Slot<Pascal>.hx` |
| `internal/codegen/haxe/slot_<id>_test.go` | `TestSlot_Haxe_<Pascal>` and its `...NegativeControl` |
| `compiler/carries_haxe_<id>.go` | where the card lifts a compiler carry gate |

All four exist at the foundation as stubs, already wired: `slotTable` calls
every hook, `runtime/schemahx/Slots.hx` dispatches to every runtime class, and
every stub answers `unimplemented: <id>`. The slot id is hyphenated
(`p03-ranged-int`); its Pascal spelling names the runtime class
(`SlotP03RangedInt`) and its tests (`TestSlot_Haxe_P03RangedInt`), because a
Haxe module name cannot hold a hyphen (THE RUNTIME LAYOUT).

A slot is one of two kinds:

- **construct.** Called only when the unit uses a construct the slot owns
  (`classify.go`); its stub refusal refuses the unit by name. The packet and
  scalar/collection table slots, and the fixed form's two cores, are construct
  slots.
- **surface.** An optional API — a form, a text form, an accelerator — called
  on every unit; an unimplemented answer leaves the API out of the generated
  unit and is not a refusal.

`classify.go` is the foundation's one statement of which slot owns what
(`PacketFieldSlot`, `TableFieldSlot`), and every card's brief is written from
it. `slotTable` (slots.go) fixes the order the hooks run in, so the output is
deterministic; no slot may depend on another's having run. `slotIndex` maps an
id to its slot number, the index the runtime's descriptors and `Slots.hx`
dispatch on.

The 36 slots, in `slotTable` order:

| surface | slots | owns |
|---|---|---|
| packet | `p01-const-enum-flags` … `p08-packet-structs-unions` | consts, enums and flags; bool, bits(N) and bare integers; ranged integers of 64 bits or fewer; floats (raw and compressed); int128/uint128 and fixed; string(N) and bytes(N); array fields; structs and unions, and the non-field body items |
| table | `t01-table-scalars` … `t17-table-defaults-renames` | the table field kinds by shape (scalars, floats, wide ints, strings and bytes, blobs, by-value pointers, fixed and counted arrays, unbounded lists, pointer lists, keyed arrays, maps, optionals, union arms, packet types, enums, defaults and renames) |
| table, surface | `t18-table-widening-evolution`, `t19-table-retain-unknown`, `t20-table-message-form`, `t21-table-json-read`, `t22-table-json-write` | the widening rule, retain-unknown, the message form, JSON text both ways |
| fixed / form | `f01-fixed-form-core`, `f02-fixed-form-evolution` | the fixed form's layout hash and record, and its integrity trailer |
| fixed / form, surface | `f03-block-form`, `f04-cook-form`, `f05-reflection-descriptors`, `f06-cards-table` | the block form, the cooked form, reflection descriptors, the cards table |

A slot's runtime class exposes the members the runtime's frame and dispatch
call: every slot declares a `ready()` answering null once the card lands, the
table slots declare `saveField`/`loadField`, and the fixed and evolution slots
declare `layoutHash`/`saveRecord`/`loadRecord` and `sealTrailer`/`openTrailer`.
`Slots.hx` routes each call by slot number; a card fills its class in and edits
nothing shared.

## THE RUNTIME

### THE TYPE MAPPING

One Haxe module per schema file, `<package>/<Base>.hx` (Haxe resolves
`example.Types` as `example/Types.hx` on the class path); the runtime is
`schemahx/<Name>.hx`. Every declaration is born at its specified default
(SPEC.md §5, §6.1): the constructor builds every buffer, array and nested
value, and a read fills it in place.

- **A type or table** is a `class` whose fields are `public var` members, each
  named by `ir.GoExportName` — the Go, C# and Squirrel spelling, so the
  checker's collision registry covers it and no Haxe keyword (all lower case)
  can meet one. A field carries beside it its used extent: `<Member>Count`
  for a counted array, `<Member>Length` for string(N) and bytes(N), and
  `<Member>Lengths` (one per element) for an array of them.
- **An enum** is `enum abstract <Name>(Int) from Int to Int` with `None = 0`,
  the variants dense from 1, and `Max`, the variant count (SPEC.md §4.2). It
  costs nothing at run time: a value is the `Int`.
- **A flags set** is a `class` of `Int64` masks, bit `i` the i-th variant,
  beside `WireBits` (SPEC.md §4.2: a flags mask stores uint64 in every target).
- **A union** is the tag enum `<Name>Type` (`None = 0`, each arm in declared
  order, `Max` the arm count) and a class holding `Type:Int` beside one
  pre-allocated member per arm with a payload; a payload-free arm has none
  (SPEC.md §4.8).
- **A `const`** is an inline module field: an `Int` where the value fits 32
  bits, an `Int64` at 64, an `Int128` wider, a `Float` for a float (a float32
  const holds the double that is that float32).
- **Arrays** are `haxe.ds.Vector<T>` of their bound; a `[A..N]` array is born
  at its minimum count. Elements are `Bool`, `Int`, `Int64`, `Int128`, `Float`
  or `Bytes` by width and kind, a named type by its class, a flags set as
  `Int64`, an enum as its abstract.

A packet type's class also carries `MaxBits`, `MaxBytes`, `write(w, v)`,
`read(r, v)`, `writePacket(v)` and `readPacket(r, v)` (THE BIT LAYER). A table
class carries its **descriptor** (`DESC:TableDesc`, the table as data,
SPEC-TABLES.md §8.1) and `save(v)` / `load(data, report)` over the variable
form or the fixed form as the table declares (SPEC-TABLES.md §3, §3.4).

### INT AND INT64

Haxe's one machine integer is `Int`. On eval, HashLink, C++, JVM and C# it is
32 bits and wraps; on the JavaScript target an `Int` sum is a double that does
not wrap, and on the Python target it is unbounded. The generated code and the
runtime therefore follow one rule, spelled in `schemahx/Wire.hx`:

- **Every `Int` result that can leave 32 bits is folded back with `| 0`** (a
  no-op where `Int` already wraps), and bit tests use `>>>` and masks, which
  every target performs on 32 bits.
- **A shift count is always in [0, 31] for `Int` and [0, 63] for `Int64`**:
  Haxe leaves a larger count to the target (eval and JS take it mod 32).
- **`uint32` and `uint64` are stored as the same bits in `Int` and `Int64`**;
  every unsigned comparison goes through `ult`/`ult64`, and `ult64` is the
  standard library's `Int64.ucompare`.

`haxe.Int64` is the standard library's two-32-bit-halves value, present on
every target; the leg reaches its unsigned helpers through `Int64.ucompare`
and spells a 64-bit literal as `Int64.make(0xHHHHHHHH, 0xLLLLLLLL)`. The gate
runs on eval, whose `Int` is 32 bits and whose `Int64` is the standard
library's, so it holds the same integer rules as the static targets a game
ships on; what eval does not prove is the JavaScript and Python targets, whose
`Int` does not wrap, which the `| 0` rule covers.

A 128-bit value has no native type on any target, so the runtime carries
**`Int128`**: two `Int64` halves (`hi`, `lo`) holding the value's bits, the low
half the wire's first (the serialize uint128 order). It is storage only, a
mutable pair the generated code owns and a read fills in place; the codec that
operates on it (ranged int128 arithmetic, the serialize operations) is card
`p05-int128-fixed`'s own file.

### TEXT AND BYTES

`string(N)` and `bytes(N)` are a `haxe.io.Bytes` buffer of exactly N bytes
beside a `Length` member holding the used extent: the constructor allocates the
buffer, writes any declared default in and sets `Length` to its length; a read
or write moves only the used prefix, never the buffer's tail (SPEC.md §4.7).
An array of them is a `Vector<Bytes>` beside `Vector<Int> Lengths`. Text is
UTF-8 on the wire, and the slots that carry the codec (`p06-strings-bytes`,
`t04-table-strings-bytes`) hold it to the strict rules — an embedded NUL, an
invalid sequence and a lone surrogate refuse — as every leg does.

### THE BIT LAYER

The packet wire's reader and writer are the leg's own, written directly in
Haxe (`ReadStream`, `WriteStream` in `schemahx/`), not vendored from a
serialize sibling: the serialize family's conformance corpus is vendored and
the runners hold the streams to it (THE HARNESS).

**`ReadStream` (the latch).** Reads face untrusted bytes: every primitive
validates in every build, and none throws on any input. The first refusal sets
`reason` and poisons the stream — every later primitive refuses at once,
consumes no bits, and returns 0 (or `false`, or `0.0`). A primitive's return
value is meaningful only while `ok()`: generated code tests the latch after
each read and assigns its destination only on success, so a refused read
leaves the destination unwritten (serialize STANDARD.md "What a runner
checks"; PACKET-WIRE-ALGORITHM.md §3). No slack is required: a
`haxe.io.Bytes` is bounds-checked on most targets, so the reader assembles its
64-bit window byte by byte and never touches a byte at or past `numBytes`
(PACKET-WIRE-ALGORITHM.md §8). `Reason` is the closed refusal list, spelled on
the conformance wire by `name()`; `end()` checks the trailing byte and the
final padding, and a whole byte left over is `trailing_data`.

**`WriteStream` (32-bit scratch).** The writer packs a 32-bit scratch into a
`haxe.io.Bytes` whose length is a multiple of 8, stored with `Bytes.setInt32`
(little-endian on every target) each time it fills. Because the wire is
least-significant-first and little-endian, a 32-bit scratch produces the same
bytes as the algorithm page's 64-bit scratch, and an `Int` is a register on
every target where an `Int64` is an object on most (PACKET-WIRE-ALGORITHM.md
§8). The writer's helpers (`writeBits`, `writeInt`, `writeFloat`, `writeBytes`
and their 64-bit forms) hold the serialize contract; misuse throws
`InvalidValue`.

**Every-build write refusals.** Haxe has no debug-only assert that every
target honours, so generated packet code checks its value contracts itself in
every build and returns `false` before a primitive can throw; a table save
throws `InvalidValue`, a `haxe.Exception` subclass (SPEC.md §5.1: writers are
trusted, readers are not; a `InvalidValue` reaching a caller is a generator
bug or a broken writer contract, never a wire verdict). A read never throws —
it refuses through the latch (`ReadStream.reason`) or `Refused`, the table
read's refusal, which carries `reason`, the field it refused at, and a detail.

### THE RUNTIME LAYOUT

`schema generate --lang haxe --out <dir> <unit>` writes the unit's modules
under their package directory and the runtime beside them, all deterministic
to the byte (SPEC.md §6.1). The runtime is emitted verbatim by glob
(`runtime.go`): every file of `runtime/schemahx/*.hx`, plus every slot's
`runtime/slot_<id>.hx` as `schemahx/Slot<Pascal>.hx`.

| file | what it is |
|---|---|
| `compiler/target_haxe.go` | the target, behind the `schema_leg_haxe` build tag until the packet surface has claims; the shared refusal chain, then the emitters |
| `compiler/carries_haxe.go` | the carried constructs, registered once from `haxeCarried`; a later card adds `var _ = carryHaxe(<construct>)` in its own file |
| `internal/codegen/haxe` | the type surface's emitter (`Generate`), the identifier rules (`refuseNames`), the slot table and the packet and table walks |
| `internal/codegen/haxe/runtime/schemahx/` | the runtime, embedded and emitted beside the unit: the streams and arithmetic (`ReadStream`, `WriteStream`, `Wire`, `Int128`, `Reason`), the table frame (`Form1`, `Form1Reader`, `Form1Writer`, `Form3`, `IdTable`, `Kinds`, `TableDesc`, `FieldDesc`), the errors (`Refused`, `InvalidValue`, `LoadReport`), and the dispatch (`Slots`) |
| `internal/codegen/haxe/haxerun` | the test helper (THE HARNESS) |
| `internal/codegen/haxe/vectors/` | the serialize-vector runner and its operation runners (THE VECTOR HARNESS) |
| `internal/codegen/haxe/testdata/serialize-conformance/` | the vendored serialize conformance corpus the vector gate reads |
| `make/haxe.mk` | the leg: `test-haxe`, `build/conformance-haxe`, the goldens and bench stubs |

The runtime package is `schemahx`; the generated modules `import schemahx.*`.
A slot's `runtime/slot_<id>.hx` is emitted as `Slot<Pascal>.hx` because a Haxe
module name cannot hold a hyphen, and the module is dispatched from `Slots.hx`
by the slot's number (`SlotIDs`).

## NAMES

Fields keep the schema's spelling and are emitted as members by
`ir.GoExportName`; types, tables, unions, enums and flags keep theirs. Nothing
is mangled: SPEC.md §4.6's target-name safety has every port refuse a reserved
word, never escape it, so **Haxe joins the checker's one reserved-word table**
(`internal/check`, `reservedLanguages`) with a row of its own
(`internal/check/reserved_haxe.go`, behind the `schema_leg_haxe` tag until the
port joins the builtins): Haxe 4's keywords — `abstract`, `break`, `case`,
`cast`, `catch`, `class`, `continue`, `default`, `do`, `dynamic`, `else`,
`enum`, `extends`, `extern`, `false`, `final`, `for`, `function`, `if`,
`implements`, `import`, `in`, `inline`, `interface`, `macro`, `new`, `null`,
`operator`, `overload`, `override`, `package`, `private`, `public`, `return`,
`static`, `super`, `switch`, `this`, `throw`, `true`, `try`, `typedef`,
`untyped`, `using`, `var`, `while`. Because a member is PascalCase, no member
meets one; a package component, an enum variant or a union arm still could,
and `internal/codegen/haxe/names.go` refuses those by name too:

- **A package component** must be a lower-case Haxe identifier and no keyword
  (a Haxe package is a directory path, and a capitalised path is a type). A
  unit's first component may not be the runtime's (`schemahx`) or one of the
  standard library's and its targets' (`haxe`, `sys`, `js`, `cpp`, `hl`,
  `eval`, `neko`, `php`, `python`, `lua`, `java`, `jvm`, `cs`, `flash`), which
  a generated module would shadow on the class path.
- **A module (the file base) and every declaration** is a type, so its name
  starts with an upper-case ASCII letter and is otherwise letters, digits and
  `_`; a file named otherwise is refused.
- **An enum variant or union arm** must be a Haxe identifier and neither a
  keyword nor `None`, `Max` or `WireBits`, which the surface declares itself
  (a union arm is `ir.GoExportName` of the schema spelling). A `const` must be
  a Haxe identifier and no keyword.

The emitter refuses rather than respells: a respelled name is one the other
targets do not share. The slot table's construct refusal (`unimplemented:
<id>`) is the same shape: a unit that uses a construct whose card has not
landed is refused by name, as a unit whose names Haxe cannot spell is.

## THE HARNESS

Tests generate into `t.TempDir()`, run the pinned compiler there, and read
answers from stdout. **Inputs go in as files beside the program; answers come
out as stdout lines.**

- **`haxerun.Run(t, dir, classPaths, extra, main, args...)`** runs
  `haxe <cp...> <extra...> --run <main> <args...>` with `dir` as the working
  directory and returns stdout; a run that exits non-zero, or writes anything
  to stderr (a compiler warning included), fails the test as an error does.
  `haxerun.Exec` returns the run whatever the exit status, for the negative
  controls.
- **The gate runs on eval** (`haxe --interp`, reached as `--run <main>`): no
  HashLink, no hxcpp and no Neko are installed with the pinned compiler, and
  eval needs none — it is the compiler's own interpreter. Its `Int` is 32 bits
  and wraps, and its `haxe.Int64` is the standard library's, so it holds the
  integer rules of the static targets (INT AND INT64).
- **The compiler resolves as `$HAXE` when set, else `haxe` on `PATH`**, with
  the standard library at `$HAXE_STD_PATH` or beside the real binary (`std/`):
  a `haxe` reached through a symlink does not find its `std` on its own, so the
  helper hands it `HAXE_STD_PATH` every time. The pin is 4.3.7
  (`haxerun.Version`). `haxerun.Require` skips the calling test unless the
  slow half is enabled (`SCHEMA_SLOW=1`, or `SCHEMA_REQUIRE_CORPUS`; the
  ci-full lane sets one), then resolves the compiler, failing the test by name
  when it does not resolve — a run that is supposed to happen never silently
  skips.
- **No real time, no sockets, no network** in a unit test. Anything timed is a
  bench.

### THE VECTOR HARNESS

The runtime is held to the vendored serialize conformance corpus
(`internal/codegen/haxe/testdata/serialize-conformance/`) by the runner
`vectors/vectors/Main.hx`, run under eval with the runtime and the runner on
the class path. It reads every `*.txt` of the corpus, hands each record to its
operation's runner (`vectors.ops.<Camel>Op`), and prints one line per vector
and a summary, on stdout only:

```
pass <name>
FAIL <name>: <why>
pending <operation> <n> (no vectors.ops.<Camel>Op yet)
summary pass=<p> fail=<f> pending=<n>
```

A **pending** operation is one the standard defines and this port has not yet
carried: it is counted and named, never credited, and never a failure. An
operation the standard does not define fails (the unknown-operation control),
and the exit status is 1 when anything failed. `TestHaxeSerializeVectors`
holds the runner's output to the corpus — every operation the foundation
carries (`bits`, `bool`, `align`, `int`, `int64`, `float`, `double`, `bytes`,
`end`) passes whole, and what is left is PENDING by name — and its negative
control deletes the ranged read's span check from `ReadStream` and requires
the offset-past-the-span vectors to fail. `TestHaxeVendoredVectorsMatchThePin`
holds the vendored corpus to the serialize pin the rest of the build reads
(`SIBLINGS`), so a pin bump that forgets to re-copy the corpus is red.
