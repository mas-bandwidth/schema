# Porting schema to GDScript (Godot 4)

This page is the GDScript port's design: how schema values live in GDScript's
value domain, the integer and float rules the codec relies on, the bit and
byte streams it reads and writes, where every file of the leg lives and how a
module reaches its runtime, how the leg's tests run the pinned Godot headless,
and which card of the `schema-gdscript` stream fills each surface. The
foundation it describes is in the tree behind the `schema_leg_gdscript` build
tag: `compiler/target_gdscript.go` (a built-in target), `internal/codegen/gdscript` (the emitter and its runtime) and `make/gdscript.mk`. The
foundation carries itself on both wires — the `type` module and the `table`
module, and the shapes `bool` and the bare unsigned integers `uint8..uint64` —
and refuses by name every construct whose slot has not landed. THE SLOTS, THE
RUNTIME, THE HARNESS, NAMES and THE TABLE SURFACE below name each component and
its files.

## THE VALUE AND WIRE MODEL

GDScript has one integer type, a signed 64-bit two's-complement value, and no
unsigned 64-bit type. Every rule below is a consequence of that.

- **`int64` is the integer.** Every signed width up to 64 is its value.
- **`uint64` is the same bits.** A `uint64` value at or past 2^63 is held as the
  negative integer with the same 64-bit pattern. Equality, `&`, `|`, `^`, `<<`
  and storing are the same on both readings; the codec spells the operations
  that are not.
- **Unsigned arithmetic never overflows.** An `int64` overflow in GDScript is
  C++ signed overflow underneath, which the runtime does not lean on. The
  runtime's three helpers do it in 32-bit halves instead:
  `ult(a, b)` — the unsigned 64-bit `a < b` — is `(a ^ SIGN) < (b ^ SIGN)`;
  `add64(a, b)` and `sub64(a, b)` are `a ± b` modulo 2^64, carried in two
  `M32 = 0xFFFFFFFF` halves. `SIGN` is `INT64_MIN`, spelled
  `(-9223372036854775807 - 1)` because its magnitude is no `int64` literal.
- **128 bits is two halves.** An `int128`, a `uint128` and a 128-bit fixed-point
  value are the pair `[lo, hi]`, each half a 64-bit integer holding that half's
  bits, the low half first — the wire's own order (slot p05-int128-fixed). The
  bit reader and writer already read and write any value wider than 32 bits as
  two groups, the low 32 first (see THE RUNTIME).
- **Floats never cross a bit boundary by conversion.** A `float32` or `float64`
  field's raw bits pass through a `PackedByteArray` scratch (`_scratch`,
  resized to 8): the reader does `encode_u32` / `decode_float` (or
  `encode_s64` / `decode_double`), so a pattern's bits never pass through a
  float on their way in. A `float32` read answers a GDScript float (a double):
  every finite `float32`, the subnormals and `-0.0` included, is exact in a
  double. A non-finite pattern — an exponent of all ones — is refused as
  `non_finite_float` on both sides. A `write_float` hands the value to the
  scratch's `encode_float`, which rounds to nearest `float32`; that is exact
  for every value a `float32` field holds, and a value that rounds to an
  infinity is refused. A compressed float (slot p04-floats-compressed) is
  rounded to `float32` at each step of its arithmetic, never once at the end.
- **Writers refuse in every build.** GDScript has no debug-only assert idiom, so
  a writer that meets a value its declaration does not admit — off its range,
  wider than its bits, a non-finite float — refuses with `false`, writes
  nothing and latches the misuse in `reason` (`docs/rulings.json`
  `write-refusal`; [PORTING.md](PORTING.md), "Two rules every port holds").
- **Literals.** `IntLit` / `IntLit64` render a 64-bit pattern as GDScript's
  signed `int`; `INT64_MIN` is the expression above. `FloatLit` renders a
  finite double in its shortest round-trip digits, always with a decimal point
  or an exponent so it parses as a float, never an int.

The wire format itself is the shared bit stream
(`third_party/serialize.py/STANDARD.md`, format 2.0; [PACKET-WIRE-ALGORITHM.md](PACKET-WIRE-ALGORITHM.md)).

## THE SLOTS

The port is finished in 36 slots, the same IDs in every language the fleet
ports. Each slot owns exactly three files, pre-wired at the foundation:

```
internal/codegen/gdscript/slot_<slot>.go         its Carrier (codegen)
internal/codegen/gdscript/runtime/slot_<slot>.gd its runtime, in the
                                                 dispatch table
                                                 runtime/schema_slots.gd
internal/codegen/gdscript/slot_<slot>_test.go    TestSlot_GDScript_<Slot>
                                                 and its NegativeControl
```

A `Carrier` is what one slot carries, every member optional: `Codecs` (the
packet field codecs by construct key, `FieldKey` / `ArrayKey`), `Decl` (a
packet declaration the slot owns: const, enum, flags, union), `File` (called
once at the end of each packet module), `Table` (the table field shapes by
construct key, `TableFieldKeys`) and `TableFile` (called once at the end of the
unit's table module: the place a form, a text form or a view emits its API).

At the foundation every slot function answers `errUnported` — `unimplemented:
<slot>` — and every slot runtime answers `Refused("unimplemented: <slot>")`, so
a unit that uses a construct whose slot has not landed is refused by name,
naming the slot, never generated wrong. The `keySlot` table routes every
construct key the foundation does not carry to the slot that carries it; the
foundation itself carries `type`, `table`, `bool` and the bare unsigned
integers, packet and table. Slots t18..t22 and f01..f06 carry no generation
key: they are runtime surfaces (widening, retain-unknown, the message form,
the text forms) and forms (fixed, block, cook, the view, the cards table)
whose API a landed slot adds through `Carrier.TableFile`.

The 36 hyphenated `slot_<slot>` stubs stand in `runtime/schema_slots.gd`, the
slot dispatch table every slot's runtime is preloaded under its own ID; the
Form-1 frame dispatches a table field to the slot its descriptor names, and
the conformance runner gathers each slot's `vector_ops`. Foundation-owned: a
card never edits it.

| surface | slots |
|---|---|
| packet | p01-const-enum-flags, p02-int-bits, p03-ranged-int, p04-floats-compressed, p05-int128-fixed, p06-strings-bytes, p07-packet-arrays, p08-packet-structs-unions |
| table | t01-table-scalars, t02-table-floats, t03-table-int128-fixed, t04-table-strings-bytes, t05-table-blobs, t06-table-by-value-pointers, t07-table-fixed-counted-arrays, t08-table-unbounded-lists, t09-table-pointer-lists, t10-table-keyed-arrays, t11-table-maps, t12-table-optionals, t13-table-unions-table-arms, t14-table-unions-any-arm, t15-table-packet-types, t16-table-64bit-id-vocab, t17-table-defaults-renames, t18-table-widening-evolution, t19-table-retain-unknown, t20-table-message-form, t21-table-json-read, t22-table-json-write |
| fixed | f01-fixed-form-core, f02-fixed-form-evolution, f03-block-form, f04-cook-form, f05-reflection-descriptors, f06-cards-table |

A card fills one slot's three files and edits nothing else; the tables above
route to them and are never edited by a card.

## THE RUNTIME

`runtime/*.gd` is embedded by glob (`go:embed runtime/*.gd`) and emitted beside
the generated modules under its own names. Every runtime file is
`schema_<name>.gd`, so no schema file can take one: a schema file whose base
starts with `schema_` is refused by name. A generated module preloads its
runtime by a relative path, so the runtime resolves beside the module wherever
the project is staged.

| file | what it is |
|---|---|
| `schema_bit_reader.gd` | the packet bit reader: bits least significant first, a value wider than 32 bits in two groups (low 32 first), and a terminal refusal — the first reason is kept, every later read refuses too and answers the zero of its kind |
| `schema_bit_writer.gd` | the packet bit writer: bits packed LSB-first into a scratch word, flushed a byte at a time; a refusal in every build latches `failed` and `reason` |
| `schema_result.gd` | the result every entry point answers: `ok(value)`, `Refused(reason)` or `InvalidValue(reason)`. Nothing in the runtime throws; GDScript has no exceptions, and a refusal is a value |
| `schema_slots.gd` | the slot dispatch table (THE SLOTS) |
| `schema_table_wire.gd` | the table wire's byte primitives: little-endian, unaligned, canonical unsigned LEB128, one fixed-width number (the id table's u64 entry count), and the reader's `narrow`/`restore` limit discipline (never a sub-view) |
| `schema_table_frame.gd` | the table forms' frames: the form byte, the Form-1 body loop with its zero terminator, the id table located from the end, the unknown-field skip, the Form-3 header; it dispatches each field to the slot its descriptor names |
| `schema_utf8.gd` | strict UTF-8 (Unicode Table 3-7): every overlong form, surrogate, code point past U+10FFFF, truncated sequence, stray continuation and never-used byte refused, a zero byte refused first as its own rule; nothing is normalized |
| `schema_load_report.gd` | the load report: what an accepted load stepped over, not damage — `unknown` fields, `unknown_variant` enum references, and per-slot counters |

The bit reader refuses for one of the closed list of format 2.0 reasons —
`past_end`, `value_out_of_range`, `nonzero_padding`, `trailing_data`,
`non_finite_float`, `invalid_utf8`, `embedded_nul`, `non_canonical`,
`rejected` — and the refusal is terminal: the first reason is kept, every
later read refuses too, consumes nothing and answers the zero of its kind. A
read never throws on hostile bytes; the caller checks `failed` after the reads
whose value it stores, so a refused scalar never reaches its destination. The
writer carries the same unsigned 64-bit helpers (`ult`, `add64`, `sub64`,
`bit_length`) so a writer needs no reader.

The packet wire's `read_end` refuses a whole byte left over as `trailing_data`
and non-zero unused bits in the final byte as `nonzero_padding`. The table
wire is not the packet wire: it is byte-oriented, and its reader's `skip`
steps over an unknown field's payload by its kind, and its `leb` refuses a
tenth byte above 1 and a non-minimal spelling as `wire_damaged`.

## THE HARNESS

`internal/codegen/gdscript/gdscriptrun` is the test helper every GDScript test
shares. It runs one GDScript program headless under the pinned Godot **4.7.2**
(`gdscriptrun.Version`), in a project staged in `t.TempDir()`: the generated
files and the runtime beside them (the unit's own directory, so a module
preloads its runtime by a relative path), the program as `main.gd`, and the
test's inputs as files under `inputs/`, which the program reads with
`FileAccess`.

The run is `godot --headless --no-header --path <dir> --script res://main.gd`
with `dir` as the working directory. `HOME`, `XDG_DATA_HOME`, `XDG_CONFIG_HOME`
and `XDG_CACHE_HOME` all point at a scratch directory `<dir>/.home`, so Godot
writes its user data and editor settings nowhere but the test's own temp tree;
the existing `HOME` and XDG variables are scrubbed from the inherited
environment, and no network is used. The engine resolves as `$GODOT` when set,
else `godot` on `PATH`; a run that does not resolve fails the test by name,
never skips.

`main.gd` must `extends SceneTree` and call `quit(code)` — a program reports
one line per answer on stdout and `quit(1)` on a failure, `quit(0)` on success.
The helper fails the test on a nonzero exit, on a Godot `SCRIPT ERROR`, a
`Parse Error` or an `ERROR:`/`USER ERROR` anywhere on stderr, and on a run
past its 60-second timeout. Because Godot exits 0 after a script error in a
`--script` run, the stderr stream — not the exit status — is the verdict.

The foundation's Go-only tests (`foundation_test.go`) run in every
`go test ./...`; the Godot tests (`foundation_godot_test.go`) sit behind the
`schema_leg_gdscript` tag and run with

```
go test -tags schema_leg_gdscript -count=1 -skip '^TestSlot_' ./internal/codegen/gdscript/...
```

Three probes hold the foundation. `TestGDScriptSerializeVectors` runs the
shared serialize conformance corpus (`third_party/serialize.py/conformance`,
STANDARD.md format 2.0) through `testdata/vectors.gd`: every operation the
foundation carries must pass every vector, and the operations a slot carries
report `PENDING` until it lands. `TestGDScriptPacketFoundationProbe` writes two
`Header` values of `testdata/probe`, reads each golden back and re-writes it,
and refuses a short packet, a trailing byte and a wrong `const` by name,
against an independent LSB-first bit-packing oracle in the test.
`TestGDScriptTableFoundationProbe` saves `testdata/tprobe`'s `Gauge` over the
Form-1 frame, loads the Go engine's bytes (`internal/tablewire`), steps over a
newer writer's unknown field and counts it, and refuses an unknown form byte
and a truncated file.

## NAMES

A schema type is an inner class under its own name and a field a member under
its own; `snake_case` is GDScript's own member style, so a generated value
reads like an engine object. The language's keywords are refused by the
checker from GDScript's row of the one reserved-word table ([SPEC.md](SPEC.md)
§4.6; `internal/check/reserved_gdscript.go`, behind the tag). Two collisions
are the emitter's, because no checker row could hold them without refusing the
corpus for every other target:

- a CLASS whose name is a Godot global — a built-in Variant type, a native
  class or a singleton (`Input`, `Node`, `Vector3`, ...) — would hide it, which
  GDScript refuses; such a class takes a trailing underscore (`Input_`). The
  functions keep the schema name (`NewInput`, `ReadInput`).
- a MEMBER whose name is a method or property of `Object` or `RefCounted`
  (`get`, `set`, `free`, ...) would shadow it; it takes a trailing underscore.

`ClassName` and `MemberName` apply the two rules against the foundation's
`godotGlobals` list (the built-in Variant types, the global scopes and
singletons, and the native classes a game schema is likely to name) and its
`objectMembers` list (the `Object` and `RefCounted` methods, properties and
virtuals). The card `gdscript-native-names` completes `godotGlobals` from the
pinned engine's ClassDB in a new file that calls `AddGodotGlobals` from its
`init`.

## THE TABLE SURFACE

A unit that declares tables gets one more module, `<Package>Tables.gd`. Per
table it emits an inner class holding every field at its default, its
`DESCRIPTOR` — the table as data, which `runtime/schema_table_frame.gd` walks:
the frame owns the form byte, the body loop, the id table and the skip, and
dispatches each field to the slot the descriptor names — plus `New<T>`,
`Load<T>` and `Save<T>` over Form 1, and `LoadFixed<T>`/`SaveFixed<T>` over
Form 3's header, which hand the body to slot f01. The descriptor is the codec:
a slot's table shape adds the descriptor facts its runtime needs, never
generated code per table.

A `TableCodec` is one table field shape's storage and descriptor: `Type` (the
member's GDScript static type, `""` for untyped), `Default` (a fresh value's
member, [SPEC.md](SPEC.md) §5) and `Desc` (extra descriptor entries as
`"key": value` dictionary source). `TableFieldKeys` names every table construct
key a field uses — its framing's (map, list, keyed or fixed/counted array,
optional, pointer, blob), its element's or own kind's, and its declaration
facts (a default, `| required`, `was`) — the FIRST key being the shape that
owns the field. A descriptor is `{ "name", "id", "fixed", "class", "fields":
[fd...], "by_id": {id: i} }`, and each `fd` is `{ "name", "member", "id",
"kind", "slot", "default" }` plus whatever its slot's codec adds.

The foundation's own table shapes are `bool` (kind 1) and the bare unsigned
integers (kinds 6..9, `table:uint`), which the frame loads and saves directly;
every other shape belongs to one of the table slots (t01..t17), and the
runtime surfaces the frame reaches past a landed slot (`slot_ready`, the
widening path, the id-vocabulary check, the fixed form) belong to t16..t22 and
f01..f06.
