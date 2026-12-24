# schema — specification

> **Conformance:** the test cases a correct implementation must pass, and how they are run and judged, are the normative [conformance addendum](SPEC-CONFORMANCE.md).

This document is the normative reference for the schema language, its wire
encodings, and the code its compiler generates. Where the compiler and this
document disagree, one of them is a bug (see VERSIONING.md).

## 1. What schema is

**schema** is a small language for describing bitpacked network data, and a
compiler — written in Go — that translates `*.schema` files into generated
source code in C, C++, C# (modern), C# (unity), Dart, Elixir, Go, Goose, Java,
JavaScript, Lobster, Lua, Luau, Moo, Python, Ruby, Rust and Squirrel. The
default build leaves Moo out: `--lang moo` needs a compiler built with
`-tags schema_leg_moo`. Every target but Dart, Elixir and Java
reads and writes through a serialize-family runtime library; those three carry
the bit reader and writer in the generated code itself and need nothing but
their own toolchain:

| target | runtime library |
|---|---|
| C | [serialize.c](https://github.com/mas-bandwidth/serialize.c) |
| C++ | [serialize](https://github.com/mas-bandwidth/serialize) |
| C# (modern) | [serialize.cs](https://github.com/mas-bandwidth/serialize.cs) |
| C# (unity) | [serialize.cs](https://github.com/mas-bandwidth/serialize.cs) ([UNITY.md](UNITY.md)) |
| Dart | none — the generated code is self-contained |
| Elixir | none — the generated code is self-contained |
| Go | [serialize.go](https://github.com/mas-bandwidth/serialize.go) |
| Goose | [serialize.goose](https://github.com/mas-bandwidth/serialize.goose), vendored at `internal/codegen/goose/runtime/` and emitted beside the generated modules |
| Java | none — the generated code is self-contained |
| JavaScript | [serialize.js](https://github.com/mas-bandwidth/serialize.js) |
| Rust | [serialize.rs](https://github.com/mas-bandwidth/serialize.rs) |
| Lobster | [serialize.lobster](https://github.com/mas-bandwidth/serialize.lobster) |
| Lua | [serialize.lua](https://github.com/mas-bandwidth/serialize.lua) |
| Luau | [serialize.luau](https://github.com/mas-bandwidth/serialize.luau) |
| Moo | [serialize.moo](https://github.com/mas-bandwidth/serialize.moo), vendored at `internal/codegen/moo/runtime/` and emitted beside the generated modules |
| Python | [serialize.py](https://github.com/mas-bandwidth/serialize.py), vendored at `internal/codegen/python/runtime/` and shipped inside each generated package |
| Ruby | [serialize.rb](https://github.com/mas-bandwidth/serialize.rb), vendored at `internal/codegen/ruby/runtime/` and shipped inside each generated package |
| Squirrel | [serialize.nut](https://github.com/mas-bandwidth/serialize.nut) |

The runtimes are bit-for-bit wire compatible, pinned in CI with shared golden
bytes, and the self-contained targets are held to the same goldens. schema
inherits that foundation: **a type serialized by generated code in any
target language decodes identically in the others.**

The idea is extracted from
[serialize.modern](https://github.com/mas-bandwidth/serialize.modern)'s
compile-time schema language, which proved that a schema that sees the packet
as a type can generate radically faster serialization than a runtime stream
while holding wire compatibility to the byte. What a template-metaprogramming
host cannot escape is that the metaprogram re-runs inside every consumer's
C++ compiler, requires C++23, and can only ever emit C++. schema moves the
same computation into an external compiler: run once, at code-generation
time, emitting for every platform, with zero compile-time tax on the
consumer.

### Goals

1. **One source of truth for a protocol.** Types and their wire encoding are
   defined once, in `*.schema` files; read and write code is generated for
   every target language.
2. **Minimal generated code.** Separate, straight-line read and write
   functions per type — the code a careful expert would hand-write against
   each serialize library — with no runtime schema interpretation, no
   reflection, and no `IsWriting` branching.
3. **Byte-identical wire output across all targets**, enforced by a
   conformance matrix in CI, with classic serialize as the oracle. The
   generated readers also agree on what they **reject** — acceptance is part
   of the wire contract.
4. **Compile-time cost near zero for consumers.** Generated code is plain
   source; the C++ target requires only what classic serialize requires.
5. **Errors a person can act on.** Every diagnostic carries file:line:column
   and names the fix.

**Scope (v1).** schema fully defines the generated code for constants, enums,
flags, types and unions — a pure data contract with zero protocol
conventions. Delta serialization is out of scope for v1.

### Non-goals (v1)

- **No wire-format versioning on the TYPE wire.** Versioning here is by
  protocol id, deliberately (§3): hardcoded structs, one id, same-or-refuse.
  Data that must outlive the build that wrote it belongs to the other wire —
  `table` declarations, versioned in-wire by field id, where any reader reads
  any data and the differences are reported rather than fatal
  (SPEC-TABLES.md). This document specifies the type wire; the two share one
  language, one unit and one compiler, and nothing else.
- **No unbounded collections ON THIS WIRE.** Everything the TYPE wire carries
  has a declared bound, as everywhere in the serialize family, and a `type`
  body refuses the unbounded spellings by name. The table wire, whose readers
  own their own allocation, carries an unbounded `map` and an unbounded `[]T`
  in a `table` body only (SPEC-TABLES.md §2.8, §2.9); neither is reachable
  from a packet, because neither may be declared in a `type`.
- **No annotation of existing hand-written types.** schema owns the types it
  serializes and generates them (§6); the `cpp_native` mapping (§4.2) lets
  hand-written types derive *from* generated ones, never the reverse.
- **No imports across compilation units.** One unit, one package, all files
  compiled together (§3.2).
- **No self-describing wire data.** The wire stays an unattributed bit
  stream; all knowledge lives in the generated code on both ends.
- **Relative integers are out of scope by decision:** `serialize_int_relative`
  belongs to the delta layer, which is replicant's and serialize.pro's, not
  schema's (§4.10).

The grammar must not claim syntax reserved for planned language passes:
`packet`, `delta`, `baseline` and `index` are usable as ordinary names today
but are earmarked for future constructs and must not be given other meanings.

## 2. The name and the files

The language is called **schema**. Schema files use the `.schema` extension,
named in UpperCamelCase after their contents.

The conventional file layout is aspect-oriented — `Constants.schema`,
`Enums.schema`, `Types.schema`, `Wire.schema` — one aspect per file. This is a convention the corpus and documentation follow and
`schemafmt` respects, never compiler-enforced; cross-file resolution is
order-free (§3.2), so the layout carries no semantic weight.

## 3. Versioning: the protocol id

**Only two sides holding the same protocol id can talk. There is no
versioning overhead on the wire, no optional-field tags, no evolution
machinery.** This is the serialize-family model: for realtime network data,
client and server ensure they are at the same protocol version before they
exchange a byte, which radically simplifies everything downstream.

**The protocol id is a hash of the schema's wire shape.** The compiler
computes it; nobody maintains it by hand; two sides with different wire
formats cannot accidentally claim compatibility.

### 3.1 The hash

**The id is the low 64 bits of SHA-256 — the final 8 bytes of the digest,
interpreted big-endian — over the unit's wire shape projection**
(`ir.WireProjection`, printable with `schema projection`): a canonical text
listing exactly the facts that determine the bytes on the wire, and nothing
else.

**Why a projection, and not the source text or the IR.** A source-text hash
is safe in the only direction that matters — it can produce a spurious
MISMATCH (peers refuse to talk when they could) but never a spurious MATCH
(peers agree when their bytes differ) — but it moves the id for a comment, a
renamed file, or an edit that costs zero wire bits, and each of those buys a
coordinated redeploy for nothing. Hashing the IR structs directly would fix
the churn and introduce the dangerous direction: any wire-affecting fact the
walk forgot becomes two incompatible builds shaking hands. The projection is
TEXT: what the id depends on can be printed, read and diffed, and a fact
missing from it is a review question rather than an implementation detail.
**The compiler reads one comment kind** — §4.1's `///` doc block — and
the projection is exactly why that is safe: a source-text hash would have
turned every edit to an author's prose into a coordinated redeploy, while a
projection carries the facts the bytes depend on and a doc comment is not
one of them (Excluded, below).

**Included — each fact moves the wire, for every declaration the closure
below carries:** the package; every type's field order; field NAMES; type
kind, width and signedness; declared bounds; array kind and bounds;
string/bytes capacity; float range, resolution and step count; fixed
`I` and `F`; specified defaults (both ends must agree on the value a
constructor materializes — untaken branches read as ZEROS, never
defaults, per §5);
branch structure; `const`/`reserved`/`align` items; enum max and storage
bits; **every enum's variant names in declaration order**; flags wire bits
and **every flags declaration's variant names in declaration order**; union
arm order and count, **every arm's NAME in declaration order**, and each
ARM's OWN FIELD FACTS. The tag is positional and the arm is the wire (§4.8),
so an arm contributes what a field of its type contributes, and an arm with
no payload contributes that it has none. The
projection also carries FROZEN tokens — `table=false message=false` on
every type line and `round=nearest` on every compressed-float field line —
kept so the refusals of §4.11 moved no id; dropping one is a
`ProjectionVersion` bump. **`column` is a token RESERVED BY NAME and emitted
nowhere** (§4.11), so no id moves for it either.

**Why the names, when the ordinal is the wire.** An enum value rides as its
declaration ordinal, a flags variant as its bit position, a union arm as its
tag, so a REORDER changes what every stored ordinal, every set bit and every
tag means while the shape — the count, the storage, the mask width, the
payload types — stays exactly where it was. The ordered names are the only
record of which ordinal means what; without them the two builds either side
of an alphabetized enum hold one id and read each other's values as the wrong
variant, which is the spurious MATCH this projection exists to refuse. A
union's arm names are load-bearing in one shape the payload types cannot
describe: two arms of the SAME payload type reorder with every projected type
unmoved, and tag 1 then means one arm on one build and the other on the
other. The consequence throughout is that a RENAME moves the id too, since
order is spelled in names and nothing else. That is the price and it is free:
both sides of a connection redeploy together, so the rename buys the redeploy
that was already happening.

**Excluded — each has no effect on the bytes:** comments and whitespace, DOC
comments among them (§4.1); file names, file layout and declaration order;
`const` declarations (their values are already resolved into the bounds
above); TAGS, wherever they are written — on a declaration, a field, a
variant or an arm (§4.2) — and native-type attributes. The two exclusions
that carry a promise are the last: a doc comment and a tag are metadata a
tool reads, never a fact a codec reads, so annotating a shipped schema costs
no redeploy and is safe to do at any time.

**A union with a `table` arm is excluded WHOLE**, as the table itself is. A
table has no packet wire, so an arm that names one has no packet encoding to
project (SPEC-TABLES.md §2.6).

**Also excluded: a declaration no `type` REACHES.** The projection is the
CLOSURE over the unit's `type` declarations, not a listing of the unit.
**Every `type` is a root**, because the language has no way to say which types
go on a wire. A `type` is a struct and its codec, every one of them is
emitted, and any of them may be handed to a writer, so scoping the ROOTS by
use would be the dangerous direction, and an unused helper type projects like
a used one. **An `enum` or a `union` the walk never reaches is not in the
projection**, so a declaration only `table` bodies reach contributes nothing to
this id. `flags` is the one vocabulary held out of the rule, and it projects
whether a `type` reaches it or not.

**THE EDGES, ENUMERATED, because the walk is the whole of what this rests
on.** A declaration is reached when a `type`'s own facts reach it by any of
these, and the list is exhaustive rather than illustrative:

1. **A field's named TYPE**: a `type`, an `enum`, a `union` or a `flags`
   declaration a field line names, in any spelling, `T`, `?T` or `*T`.
2. **An array's ELEMENT type**, which is the same set one level in.
3. **An array's BOUND, where the bound names an enum**. `[E.Max]T` puts
   `E`'s VARIANT COUNT in the extent, so an enum reached by nothing but a
   bound still sets how many elements ride, and a variant added to it moves
   packet bytes. This is the edge a walk that followed only types would
   miss, and missing it is the spurious MATCH.
4. **A keyed array's KEY enum**, `[E]T`. In a `type` body the spelling
   lowers to the positional `[E.Max]T` (SPEC-TABLES.md §2.4), so the key
   enum is an extent by another name and the third edge's reason is its
   reason. **The key vocabulary's identity is not part of the id**: the
   array's own line projects the extent and never the name of the enum that
   set it, so where `Team { Red, Blue }` and `Axis { East, West }` are both
   reached by other fields, `[Team]uint8`, `[Axis]uint8` and `[2]uint8` are
   one layout and one protocol id. A keyed array on this wire carries
   positions, not names, and a rekey renames them exactly as renaming a
   field does: bytes written as `Red = 11, Blue = 22` read as `East = 11,
   West = 22`. The id stays, by ruling, and `schema check` is what reports
   the rekey: a tables baseline records every packet keyed array's key enum
   and slot names, and refuses a swap that renames a slot under the same
   layout (SPEC-TABLES.md §18.1). For SAVED data the table wire keys a slot
   by its variant's name, and a tables baseline refuses the rekey there too
   (SPEC-TABLES.md §18.2).
5. **A CONSTANT's value expression, where a BOUND names the constant**,
   followed through to what it names. A `const` declaration does not
   project, because its value is already resolved into the bound that does,
   so the walk has to reach the enum BEHIND a `const N = E.Max` exactly as
   it reaches one spelled at the bound. **The rule this edge follows is that
   AN EXTENT REACHES AND A VALUE FOLDS.** An array bound reaches its enum,
   because the enum sets how many elements ride and what slot `i` means. A
   range, a size or a default expression folds to a number that is already
   in the projection text, so it reaches nothing: the number it folded to is
   what the id is over, and the name it folded from decides no wire byte.
6. **A UNION ARM's payload type, and the arm's own field facts**, which
   re-enter the list at 1.
7. **The members of BOTH SIDES of a branch**, which re-enter the list at 1.
   An untaken branch's members are wire facts (§4.4), so an `else` body
   reaches what a `then` body does.
8. **Every item of a `type` the walk has reached**, transitively, which is
   what makes it a closure rather than one step.

**Why `flags` projects unconditionally, and it is the ONE exception.** A
flags mask is the table wire's one POSITIONAL vocabulary (SPEC-TABLES.md §3):
a variant's identity is its bit, an insert or a reorder remaps every stored
file, and no read report can see it, which makes it the second member of the
silent class (SPEC-TABLES.md §4.1). **Stated as the narrowing it is: this one
line narrows the reachability rule, because `flags` is the only vocabulary a
table cannot report a move in, the committed baseline is only a COMPILE-TIME
guard and a studio may not have one, and the protocol id is the only RUNTIME
frame that refuses two peers holding different bit assignments before they
exchange table data over one connection.** Content never rides in a flags
declaration, because sixty-four bits is the ceiling and the law is append at
the end, so the case this scoping exists for, a content enum of item kinds,
quests or achievements growing weekly, cannot arise in one. The other
positional vocabulary a table could have had is gone rather than excepted:
a positional array whose bound folds from an enum is REFUSED BY NAME in a
table body and a union arm, and the same array held by a `type` a table
closure reaches is ruled on schema#606, by that refusal or by a keyed wire
(SPEC-TABLES.md §2.4, §11), so
`[E]T` is the table form and an enum a table reaches moves no slot when it
changes. Flags is therefore the whole of the exception, and there is no
second.

**What reachability does not change is what the projection MEANS.** The
contract is that two units rendering one projection produce the same packet
bytes, and an unreachable declaration produces no packet byte by construction,
so the closure preserves it exactly. What moves is the other direction, the
spurious MISMATCH: two units whose packet halves are identical and whose table
halves differ now hold one id, which is correct.

**THE NEGATIVE CONTROL IS SEVEN ISOLABLE CASES**, one for every edge kind a
case can isolate, and that is what the obligation costs. A missed edge is the
dangerous direction, a declaration a packet byte reaches that the walk does
not, which is two incompatible builds shaking hands, so a single control over a
single edge proves nothing about the rest. Each case is a unit in which one
declaration is reachable ONLY through that edge kind, edited so that packet
bytes move, with `internal/check/projection_test.go`'s "an edit that moves
bytes must move the id" leg required to go red when that edge is removed from
the walk: an enum named only as a field type (edge 1), one named only as an
array element (2), one named only by an `[E.Max]` bound (3), one named only as
an `[E]T` key (4), one named only through a `const` (5), one named only inside
an `else` body (7), and one named only through a `type` two steps away (8).

**EDGE 6 CANNOT BE ISOLATED, and the reason is structural rather than a gap in
the cases.** Every payload in a union in a `type` body names a declared `type`
(§4.8); a payload-free arm has no declaration to descend into. Every `type`
declaration is a ROOT of the walk, so a projected union's ARM PAYLOAD IS A ROOT
BY CONSTRUCTION and is in the closure
before the arm is ever walked. No unit can therefore hold a declaration
reachable only through the arm descent, and removing that descent moves no id,
which is to say a control over it could not go red. The descent is implemented
because the rule is the rule. **What holds edge 6 instead is the ARM-EDIT
PAIR**, `TestUnionOutsideTheClosureMovesNoId`: every arm edit a union inside
the closure can express moves the id, and every arm edit a union no `type`
reaches can express moves none. That pair is the obligation edge 6 owes, and it
is required to go red the same way.

**The projection carries two version lines.** `ProjectionVersion` rides the
first, so a change to the RENDERING moves every id deliberately and visibly
rather than silently. `WireLaw` rides the second, and it is the CODEC LAW's
version: the compiler's own rules for turning a value into bytes and bytes
back into a value, which the rendering cannot see. **Any compiler change that
can alter, for the same schema and the same values, the encoded bytes, the
inputs accepted, the reads rejected, the defaults materialized, or a numeric
conversion bumps `WireLaw`, and every protocol id in existence moves with
it** — in a minor release, announced first. The invariant the line exists to
hold: no generated byte and no read decision may change for the same schema
and input without the protocol id changing. Generated files carry the id
alone, so a bump costs no per-release churn in the tree.

`WireLaw` `2` applies construction defaults whenever a packet union payload
is selected, including repeated tags during decoding (§4.8). This changes
the resulting storage values while preserving the packet field encodings.

**The property, tested in both directions**
(`internal/check/projection_test.go`): an edit that moves no bytes must not
move the id, and an edit that moves bytes must. The second is the one that
must never regress.

**The reachability scoping is what `ProjectionVersion` `3` carries**, and it
cost the bump's one deliberate, visible move of every id in existence. Nothing
else moved with it: the closure preserves the contract exactly, so a unit whose
declarations are all reached renders the same facts under `3` that it did under
`2`, in the same order, under a new first line.

### 3.2 The unit

A compilation unit is a set of `*.schema` files compiled together (one
directory by default). **Exactly one `package` per unit** — a mismatch is an
error; `package` appears once per file, as its first declaration. Names
resolve across all files in the unit — a declaration may sit in any file, in
any order, with no semantic effect. One id per unit, exposed as a constant
(`ProtocolId` / `PROTOCOL_ID`) and printed by `schema id`.

The id depends on the projection's facts (§3.1) and nothing else.
Consequences, in both directions:

- **Every declaration a `type` REACHES contributes, and every `flags`
  declaration contributes whether reached or not** (§3.1). An unused helper
  TYPE still moves the id, because every `type` is a root. An `enum` or a
  `union` only `table` bodies reach does not. **The content enum is the case
  the rule exists for.** The README's promise is that one system does packets,
  saves, config and assets, so a game takes that promise up by keeping all
  four in one unit, and under a projection that listed the unit every item
  kind, quest or achievement added to an enum only tables read bought a
  coordinated redeploy of both ends for a byte no packet carries. It fails
  safe still: an unreachable declaration produces no packet byte, so two units
  holding one id under this rule write the same packet bytes exactly as they
  did under the old one.
- **What still moves it, in one list.** Any edit to a `type`, which is a field
  added, removed, reordered, renamed or retyped, a bound, a capacity, a
  default, a branch, or a `const`, `reserved` or `align` item. A `type` added
  or removed. Any edit to an `enum` or `union` declaration the closure
  carries, a variant or arm reordered or RENAMED included, because that order
  is spelled in names and nothing else (§3.1). Any edit to any `flags`
  declaration. And an edit that moves REACHABILITY itself, since removing the
  last type-side use of an enum takes its lines out of the projection and
  adding the first puts them back. A reachability move never arrives alone,
  because the use that moved is a `type` edit in the same commit, so it costs
  no id move that was not owed already.
- **What scoping OPENED, read against the silent class.** The four edits the
  table wire cannot report (SPEC-TABLES.md §4.1) gain no fifth member, and the
  claim rests on two facts rather than on inspection. **One: a table has
  exactly one positional vocabulary, and it is `flags`.** No positional
  enum-bound array rides anywhere a table closure reaches: the refusal names
  a table body and a union arm, and the `type`-held case is ruled on
  schema#606, whose two answers both leave that claim standing
  (SPEC-TABLES.md §2.4, §11).
  So an enum a
  table reaches is read by variant name at every site and a variant inserted,
  removed or reordered moves no stored slot. **Two: `flags` is held in this
  projection** (§3.1), so the one vocabulary whose move a table cannot report
  is the one the connect gate still refuses. Reachability itself moves no
  byte, no kind and no counter, so it cannot author a silent edit of its own.
- **NOTHING IS MISDECODED, and the reason is the table wire and not this id.**
  A field, an enum variant, a union arm and a table are identified on the
  table wire by the hash of their name (SPEC-TABLES.md §5), so a variant
  reordered reads back as itself, a variant renamed or removed reads `None`
  and counts `unknown`, and a retyped field is a counted kind mismatch. That
  promise was never the protocol id's to keep, and scoping makes the division
  explicit: the connect gate holds the PACKET wire, whose bytes say nothing
  about themselves, and the table wire holds itself. `flags` is the single
  place where the table wire cannot, which is why it did not move.
- **What scoping does REMOVE is an incidental guard, and the page says so.** A
  declaration both wires shared was covered by the connect gate as a side
  effect, so two peers whose table-only vocabularies disagreed refused each
  other before they exchanged a byte. They now connect, correctly, and a
  table-only vocabulary is guarded by the tables baseline and the build
  version instead. **Nothing that left this id left the BUILD VERSION**:
  §20.4 lists an enum, flags or union variant edit as its own mover, and the
  cook projection carries every such declaration's variant names and bit
  positions in a block of its own (SPEC-TABLES.md §20.2), so a cook written
  before the edit still refuses to open after it.
- **File layout, declaration order across files, comments and whitespace move
  nothing.** Variant order inside an enum or a flags declaration is not
  declaration order in this sense: it is the wire, and it moves the id (§3.1).
- **Adding a target language never moves the id**, and a compiler upgrade
  moves it only through a deliberate `ProjectionVersion` or `WireLaw` bump.
  The corollary is a real obligation on the compiler: the same schema must
  produce the same wire across compiler versions, which is what the second
  line holds. The conformance corpus's golden wire bytes
  pin every construct's encoding permanently, and a compiler change that
  breaks a wire golden is a stop-the-line event, never a quiet fix (§7.2).

`reserved(bits)` fields remain useful *within* a protocol id — not to dodge
redeploys (claiming reserved bits moves the id like any other wire-shape
change), but to keep packet sizes and layout budgets stable while a protocol
grows into space already paid for.

Whether the id travels on the wire (a connect token, a `const` field, out of
band) is the application's choice — netcode-style stacks already carry one.

**The protocol id is the type wire's id and NOTHING else, and the boundary
is worth stating from this side too.** `table` declarations (SPEC-TABLES.md)
never enter the projection, so no table edit can move this id and no table
edit forces a lockstep redeploy. What a table edit moves instead is the unit's
BUILD VERSION (SPEC-TABLES.md §20) — the design's OTHER id, one digest over
every fact a cooked asset's bytes depend on, this id among them, and the key
a cooked asset is stored under. So a type edit moves both ids and a table edit
moves only that one. Peers connect on equal protocol ids and may differ in
build version; a build version never gates a connection, and it is derived
from this projection rather than carried in it.

## 4. The language

### 4.1 Lexical structure

- **Encoding:** UTF-8 source; a UTF-8 BOM is rejected at parse. `//` line
  comments and `/* */` block comments (non-nesting). Comments are invisible
  to code generation and preserved by `schemafmt` — with the one exception
  below, the `///` DOC comment, which is the only comment the compiler reads
  and the only one an author opts into.
- **Doc comments are OPT-IN, and the marker is `///`.** A DOC COMMENT is a
  contiguous run of `///` lines, each carrying nothing but the comment, whose
  last line immediately precedes a declaration, a field, an enum or flags
  variant, or a union arm. **A `//` block above the same item stays an
  ordinary comment and never reaches a descriptor**, and that is the whole
  reason the marker exists: a schema tree is full of working notes written
  directly above things — above a declaration, a field, a variant or an
  arm, throughout this repo's own corpus — and under an
  implicit rule every one of them would become a descriptor string, a comment
  in every generated language, and read-only data in the binary of every game
  that links the table headers (SPEC-TABLES.md §8.1). What a build carries is
  what an author asked it to carry. The marker costs the language nothing:
  `///` is a `//` line by ordinary lexing, so a reader that does not know the
  rule sees a comment, and `schemafmt` and every editor already treat it as
  one. A `/* */` block is never a doc comment in any spelling.
- **Every `///` line is part of a doc comment or is REFUSED BY NAME**, and
  that one rule closes every trap at once, because silently dropping an
  author's opt-in is the outcome opt-in exists to prevent. Refused: a `///`
  block above `package`, above a `const( )`, `reserved( )` or `align` item,
  or above a closing brace, none of which has a descriptor row to carry one
  (SPEC-TABLES.md §8) — "nothing here carries a doc comment; write `//`"; a
  `///` block separated from its item by a blank line or by an ordinary `//`
  line — "a doc comment touches the item it documents"; and a `///` that
  TRAILS code on the item's own line, `health int16 /// hp` or one sitting
  past a qualification section (§4.2) — "a doc comment stands on its own line
  above the item". Each is a diagnostic naming the spelling that works, and
  `//` is always that spelling.
- **The doc TEXT is the block verbatim, with the marker removed.** Each line
  contributes what follows its `///`, with at most one leading space dropped
  and trailing whitespace dropped; the lines join with a single newline and
  the text ends without one. Nothing else is interpreted — no markup, no
  keywords, no reflow, no escape sequences — so what the author wrote is what
  a tool prints, two leading spaces and an empty line in the middle included.
  The text rides the IR into the `doc` descriptor column (SPEC-TABLES.md
  §8.1, §8.3).
- **There is ONE escaping rule, and it is the string literal's.** The text
  reaches a descriptor column as a string literal, so each target escapes it
  by its own language's rule and by nothing else — a quote, a backslash, and
  the newline that joins the lines are what that rule covers. It reaches
  GENERATED CODE as ordinary LINE comments above the declaration: `//` in
  C++, C, C#, Go, JS and Java, `///` in Rust and Dart. A line comment ends
  where the line does, so a `*/` or a `<` in an author's text needs no rule
  at all — which is why no target emits `/** */` or a `/// <summary>`
  element, and why a C# reader gets the text as comments rather than as XML
  documentation. **Elixir carries the descriptor column alone for a field and
  for a variant** — a struct field and an enum variant have no attribute to
  hang a doc on — and emits `@moduledoc` for a declaration. A `///` line is
  refused by name when its last byte, after trailing spaces, tabs, form
  feeds, vertical tabs and a CRLF's carriage return are dropped, is a
  backslash: in C-family compilers a line comment ending in a backslash
  continues onto the next line and hides the declaration under it, and GCC
  and Clang still splice the line with a form feed or vertical tab between the
  backslash and the newline. A `///` line is refused by name, too, when it
  holds a character some target compiler takes as a line end — a carriage
  return not followed by a newline, U+2028, U+2029 or U+0085 (C# ends a line
  at all four) — or when it is not well-formed UTF-8, because the text reaches
  generated sources that must be.
- **A doc comment moves nothing.** It is excluded from the wire shape
  projection (§3.1) and from the cook projection (SPEC-TABLES.md §20.2), so
  it moves neither the protocol id nor the build version; it enters no
  baseline row (SPEC-TABLES.md §18); and it is not a member of the silent
  class (SPEC-TABLES.md §4.1), because a comment cannot change what a stored
  byte means.
- **Identifiers:** `[A-Za-z_][A-Za-z0-9_]*`. Conventions: type and enum names
  `UpperCamelCase`, enum variants `UpperCamelCase`, fields
  `lower_snake_case`, constants `UpperCamelCase`. The compiler does not
  enforce case; the corpus and all documentation follow it.
- **The register borrows Go's declaration order and scalar names; the brace
  style and layout are the language's own (below).** Types are declared with `type`, not
  `struct`; declarations put the name first, then the type; scalar names are
  Go's (`float32` and `float64`, never `float`/`double`); `if` and `switch`
  take no parentheses; array bounds are a prefix (`[..MaxObjects]ObjectState`);
  there are no semicolons; the canonical formatter is `schemafmt` — one
  style, no options.
- **Integer literals:** decimal, hex (`0x`), binary (`0b`). A decimal
  number never starts with `0` followed by another digit (`010`, `00`,
  `01.5`): C, C++ and Go would read the spelling as octal, so it is refused
  by name wherever a number stands. **Float
  literals** (decimal, with optional fraction and exponent) appear in float
  constants and as float attribute values (`min`/`max`/`resolution` on
  `float32`).
- **Punctuation and operators:** `{ } ( ) [ ] , : = ! ? . .. | + - * / %`
  (maximal munch: `..` wins over `.`). `?` is the OPTIONAL type prefix
  (§4.2's grammar), and it is accepted in a table body only — a `type` body
  refuses one by name (SPEC-TABLES.md §2.3). `|` opens a line's qualification
  section (§4.2, Attributes) and claims the rest of the line — the newline
  or a `//` comment terminates it, and no newline suppression applies after
  `|` or after a `,` inside a qualification. **On a DECLARATION line alone**
  (`enum`, `flags`, `type`, `table`, `fixed table`, `union`) **the `{` that
  opens the body also ends the section**, so the body may open on the
  qualification's own line (`fixed table F | forms = "wire" { v int32 }`);
  the formatter moves it to the next line. On a field, arm, variant or
  constant line nothing but the newline or a `//` comment ends it (a `}`
  closing the enclosing block terminates a field line as it terminates any
  item; on a qualified VARIANT it is refused, below). `<=` is not in the language: a count
  bound is a range literal (`[..N]`, `[A..B]`), never a truncated
  comparison, and the retired `[<= N]` spelling is refused with the
  replacement named.
- **Reserved words:** `package const enum type table map message object if else
  switch case align reserved`, the wire-type keywords `bits bool float32
  float64 string bytes fixed ufixed`, and the integer family `int8
  int16 int32 int64 uint8 uint16 uint32 uint64 int128 uint128` — plus `int`,
  `uint` and `wstring`, reserved so `int` gets a "did you mean int32?"
  diagnostic and `wstring` gets the refusal that names `string` (§4.12)
  instead of a parse error. Reserved words cannot be used as names — except inside an
  `enum` or `flags` body, where a variant name may be any identifier-shaped
  word, a reserved word included, because a variant name is only ever read
  inside its own declaration's body or after `E.` and so never meets a type
  position. The words a variant still may not be are those already refused:
  `None` and `Max` on an enum, `Count` on flags, and any supported language's reserved
  words (SPEC §4.6). Attribute keys
  (`min`, `max`, `resolution`, ...) are contextual — they live only right of
  `|` and are not reserved.
- **Newlines terminate declarations and fields — there are no semicolons,
  like Go.** The newline is a terminator token, suppressed: immediately after
  `{`, `(`, `[`, `,`, `:`, `=`, `else`, and an infix operator; and
  immediately before `)`, `]`, `}`. **Right of `|`, ALL suppression is
  off** — from the pipe to the physical end of line, the newline always
  terminates (that is the no-wrap guarantee of §4.2), and a `/* */` block
  comment is refused there (its swallowed newline would let the section
  silently span lines). Blank lines are insignificant. **The house
  brace style is Allman**: a multi-line block's opening `{` stands on its
  own line, and `else` stands alone between its braces. A one-line
  `{ ... }` group — an inline enum list, a one-line type body — closes on
  its own line and stays whole. The parser reads BOTH placements (a
  line-oriented grammar treats a lone `{` line as the block opener); the
  formatter normalizes to Allman as the one canonical output. This is the
  language's own style, not a borrowed one ("we stop looking like a dialect
  of golang — we're not"). Two consequences make the grammar implementable as written:
  **a closing `}` also terminates the item before it** — in every production
  below, a trailing `NL` is satisfied by an actual newline or by the
  immediately following `}` — and **end-of-file synthesizes a terminator**,
  so a file without a trailing newline still parses. Within an enum or flags
  body a variant is separated from the next by a COMMA or by a NEWLINE. The
  newline earns its place at one line kind: a variant carrying a
  qualification section is terminated by the newline like every other pipe,
  so it is the last variant on its line and no comma can follow it (§4.2).
  **Two lexer rules keep every comma list ever written parsing exactly as it
  did.** A newline immediately AFTER a `,` is suppressed, as it always was;
  and inside a variant list a newline immediately BEFORE a `,` is suppressed
  too, so a list that puts its separators at the head of the line still sees
  one separator rather than two. **A `}` on the same line as a QUALIFIED
  variant is refused by name** — `{ Laser | beam }` draws "a qualified
  variant ends its own line: write the list one variant per line" — because
  the pipe claims the rest of the line and the brace would be arguing with
  it. Both rules have a named negative control (§7.2).

### 4.2 Grammar

**THE GRAMMAR IS COMPLETE AND NORMATIVE, AND IT IS WHAT A PORT READS.** A port
of the runtime is handed `.schema` text — the conformance manifest's `unit`
lines name source files and directories, and no other form of a schema is
exchanged — so a port parses it with these productions, the lexical rules of
§4.1 and the resolution rules below, and nothing else. The compiler's IR is
internal and is never an interchange format. A spelling the parser of the
reference compiler (`internal/parser`) accepts and these productions do not,
or the reverse, is a defect in one of them, and the grammar corpus
(`testdata/conformance/grammar`, docs/SPEC-CONFORMANCE.md §7) holds both.
**The checker's refusals (§4.6, SPEC-TABLES.md §11) are `schema check`'s**:
every unit the conformance corpus names is one the checker accepts, so a
runtime port may take its input as checked and apply only the runtime rules.
A port that accepts schema text from its own users runs `schema check` on it
first, or implements §4.6 whole; it never reads a unit the checker refuses.

EBNF (`NL` = the newline terminator; `{X}` repetition; `[X]` option). The
productions elide one tolerance stated in §4.1: a newline is accepted before
any `Block`, `UnionBlock` or `VariantList` opener — Allman is the canonical
placement and the formatter normalizes to it. A declaration's `AttrSection`
ends at its newline or at that opener's `{` (§4.1), so `AttrSection NL
Block` below also reads `AttrSection Block`:

```
File        = { Declaration } .
Declaration = Package | Const | Enum | Flags | TypeDecl | TableDecl | Union .
Flags       = "flags" ident ( VariantList
            | AttrSection [ NL ] VariantList ) NL .            // "flags" contextual, §4.2;
                                                                   // a qualified declaration's
                                                                   // body opens on the NEXT line
                                                                   // in canonical form, or after
                                                                   // the section on its own line
Union       = "union" ident ( UnionBlock
            | AttrSection [ NL ] UnionBlock ) NL .                 // "union" contextual, §4.8;
                                                                   // the qualification carries TAGS
                                                                   // and nothing else (§4.2)
UnionBlock  = "{" { UnionVariant } "}" .
UnionVariant = ident [ ArmType ] [ AttrSection ] NL .              // AN ARM IS A FIELD LINE (§4.8):
                                                                   // the arm's name, any field type,
                                                                   // and the value-shaping attributes
                                                                   // that type takes. A BARE NAME is an
                                                                   // arm with NO PAYLOAD, and it takes a
                                                                   // qualification of its own — tags
                                                                   // and `was`, since it shapes no
                                                                   // value. No "= Default", no "?", no
                                                                   // json: each is refused at the arm
                                                                   // (§4.8, SPEC-TABLES.md §2.6). `was`
                                                                   // is the arm's rename (§4.2)
ArmType     = [ "[" Bound "]" ] Scalar .                           // the field Type without its "?".
                                                                   // An arm that names neither a
                                                                   // declared `type` nor nothing at all
                                                                   // is legal inside a table closure
                                                                   // only (SPEC-TABLES.md §2.6)
Package     = "package" ident NL .
Const       = "const" ident [ ConstType ] "=" ConstExpr [ AttrSection ] NL .
ConstType   = IntType | "float32" | "float64" .
ConstExpr   = IntExpr | FloatExpr .
Enum        = "enum" ident ( VariantList
            | AttrSection [ NL ] VariantList ) NL .
VariantList = "{" [ Variant { VariantSep Variant } [ VariantSep ] ] "}" .
Variant     = ident [ AttrSection ] .                              // the qualification carries TAGS,
                                                                    // and on an enum variant `was`,
                                                                    // the rename (§4.2); a flags
                                                                    // variant takes tags alone.
                                                                    // `ident` here INCLUDES reserved
                                                                    // words (§4.1): a variant name is
                                                                    // read only inside its own body or
                                                                    // after `E.`, never at a type
                                                                    // position
VariantSep  = "," | NL .                                           // a comma, or the newline that
                                                                   // ends a qualified variant's line;
                                                                   // a trailing separator is OK
TypeDecl    = "type" ident ( Block
            | AttrSection [ NL ] Block ) NL .           // qualifiers = the type TAG and the
                                                        // cpp_* pair, §4.2
TableDecl   = [ "fixed" ] "table" ident ( Block               // `fixed table` declares the fixed
                                                        // class (SPEC-TABLES.md §2.2); `fixed`
                                                        // here is the declaration's class
                                                        // keyword, never the fixed(I, F) scalar
            | AttrSection [ NL ] Block ) NL .           // the TABLE wire, SPEC-TABLES.md —
                                                        // a type body, plus pointers and `was`.
                                                        // A table declaration's qualification
                                                        // carries TAGS, `was` and `forms`
                                                        // (§4.2, SPEC-TABLES.md §2.12), and
                                                        // the table-only keys `integrity`
                                                        // (SPEC-TABLES.md §2.14) and `json`
                                                        // (SPEC-TABLES.md §16.10); no other
                                                        // valued key

Block       = "{" { Item } "}" .
Item        = Field | ConstField | Reserved | Align | If .
Field       = ident Type [ "=" Default ] [ AttrSection ] NL .   // the default DEFINES, so it
                                                                 // precedes the qualification
Default     = ConstExpr | ident | string
            | "{" [ ident { "," ident } ] "}" .      // specified default (see below):
                                                     // ident = true | false | an enum variant,
                                                     // a string for string(N) and bytes(N),
                                                     // a brace list of variant names for flags
ConstField  = "const" "(" IntExpr "," IntExpr ")" NL .          // (value, bits)
Reserved    = "reserved" "(" IntExpr ")" NL .
Align       = "align" NL .

Type        = [ "?" ] [ "[" [ Bound ] "]" [ "?" ] ] ( Scalar | Map ) . // array bound is a PREFIX, Go's order.
                                                                 // `[]` (no Bound) is the UNBOUNDED
                                                                 // array (SPEC-TABLES.md §2.9); a "?"
                                                                 // AFTER the bracket makes the ELEMENT
                                                                 // optional (SPEC-TABLES.md §2.13);
                                                                 // a second bracket is refused (§4.3)
                                                                 // "?" is the OPTIONAL prefix
                                                                 // (SPEC-TABLES.md §2.3): the value plus
                                                                 // a generated presence bool. TABLE
                                                                 // BODIES ONLY — a type body refuses one
                                                                 // by name, as it does a pointer
Map         = "map" "[" Scalar "]" Type .                        // a LOOKUP over entries the wire
                                                                 // carries as a sorted array of one
                                                                 // generated { key, value } table
                                                                 // (SPEC-TABLES.md §2.8). The KEY is
                                                                 // string(N) or an integer kind, bare;
                                                                 // the VALUE is a whole field type, so
                                                                 // maps nest. TABLE BODIES ONLY — a type
                                                                 // body refuses one by name, as it does
                                                                 // a pointer
Scalar      = IntType
            | "int128" | "uint128"                               // 128-bit integers (§4.3);
                                                                 // field types only, not ConstType
            | "bits" "(" IntExpr ")"
            | "bool" | "float32" | "float64"
            | "string" "(" IntExpr ")"
            | "string"                                           // UNBOUNDED text: a text-list element
                                                                 // or a map key (SPEC-TABLES.md §2.13.1)
            | "bytes" "(" IntExpr ")"
            | "timestamp"                                        // nanoseconds since the Unix epoch
                                                                 // (§4.13); TABLE fields only
            | "fixed" "(" IntExpr "," IntExpr ")"                // fixed(I, F) — signed Q I.F (§4.3);
                                                                 // the Q format is the type's SHAPE,
                                                                 // so it is positional like bits(N)
            | "ufixed" "(" IntExpr "," IntExpr ")"               // the unsigned sibling (§4.3)
            | "*" ( "bytes" | "string" )                         // a BLOB slot at its used size
                                                                 // (SPEC-TABLES.md §2.5); no bound
            | "*" ident                                          // a POINTER to a declared table
                                                                 // (SPEC-TABLES.md §2.1);
                                                                 // TABLE BODIES ONLY — a type
                                                                 // body refuses one by name
            | ident .                                            // a declared type or enum
IntType     = "int8" | "int16" | "int32" | "int64"
            | "uint8" | "uint16" | "uint32" | "uint64" .
Bound       = IntExpr | ".." IntExpr | IntExpr ".." IntExpr .       // [N] exact; [..N] = [0..N],
                                                                    // "up to N"; [A..B] = count in [A, B].
                                                                    // An exact bound NAMING A DECLARED
                                                                    // ENUM is an ENUM-KEYED array: exactly
                                                                    // E.Max slots, one per named variant,
                                                                    // key k at index k-1, nothing stored
                                                                    // for None (SPEC-TABLES.md §2.4).
                                                                    // On this wire it IS [E.Max]T

AttrSection = "|" Attr { "," Attr } .                            // runs to END OF LINE: the newline
                                                                 // or a // comment terminates it —
                                                                 // nothing follows a qualification
Attr        = ident "=" ( ConstExpr | QualIdent | string )       // valued:    min = 0, max = 100,
                                                                 //            cpp_include = "a.h",
                                                                 //            cpp_native = math::Vec2
            | ident .                                            // valueless: a TAG (§4.2) — legal
                                                                 // in every qualification section,
                                                                 // in an open namespace
                                                                 // (ident values are keyword-like:
                                                                 // each valued key declares whether
                                                                 // it takes an expression, a word,
                                                                 // or a quoted string)
QualIdent   = ident { "::" ident } .                             // a `::`-qualified C++ type name:
                                                                 // the global spelling the emitter
                                                                 // writes verbatim (cpp_native, §4.2)

If          = "if" [ "!" ] ident Block [ [ NL ] "else" Block ] NL .
                                                                 // `else` stands on the `}`'s line or
                                                                 // alone on the next (Allman). With no
                                                                 // `else`, the If ends at its `}` and its
                                                                 // NL, and the next line is an Item: one
                                                                 // token past the newline decides

                                                                 // (an ident that is a const
                                                                 // name resolves as IntExpr;
                                                                 // enum-subject labels resolve
                                                                 // as variants first)

IntExpr     = integer expression over literals, const names, and enum max
              references ( ident "." "Max" on an enum | ident "." "Count" on a flags declaration ):
              "+" "-" "*" "/" "%", unary "-", parentheses.
FloatExpr   = float expression over float literals, int literals and const names:
              "+" "-" "*" "/", unary "-", parentheses — float64 arithmetic, no "%".
```

**A FLOAT LITERAL IS A float64 FIRST, EVERYWHERE.** A float literal, alone or
inside an expression, is rounded once to the nearest float64 (ties to even), and
the expression is evaluated in float64. A `float32` field's default, range end or
resolution is that float64 rounded once more to float32 (ties to even): `x
float32 = 0.1` holds `float32(float64(0.1))`. The two roundings are the rule, not
an approximation of a single one; a port that rounds the exact decimal once to
float32 differs on literals within half a float64 ulp of a float32 tie, and is
wrong there (docs/SPEC-CONFORMANCE.md §7).

**A NAME IS ASCII; A `was` STRING IS UTF-8.** An identifier is `[A-Za-z_][A-Za-z0-9_]*`
and nothing else (§4.1), so every wire id of a declared name is fnv1a64 over ASCII
bytes. A `was = "..."` alias is a string, and its id is fnv1a64 over the string's
UTF-8 bytes exactly as written, with no normalization.

- **Integer expressions** evaluate at compile time in arbitrary precision,
  Go's untyped-constant style, with a fit-check at each use site — so
  `0xFFFFFFFFFFFFFFFF` is writable for a full-range `uint64` bound while
  overflow at a use site stays a compile error. Division by zero, and a
  negative result where a width, bound or count is required, are compile
  errors. Integer division truncates toward zero, Go's rule. **Float
  attribute values (`min`/`max`/`resolution` on `float32`) are float
  expressions** — literals, const names, and arithmetic, per `FloatExpr`;
  integer constants convert in float positions.
- **Zero initialization is the rule, in every generated language, with an
  optional specified default overriding it.** Every generated type fully
  initializes to zero values on construction — 0, 0.0, false, `None` for an
  enum, `None` for a union, 0 for a flags mask, zeroed buffers, zeroed counts
  outside the one stated exception below,
  recursively for nested types — in every target (C++ emits default member initializers; the other
  languages get it from their own rules, stated so no target can silently be
  the odd one out). A field may override its zero with `= value` after the
  type — the default DEFINES the fresh value, so it precedes any `|`
  qualification: `active bool = true`. **A field never shadows a constant:**
  a default (or any bound) that names a `const` means that constant in every
  target, even when a field of the type body has the same name in the
  target's spelling (`const Half = 0` beside `half int64 = Half`); a target
  whose class scope would resolve the bare name to the field (Dart) emits the
  constant's value instead, and a generated default never refers to the field
  it initializes. Defaults cover bool
  (`true`/`false`), integer and float fields (constant expressions,
  fit-checked like any use site), enum fields (a variant name), the 128-bit
  integers, `fixed` (§4.6), `string(N)` and `bytes(N)` fields (a quoted
  string, at most N bytes, valid UTF-8 for a string: `name string(32) =
  "untitled"`, `tag bytes(4) = "ab"`, the literal's bytes with no escapes,
  as every quoted string in the language is), and `flags` fields (a brace
  list of the declaration's variant names, each at most once, whose bits are
  the fresh mask: `caps Caps = { Jump, Crouch }`, and `{}` the zero mask).
  Arrays, composite and union fields take no field-level override.
  Composite fields and array elements follow their type's construction rule
  recursively; union fields start at `None`.
  **A counted array's COUNT is the one stated exception to zero
  initialization.** A `[A..B]T` count with A above zero is BORN AT A, its
  declared minimum, in every target. Zero is outside that count's own wire
  range, so a freshly constructed value would otherwise carry a count no
  reader accepts and no writer may send (§4.6). A is the one wire-legal count
  a fresh value can hold, and an array takes no specified default to name
  another one, so the bound itself is the birth value. `[..N]T` is `[0..N]T`,
  whose range reaches zero, and it is born at 0 under the ordinary rule. The
  elements follow their element type's construction rule, including its
  declared defaults; the count determines which elements are used. The §5 zero form does not carry the birth
  value, for the same reason it does not carry a specified default: it is the
  all-zero form by rule.
  **The birth value is the array's default on the table wire.** A plain
  `[A..B]T` (neither `?` nor `| required`) holding exactly A elements, each at
  its default, is elided by every table writer (SPEC-TABLES.md §22.2); an
  element is at its default when a plain float's BIT PATTERN equals the
  default's, a compressed float's value `==` the default, and a `type` or
  `table` element's body is its terminator alone. An absent field reads as
  that birth value on every read, a text read whose object omits the key
  (`FromJson("{}")`) included. A message batch that stores it explicitly is a
  field stored at its declared default and is refused under the same
  announced shape and build (SPEC-TABLES.md §3.3(a)), except an array of
  compressed floats, whose held values the batch does not carry. A present `?[A..B]T`
  rides whatever it holds: presence is its presence bit, never its count. A
  `| required` counted array rides whatever it holds, and lives only in a
  variable table, because a fixed table refuses `required` (SPEC-TABLES.md
  §2.3), so the message form never meets one.
  On the TABLE wire a field at its declared default elides and an
  absent field reads as it, whatever the kind (SPEC-TABLES.md §4), so the
  string, bytes and flags defaults are part of that wire's contract exactly
  as a scalar's is. C and C++ carry all three on both wires. The other seven
  built-in backends carry them for packet-only fields and refuse a default
  reachable from any table by name.
  **On the packet wire, defaults initialize storage without eliding fields.**
  A selected union payload starts at these construction values before its
  fields are decoded (§4.8). The ordinary field encodings still apply,
  including §5's explicit zero rule for untaken branches.
- **Constants compose.** A `const` may reference any other `const` in the
  unit, order-free across files like type references; reference cycles are a
  compile error naming the cycle. Example:
  `const MaxPositionUnits = MaxWorldMeters * PositionUnits`.
- **Constants are typed, on Go's untyped-constant model.** A bare `const`
  takes its **kind** from its expression — integer (arbitrary-precision
  arithmetic, fit-checked at each use) or float (float64 arithmetic; `+ - *
  /` and parentheses, no `%`) — and converts wherever that kind fits: integer
  constants in any range, bound, width, case label or float position; float
  constants in float attribute values and float contexts. The kind follows
  Go's literal rule: a literal containing a decimal point or an exponent is a
  float literal, so a bare `const` whose expression contains a float literal
  or references a float constant **infers `float64`** — `const Rate = 1.5`
  exports in every target exactly as `const Rate float64 = 1.5` would; a bare
  integer expression infers `int64` storage as before. An **explicit type
  makes a typed constant** — `const MaxBounds uint64 = 12000` — which pins
  the exported type in every target.
- **Enum max references:** **`E.Max`** in any integer expression names enum
  `E`'s max — the derived variant count — the same number
  the enum's wire range and storage derive from. The count of wire values is
  `E.Max + 1` by ordinary constant arithmetic; the count of real (non-`None`)
  variants is `E.Max` (see the sentinel-zero convention below), and that is
  the count an enum-indexed array is sized to: `[E.Max]T`, or the `[E]T`
  spelling that resolves to it (SPEC-TABLES.md §2.4). Every wire value names
  a variant or `None`; there are no reserved values above the last variant.
  It works on the generated tag set
  too (a union's `<Union>Type.Max` — §4.8); generated sets resolve in
  constant expressions and nowhere else.
- **Declared-count references:** **`.Count`** in any integer expression names
  the DECLARED variant count of a flags declaration: `F.Count` counts the
  named bits, and under `| max = K` headroom the wire width is K while
  `F.Count` stays the count. An enum has no `.Count`: its variant count is
  its `Max`, so `[..E.Max]T` is a counted array over the declared variants,
  where `[E.Max]T` is the keyed array with one slot per admitted ordinal.
  **Flags
  have `F.Count`, not `F.Max`** — a flags declaration is a set of
  independent bits, not a range with a top, so max-of-what is exactly the
  confusion `.Max` would invite and the compiler refuses it naming the
  split. `Max` and `Count` after `.` are contextual, like
  attribute keys; the lexer keeps maximal munch, so `..` still wins over
  `.`.
- **Constants are platform-uniform.** A schema has no platform conditionals.
  One schema is one protocol id on every platform; a platform-conditional
  constant reaching any range, bound or width would let two builds carry the
  same id with different wires — the exact bug class the id exists to make
  impossible.
- **Parsing:** inside a type body one token of lookahead disambiguates every
  item: `const` + `(` is a constant field (versus the top-level
  `const name =` declaration); `if` / `switch` / `align` / `reserved` are
  keywords; any other identifier begins a field. The grammar is LL(2), and
  hand-written recursive descent is the intended implementation.
- **Enum variants** are comma-separated identifiers, trailing comma allowed.
  **Every enum has `None = 0` implicitly — universal, never declared.**
  Declared variants pack tightly from 1; max derives as the count. An enum
  takes no `| max` attribute: its wire width derives from its variant count
  alone, `None` included, and nothing widens it. **Enum storage derives
  from the enum's own max** — the smallest unsigned integer that fits. **An
  enum reads as one of its variants or the read fails**: a wire value above
  max is refused, so no unnamed enum value exists in any target.
- **Canonical form only.** Enums are always `0 = None`, then `[1, max]`,
  dense. There are no explicit variant values and no sparse enums.
- **The enum family is two declaration forms:**
  - **`enum`** — the canonical with-`None` form above. Wire: the raw value,
    in **[0, max]**; `None` is a legal wire value (the null — the shape the
    generated `<Union>Type` tag follows too).
  - **`flags Name { ... }`** — each variant names one bit, assigned densely
    from bit 0 in declaration order, **up to 64**; **storage is `uint64` in
    every target, at the full width and never at the declared variant
    count's**; no implicit `None` — the empty mask is 0 and needs no
    name. Wire: **W raw bits, W = variant count** (`| max = K` widens to K
    bits); every W-bit pattern is legal — a mask field's domain is all
    subsets. **More than 64 variants is a compile error** — one bit per
    variant, and the storage is `uint64`. Each target exports one mask
    constant per variant (`1 << bit`),
    because mask tests are how flag state is consumed, **plus the `Count`
    constant** — the declared variant count, the one `.Count` in the
    language — every packet target emits it in its own spelling:
    `CapsCount` in C++, C#, Go, JavaScript, Lua, Luau, Squirrel, MOO,
    Goose and Lobster; `CAPS_COUNT` in C, Rust and Java; `capsCount` in Dart;
    `caps_count/0` in Elixir; `Caps.Count`, a class attribute, in Python; `Caps::Count` in Ruby.
    **`flags` is a
    contextual keyword, not reserved** — it introduces a declaration at file
    scope only, so a *field* named `flags` stays fully legal; declarations at
    file scope otherwise begin with reserved words, so one token of lookahead
    disambiguates.

    **The `uint64` storage is the 64-variant CEILING, not a versioning
    device.** One bit per variant and sixty-four at most, so every
    declaration's mask fits one type in every target, and that type is the
    API. A mask rides on the table wire as a raw `uint64`, kind `9`
    (SPEC-TABLES.md §3), and every table read holds it to the reader's own W:
    **a bit at or above W refuses the whole load `out_of_range`**, and
    every table writer refuses to write one (SPEC-TABLES.md §4, A TABLE LOAD
    HOLDS A MASK TO ITS WIDTH). The newer reader reads old data, and never the
    other way (R17, 2026-11-22): flags append at the end and a spent bit stays
    spent, so old data never carries a bit past a newer reader's W, and an
    old reader that meets new data refuses it by name.
  - **The derived-range rule:** a field that indexes a declared set derives
    its range from the set, never restates it — both wires derive from the
    declaration; `min`/`max` are not valid on enum-family fields.
- **Type references are order-free** — a type or enum may be used before its
  declaration, in any file of the unit. (Field *back-references* are not
  order-free; §4.5.)
- `if` nests freely inside blocks (`switch` is not in v1; §4.4).

### Attributes — the qualification section, after `|`

A line is **definition, then qualification**: everything that defines the
value — name, type, specified default — comes first, and the qualifiers
follow a `|`, running to the end of the line:

```
health      int16   | min = 0, max = MaxHealth
thrust      int8    | min = 0, max = 100
orientation float32 | min = -180.0, max = 180.0, resolution = 0.01
w           fixed(2, 30) = 1.0 | min = -1, max = 1
sequence    uint16
```

- **The section is terminated by the newline or by a `//` comment** —
  `thrust int8 | min = 0, max = 100 // engine output` ends at the comment.
  (An ordinary comment BEFORE any pipe wins by ordinary lexing:
  in `foo uint8 // c | min = 0` the `|` is comment text and the field carries
  no qualification.) A `|` with no qualifier before the terminator is a
  parse error ("empty qualification section — write the qualifiers after |
  or drop it"). **Every declaration line and every declared item admits the
  section**, because a TAG (below) is legal on all of them: a constant and a
  `union` declaration take one where they once refused one, and no line kind
  has to be remembered as the exception. What differs per line is the VALUED
  vocabulary, which stays closed and per-line exactly as it is. `|` is never
  an operator; the language has no bitwise-or. It cannot wrap: the pipe
  claims the rest of the line and nothing else can follow it (a
  declaration's section ends at its body's `{` too, §4.1). That
  **no-exit property is a guarantee**, not an accident — nothing can be
  appended past the qualifiers, so the
  definition/qualification partition cannot erode; and the zone right of
  the pipe is deliberately reserved room ("we can get much more creative in
  future after `|` ... if we need to" — the design's stated headroom).
- **The specified default sits BEFORE the pipe** — `= 1.0` defines what a
  fresh value holds, so it belongs to the definition, not the
  qualification: `w fixed(2, 30) = 1.0 | min = -1, max = 1`.
- **Declaration lines take the same section**: a tag or a native-type
  binding, a flags declaration's `max` headroom —
  `type Quat | quat4`, `flags Damage | max = 8` —
  and the body brace opens on the next line in canonical form; the parser
  also reads it on the qualification's own line, where the `{` ends the
  section (§4.1), and the formatter moves it down. Everywhere else it is
  the Allman house style (§4.1):

  ```
  type Quat | quat4, cpp_native = quat_t, cpp_include = "core_math.h"
  {
      x float64
      ...
  }

  flags Damage | max = 8
  { Fire, Ice, Poison }
  ```

  A one-line body (`{ Laser, Missile }`, `type Box { x uint8 }`) stays
  whole on its line — braces around a group that closes on the same line
  are a list, not a block.
- **Array bounds are not attributes** and are untouched: a bound is a
  **prefix** — `[..MaxObjects]ObjectState`, Go's order — part of the type's
  shape. `[` after the complete type (or after its `= default`) opened the
  RETIRED trailing attribute block; the parser refuses it with the `|`
  spelling named. Scalar
  constraints like `min`/`max` apply per element.
- **Valueless qualifiers** (a tag, §4.2) and valued keys sit side by
  side in one flat list — `| vec3, cpp_native = VecMath` — valueless markers
  first, then valued keys; there is no nested argument syntax. **That order
  is a FORMATTER NORMALIZATION, not a refusal** (§7.4): the parser takes the
  entries in any order and `schema fmt` writes them in this one, because a
  qualification is a set and an ordering rule the compiler enforced would be
  a diagnostic that teaches nothing. Canonical output reads
  `health int16 | ui_tuned, min = 0, max = MaxHealth`, with the open
  namespace ahead of the closed one.
- **The line between positional and attribute:** a *size* that defines the
  type's shape stays positional — `bits(64)`, `string(64)`,
  `bytes(N)`, `fixed(I, F)`, array bounds. A *constraint or refinement* of a
  named type is a qualifier. A flags declaration's `| max = 8` is the same syntax; it is one
  general mechanism. The glyph is deliberately the language's own — a DSL
  owns its spelling, and familiarity to other languages' readers is not a
  design constraint where clarity is better served ("let's be bold and do
  our own shit! It's a DSL anyway").
- **The VALUED vocabulary is typed and closed per compiler version — an
  unknown valued key is a compile error**, never a silently ignored string.
  The vocabulary: integers take `min`/`max` (both together or neither,
  except `uint8`/`uint16`/`uint32`/`uint64` may omit `min` when `max`
  is declared: the omitted `min` is 0 — §4.6);
  `float32` takes `min`/`max`/`resolution` (all three together — §4.3: this
  IS the compressed float); `fixed`/`ufixed`/`int128` take `min`/`max`
  (required — §4.3); enum and flags declarations take `max`; type
  declarations take the `cpp_native`/`cpp_include` pair (below); a field of a
  **table** body takes `was` (below) and `json` (SPEC-TABLES.md §16.4), a
  field of a **type** that a table closure reaches takes `was` and `json`
  on the same terms, a **table** declaration takes `was` (below) and
  `forms` (SPEC-TABLES.md §2.12), an **enum variant** and a union **arm**
  take `was` (below), and a **union** declaration, a **constant** and a
  **flags variant** take no valued key at all. **The
  VALUELESS half is open at every one of them** — that is the tag, below.
- **A bare identifier that spells a known valued key is refused by name**,
  never taken as a tag: `| min` draws "min takes a value: write min = 0". The
  open namespace must not be able to swallow a typo in the closed one.
  **The lookup is against the UNION of every valued key the language has, on
  every line kind** — `min`, `max`, `resolution`, `was`, `json`, `forms`,
  `cpp_native`, `cpp_include` — **plus the keys refused by name**
  (`doc`, `round`; §4.11). It is deliberately not the line's own vocabulary:
  `| min` on a `string(N)` field, where `min` was never legal, is the exact
  case a per-line check would wave through as a tag, and one union table
  spares a reader the question of which line kind forgives which typo.
  **Reserved words are not identifiers here** (§4.1) and are refused with the
  word named, so `| table` draws "table is a reserved word" rather than
  becoming a tag. **A repeated tag on one line is refused by name** too, and
  so is a tag that repeats a valued key already on the line.
- **`required` — a tag a TABLE field reads** (SPEC-TABLES.md §2.3): the
  writer always writes the field and a reader refuses a record missing it
  (`missing_required`, the missing field named). It is refused on a packet
  `type` field, on an optional `?T` and on a `fixed table`'s field, and it
  moves neither the protocol id nor the build version. Every other language
  refuses the construct at generation until its turn (compiler/generate.go).
- **`was = "old_name"`, the rename attribute, table closures only**
  (SPEC-TABLES.md §5). A table field's wire id is the hash of its name, so a
  bare rename would orphan every byte ever written under the old one; `was`
  keeps the old identity through the rename: `speed float32 | was =
  "velocity"`. It takes the old name as a QUOTED STRING. **A field of a
  `type` that a table closure reaches takes it on the same terms**: such a
  type rides the table wire as a nested body whose fields carry ids
  (SPEC-TABLES.md §2), so a rename there orphans stored data exactly as a
  table field's does, and `was` keeps the id. On a field of a type NO table
  reaches it is refused naming the type: the packet wire is positional, so
  a rename there orphans no stored value and there is no identity for `was`
  to carry. A bare rename is not a free edit on either wire: field NAMES
  ride in the projection (§3.1), so renaming a `type` field bare moves the
  protocol id and both sides redeploy together, where a rename under `was`
  projects the wire name and moves nothing. **An enum variant and a union
  arm take the same attribute**, `Argent | was = "Silver"` and `shield Ward
  | was = "ward"`, a payload-free arm included, `pong | was = "ping"`: a
  variant and an arm ride the table wire under the hash of their name
  (SPEC-TABLES.md §3), and the alias keeps that id. A `flags` variant
  refuses it by name: a mask is positional, a variant's identity is its
  bit, and a rename there keeps every stored bit. **A `table`
  declaration takes the same attribute**, `table Ship | was = "Vessel"`: a
  table's name is its node type id on the table wire (SPEC-TABLES.md §3.1),
  and the alias keeps that id through the rename, so every stored record of
  the old name still reads as this table. A `type` declaration refuses it by
  name, because a type rides by value and has no node type id. The alias
  moves neither the protocol id nor the build version (SPEC-TABLES.md §5,
  §20.4).

### Tags — the vocabulary is the user's; meaning is claimed later

**The language pre-defines no composite types** — no built-in vec3, no
built-in quat, no privileged class list. A user declares a type and may
**tag** it:

```
type Vec3 | vec3
{
    x float64
    y float64
    z float64
}

type Quat | quat4
{
    x float64
    y float64
    z float64
    w float64
}
```

- **The type is entirely the user's** — name, body, component precision. The
  body alone defines storage and wire, like any type; a declared type
  composes anywhere in the unit, order-free.
- **A tag is one user-chosen identifier, in its own namespace** — any
  identifier is legal there, unlike valued attribute keys, which stay closed
  and checked (a bare identifier spelling one of those keys is refused rather
  than taken as a tag, above). **A tag is inert**: parsed, carried through
  the IR, carried into the descriptors (SPEC-TABLES.md §8.1, §8.3), and it
  changes zero generated wire code.
- **Every declaration and every declared item may carry tags** — a `type`, a
  `table`, an `enum`, a `flags`, a `union`, a `const`, a field, an enum or
  flags variant, and a union arm — because the metadata a game wants to hang
  on its data is field-level and item-level far more often than it is
  type-level, and one rule at every line kind is the whole of the mechanism:

  ```
  const StarterGold = 500 | tuning

  enum Rarity | loot
  {
      Common
      Uncommon
      Rare      | celebrate
      Legendary | celebrate
  }

  table ShipConfig | designer_facing
  {
      /// The hull's structural health. A hull at zero is destroyed.
      health   float32 = 100.0 | ui_slider, min = 0.0, max = 1000.0
      texture  uint64          | asset_ref
      nickname string(32)      | localized
  }
  ```

- **Tags are ID-NEUTRAL and they change no byte.** They are excluded from the
  wire shape projection (§3.1) and from the cook projection
  (SPEC-TABLES.md §20.2), so adding, removing or renaming one moves neither
  the protocol id nor the build version; they enter no baseline row
  (SPEC-TABLES.md §18); and they are not in the silent class
  (SPEC-TABLES.md §4.1), because nothing about a stored byte's meaning is in
  reach of them. Tagging an existing schema is therefore a free edit, and
  that is what makes the namespace safe to leave open.
- **Meaning arrives by claiming.** A future pass — the delta pass first —
  claims a tag and assigns its semantics and generated actions
  (interpolation, prediction, normalization, render mapping). Claiming is an
  ordinary compiler-version event, and the protocol id never moves for it.
  The claiming pass defines its own shape validation for claimed tags (e.g.
  `| quat4` requiring four float components) and its own policy toward
  unclaimed strangers. Until a pass claims a tag the compiler does not ask
  what it means, and a tool that reads the tag out of a descriptor is the
  claiming pass a project writes for itself.
- **Declared order is kept**, at every line kind: a tool that lists a
  declaration's tags lists them as they were written, so a listing is a
  function of the source and the corpus gate (SPEC-TABLES.md §8.7) has one
  answer to compare against.
- The architecture: types on one side; a layer that defines the needed
  actions for those types on the other. v1 ships the types; each schema
  declares its own, and each application's actions bind to them by claiming.

### Native type mapping — `cpp_native` / `cpp_include`

The compiler generates the **basis struct** — data members only, no
behavior — and a hand-written math type **derives** from it, adding operators
and methods without touching layout:

```
type Vector3 | vec3, cpp_native = Vector3, cpp_include = "core_vector.h"
{ ... }
```

<!-- example: fragment -->
```cpp
// core_vector.h, hand-written:
struct Vector3 : public space::Vector3 { /* operators, length(), ... */ };
```

With the mapping declared, generated C++ **storage speaks the native type**:
every field of a mapped type in every generated struct declares
`::Vector3` instead of `space::Vector3`, and
every generated header that references it emits `#include "core_vector.h"`.
Simulation code then does math on generated state directly — no conversion
layer, no per-site casts. Derivation guarantees layout identity — the emitted
`static_assert`s (trivially-copyable, standard-layout) still hold over
native-typed storage — so relocatability and the parallel scatter/gather
property (§4.11) survive untouched.

The rules:

- **`cpp_native` takes a C++ type name** — a bare identifier names a global
  type, and a `::`-qualified name (`math::Vec2`) names one inside a
  namespace. The emitter writes it `::`-qualified verbatim (`::GameVec2` for
  the bare spelling, `::math::Vec2` for the qualified one), so a namespaced
  engine type needs no global alias. **`cpp_include` takes a quoted header
  path** — the header declaring it. A `cpp_include` value is one non-empty
  header path, with no control byte, double quote or backslash, so the
  generated `#include "<value>"` is exactly one directive. They go together:
  one without the other is an error. String literals (`"..."`, no escapes)
  exist in the grammar for attribute values only.
- **Inside the basis type's own generated header the mapping is off** —
  references there keep the basis name. The native header includes that
  header to derive from the basis; a mapped reference would be circular.
  Sibling types declared in the same schema file therefore store the basis
  type, which is the correct default for pure wire compounds. A unit of ONE
  FILE has nowhere left for the mapping to ride, so a `cpp_native` there is a
  compile error naming the file: an attribute that does nothing anywhere in
  the unit is a silent no-op rather than a default.
- **Language bindings never move the protocol id.** `cpp_*` attributes rename
  what one target CALLS the storage; they cannot change a wire bit, and the
  projection (§3.1) excludes them.
- **C++ only, by prefix.** Other targets ignore `cpp_*` keys. If another
  target ever earns a native mapping, it gets its own prefixed keys and its
  own soundness argument; nothing is shared but the spelling convention.

### Constants and enums are exported

Both are first-class in both directions:

- **Into the wire:** a `const` is usable in any range, bound, width or case
  label, folded at compile time; an enum is a wire type.
- **Out to the code:** every `const` and every `enum` is exported in the
  generated output of every target — `inline constexpr int64_t MaxPlayers =
  ...;` / `public const long MaxPlayers = ...;` / `const MaxPlayers int64 =
  ...` / `pub const MAX_PLAYERS: i64 = ...;` and the integer-backed enum
  types of §6.1 — because the values that shape the wire are the same values
  application code sizes its arrays and loops with. One declaration,
  everywhere; the application references the schema's constant instead of a
  hand-copied twin.

**The sentinel-zero counting convention.** Entry 0 of every enum is the
none/sentinel value, so **the count of real things is always `Enum.Max`,
never `Enum.Max + 1`**: `Team { None, Red, Blue }` has two real teams,
`NumTeams = Team.Max = 2`. Optionality rides in-band — "no team" travels in
the same variable as the team, with no separate has-flag — and it composes
with zero initialization: a zero-initialized enum field IS `None` by
construction, so a fresh struct starts in the null state without any code
saying so. This is a convention over the corpus and generated-code usage, not
a language rule — the language does not enforce entry 0's meaning.

**The extent is exported.** Every generated enum surface — each declared
enum and the generated `<Union>Type` tag enums — carries its
extent as a member named `Max` in the target's own convention: `E::Max`
(C++), `Schema.EMax` (C#, a typed constant beside the enum, never a member
a variant's value could alias), `EMax` (Go), `E::MAX` (Rust), `EMax` (JS), `E_MAX`
(C), `E.max` (Dart), `E.MAX` (Java), `E.max/0` (Elixir). Its value is the enum's
max — the same number `E.Max` names in schema
expressions (§4.2): the highest wire-legal value, which under the
sentinel-zero convention is the count of real variants. Application code
states ranges and asserts directly
against it (`ShipType`'s wire range is `[0, ShipType.Max]`, its real
variants `[1, ShipType.Max]`) instead of exporting a hand-declared count
constant that re-derives it. `Max` is therefore a reserved variant name —
declaring a variant named `Max` is refused at check time, exactly as `None`
is.

**`Max` is the enum's only exported number.** An enum exports no `Count`:
its declared variant count is its `Max`, and one number needs one name. A
flags declaration exports `Count` (§4.2) because it has no `Max`. A union's
generated `<Union>Type` tag enum carries `Max` in each packet target’s spelling
(§4.8) and no `Count` either, so a tag enum and a declared enum present one
surface to a reader. A TABLE-CLOSURE union's tag shape is a different
emitter, written beside the tables, and it carries the same members
(docs/SPEC-TABLES.md §2.6). `Count` is not a reserved variant name on an
enum and not a reserved arm name on a union; only a flags declaration claims
it (§4.6).

### 4.3 Field types and their wire encodings

**The wire model — normative:**

- **Bit order is LSB-first**: successive values OR into the stream at
  increasing bit offsets, no per-value reversal — **bit i of the stream lives
  in byte i/8 at bit position i%8.**
- The writer accumulates into a 64-bit scratch flushed as **little-endian
  words**; the final flush zero-fills — the stream's logical length is
  **ceil(bits/8) bytes**, and `Write` returns exactly that.
- **All >32-bit quantities go low 32 bits first**, then the high remainder
  (`bits(N>32)`, `uint64`, `float64`, ranged encodings wider than 32 bits).
  **The 128-bit family and fixed point generalize the same rule: the value
  splits into full 32-bit groups from the least significant upward, the final
  group carrying the remainder, up to four groups.**
- **Ranged integers encode `value − min`, unsigned, in exactly
  `bits_required(min, max)` bits** — the bit width of (max − min), computed
  in the range's own width (clz over 32 or 64 bits as the range demands); no
  zigzag on the wire, ever.
- **`align` emits zero bits up to the next byte boundary — zero bits when
  already aligned**; readers verify the padding is zero. This holds for an
  align inside an array or union element as for any other (a string's or
  bytes' own align included): whatever the element before it wrote, an
  element's padding is zero and its first field carries only its own bits
  (SPEC-CONFORMANCE, align padding inside array elements).
- **Length prefixes** (`string(N)`, `bytes(N)`, `[..N]T`,
  `[Min..N]T`) are ranged integers over their declared count range, per the
  rows below.
- **A BARE FLOAT IS FINITE, AND RIDES AS ITS IEEE-754 BIT PATTERN.** This is
  serialize format 2.0's rule (2026-10-22; `docs/rulings.json`,
  `packet-floats-finite`: float and double carry finite values only, in every
  language), and the packet wire inherits it
  through the runtimes. A `float32` is the 32 bits it holds and a `float64`
  the 64, for every finite value, NEGATIVE ZERO AND THE SUBNORMALS INCLUDED:
  those stay bit exact, and no writer normalizes one. A NaN (any sign, any
  payload, quiet or signalling) and both infinities are not values of the
  type: a writer refuses one (the runtime asserts or fails, as an
  out-of-range integer does) and a reader refuses one on its raw bits with
  the reason `non_finite_float`, before the field is written. Every finite
  `float32` widens to `float64` exactly, so a backend that holds a `float32`
  in a wider cell may use the ordinary conversion. **Backend status:** C++
  (serialize v2.3.0), C (serialize.c v2.2.0), Rust (serialize.rs v5.1.0),
  JavaScript (serialize.js v2.2.0), Go (serialize.go v2.2.0), C#
  (serialize.cs v2.3.0) and Squirrel (serialize.nut v2.2.1) enforce the rule
  through their serialize runtime,
  and Java, Dart and Elixir in their own generated float codecs. Lua
  (serialize.lua v2.2.0) enforces it through its vendored serialize runtime:
  a write traps naming `non_finite_float`, a read refuses with it. Luau
  (serialize.luau v2.2.0) enforces it through its vendored serialize
  runtime: a write traps naming the finite rule, a read refuses with
  `non_finite_float`. Python's and Ruby's generated writers refuse one with
  `InvalidValue` naming the field, and their vendored serialize.py v2.3.0 and serialize.rb v2.3.0 refuse one
  on read with `non_finite_float`. Every packet target enforces it. A
  *quantized* `float32` is a different field: its wire is the step index and
  not the pattern, per its row below. The table forms take the same rule
  (SPEC-TABLES.md §3.3; 2026-10-27, `docs/rulings.json`, `tables-finite-only`).

The wire encodings are exactly classic serialize's — each row names its
classic twin, which is the wire oracle for the stated model.

| schema | wire | classic twin |
|---|---|---|
| `f bits(N)` | N raw bits, N in [1,64] | `serialize_bits` ([1,64]; >32 = low 32 bits first, then the high remainder) |
| `f intN` / `f uintN` (bare, N ∈ 8/16/32/64) | N raw bits (two's complement for signed) | `serialize_uint8/16/32/64`; signed raw is the same bits, cast |
| `f intN | min = A, max = B` / `f uintN | min = A, max = B` | minimal bits for the range, value − A; unsigned N ∈ 8/16/32/64 may spell only `max = B`, meaning A = 0 with the same projection and protocol id; read rejects out-of-range; **the range must fit the declared storage** | `serialize_int` (≤32-bit int ranges) / `serialize_int64` / width-computed `serialize_bits` for full-unsigned ranges |
| `f uint128` (bare only) | 128 raw bits — the low 64-bit half first, then the high half; representation-independent (native `__int128` and the emulated two-lane pair produce identical bytes) | `serialize_uint128` |
| `f int128 | min = A, max = B` (range required) | value − A in `bits_required128(A, B)` bits, 32-bit groups from the bottom; read rejects an offset above B − A — reject, never clamp; **where the range fits 64 bits or fewer the bytes are identical to `serialize_int64` over the same bounds.** Bare `int128` and ranged `uint128` are compile errors — serialize's own surface, mirrored exactly (uint→raw, int→ranged) | `serialize_int128` |
| `f fixed(I, F) | min = A, max = B` (range required; **signed**) | Q I.F, the sign bit counting toward I; storage is a signed integer of exactly I+F bits (I+F ∈ 8/16/32/64/128, I ≥ 1, F ≥ 0); bounds are compile-time WHOLE UNITS fitting the Q format and int64; wire = raw − (A << F) in bitlen(B − A) + F bits, 32-bit groups from the bottom — **except A == B, which costs ZERO bits (not F): the reader materializes raw = A << F from the range alone (§4.6)**; read rejects above the raw range; round trip is EXACT (no quantization step), and with F = 0 the operation IS a ranged integer | `serialize_fixed` |
| `f ufixed(I, F) | min = A, max = B` (range required; **unsigned**) | UQ I.F: no sign bit, whole-unit domain [0, 2^I); storage is an UNSIGNED integer of exactly I+F bits (I+F ∈ 8/16/32/64/128, I ≥ 1, F ≥ 0); bounds are compile-time WHOLE UNITS fitting the unsigned domain and int64 (so I ≥ 63 clamps to int64's ceiling); the wire law is fixed's own — raw − (A << F) in bitlen(B − A) + F bits, A == B costs ZERO bits, read rejects above the raw range, round trip EXACT. The raw values of wide formats legitimately fill uint64's HIGH HALF (above 2^63): every route through a signed-typed runtime API is a bit-exact cast or zero-extension, never sign extension, and the corpus pins that byte-for-byte | `serialize_fixed` (unsigned storage — the codec is storage-generic) |
| `f bool` | 1 bit | `serialize_bool` |
| `f float32` | 32 raw IEEE-754 bits of a FINITE value — the pattern, `-0` and subnormals bit exact; a NaN or an infinity is refused on write and refused on read as `non_finite_float` | `serialize_float` |
| `f float64` | 64 raw bits (low dword first) of a FINITE value, exactly as `float32`'s row | `serialize_double` |
| `f float32 | min = A, max = B, resolution = R` | quantized to ceil((B−A)/R) steps — the actual step is (B−A)/ceil((B−A)/R), ≤ R; read rejects values above the step count, and a dequantized value that is not finite as `non_finite_float` | `serialize_compressed_float` (exact formulas incl. the ceil, +0.5f rounding and clamp); storage stays `float32` — the attributes describe the wire |
| `f Weapon` (an enum) | minimal bits for [0, max], max being the variant count; read rejects above max, so an unnamed value never reaches the object | `serialize_int` over [0, max] |
| `f Damage` (a `flags` declaration, §4.2) | W raw bits, W = variant count (or the widened max); every pattern legal; storage `uint64` in every target | `serialize_bits` |
| `f Inner` (a type) | Inner's fields, in place | `serialize_object` |
| `f Shape` (a `union`, §4.8) | tag in minimal bits for [0, variant count] (0 = None, no payload), then the selected variant's payload only; read rejects a tag above the count | `serialize_int` over [0, count] + the selected arm's own call: `serialize_object` for a declared `type`, this table's row for that arm's type otherwise, and no call at all for a payload-free arm |
| `const(Value, Bits)` | the constant; read **rejects** any other value | `serialize_bits` + compare |
| `reserved(Bits)` | zeros; read rejects nonzero | `serialize_bits` + compare |
| `align` | zero-pad to the next byte boundary; read rejects nonzero padding | `serialize_align` |
| `f string(N)` | length in [0, N], align, then the used bytes — N = max length; the bound sizes the length prefix's bits | `serialize_string` with buffer N + 1 |
| `f bytes(N)` | identical shape: length in [0, N], align, then the used bytes | `serialize_int` + `serialize_bytes` |
| `f [N]T` | N elements, back to back | element per element |
| `f [..N]T` / `f [Min..N]T` | count in [Min, N] encoded relative to Min, then that many elements | `serialize_int` + the element loop |

Arrays: the element may be any scalar or named type; arrays of arrays are not
in v1 (wrap the inner array in a type). Runtime-count arrays carry their own
count on the wire — there is no separately-declared count field in v1. **An
array of a type is written INSTANCE BY INSTANCE and the alternative is reserved
rather than declined**: a COLUMN layout, all of field 1 then all of field 2,
costs the identical bits bitpacked and pays only behind a compression stage, so
the door is held open by the reserved `column` token (§4.11, schema#554) and no
byte moves today.

**Wire fidelity.** For every legal write, the bits are identical to the named
classic twins. On the *read* side, schema's generated readers enforce the
language's validation rules uniformly (e.g. the interior-null and UTF-8
rules of §4.7), which can be stricter than a
hand-written classic reader; acceptance is uniform across the targets, which
is what the conformance gates check.

**The count-range cap is lifted: `[..N]T` is bounded only by what the
count's integer range can express.** serialize.modern caps `array_n`'s count
range at 16 because each possible count is a separately spliced compile-time
path; schema's generated code uses an honest loop (§6.2), so it needs no cap.

### 4.4 Decisions: `if` — and `switch` is not in v1

Conditional serialization branches on a previously serialized field — a
back-reference. The branch itself costs no wire bits; the referenced field
was already paid for.

```
type Body
{
    position Vec
    at_rest  bool
    if !at_rest
    {
        velocity         Vec
        angular_velocity Vec
    }
}
```

- `if cond { ... } else { ... }` — `cond` is a previously serialized `bool`
  field, optionally negated. Wire = the taken side only. A `bool` field
  followed by an `if` on it produces the identical wire to serialize.modern's
  fused `branch`.
- **`switch` / `case` are reserved but not in v1.** The design is preserved
  here for its return: `switch field { case ... }` over a previously
  serialized integer or enum field; wire = the matching case's fields, a
  value matching no case serializing nothing, identically both directions;
  case labels are bare variant names for an enum subject and constant integer
  expressions for an integer subject; duplicate case values a compile error;
  `bits(N)` a legal subject; `case None:` legal. One corner rule survives the
  deferral because it binds enums generally: **a user-declared variant
  literally named `None` is a compile error** — the name is claimed by the
  implicit-`None` rule.

### 4.5 Back-references: the dominance rule

The referenced field must be declared **earlier in the same block or in an
enclosing block** — never in a sibling branch side, or inside an array
element. Equivalently: the referent is serialized on every path that reaches
the reference. This is a lexical-scope check in the resolver.

```
    has_delta bool
    if has_delta { ... }      // legal: same block, earlier — dominated
```

Forward references, references into a sibling branch side, and references to
array element fields are compile errors naming the offending reference and
the rule. The rule is stated over `if` sides; it extends unchanged to `case`
bodies when `switch` lands.

**Nested guards conjoin, so a branch that contradicts an enclosing guard on
the same field is a compile error naming both guards.** `if on { if !on
{ ... } }` fixes `on` both ways down one path: no field under the inner guard
is ever written or read, in any target. An `else` side counts as the guard it
is, so `if on { } else { if on { ... } }` is refused on the same rule, while a
branch that agrees with an enclosing guard stays legal.

### 4.6 Shape checks

All compile errors with positions:

- `bits`, `const`, `reserved` widths outside [1,64]; a `const` value that
  does not fit its width.
- **The fixed and 128-bit family rules** (serialize's static_asserts restated
  as language rules, so generated code cannot fail to compile):
  `fixed(I, F)` requires I ≥ 1 (the sign bit counts toward I), F ≥ 0, and
  I + F equal to a storage width — 8, 16, 32, 64 or 128; a `fixed` field
  requires `| min = A, max = B` in whole units, A ≤ B, both fitting the Q
  format's whole-unit domain [−2^(I−1), 2^(I−1) − 1] AND int64 (where the
  runtime's compile-time bound parameters live). `ufixed(I, F)` carries the
  same shape rules with the unsigned domain — I ≥ 1 still, bounds in
  [0, 2^I − 1] clamped to int64's ceiling — and its diagnostics name the
  `ufixed` spelling. `int128` requires `| min = A, max = B` (bare `int128` is
  a compile error — serialize has no raw signed 128-bit operation); `uint128`
  refuses `min`/`max` (ranged 128-bit is `int128`). Specified defaults cover
  `int128`/`uint128` (fit-checked like any integer) and `fixed`: a fixed
  default is declared in WHOLE UNITS (the same domain as the bounds, so no
  raw/units confusion is possible) and must be EXACTLY representable —
  value × 2^F an integer, no rounding rule involved — `1.0` and `0.5` are
  legal in Q2.30, `0.1` is a compile error naming the constraint. Storage
  initializes to the raw scaled integer.
- **A range that does not fit its declared storage:**
  `int8 | min = 0, max = 1000` is a compile error — the range determines the
  wire, the type name determines the storage, and a legal wire value the
  storage truncates would be silent corruption that passes read validation.
- **A one-sided integer range on a table field is the two-sided declaration:**
  on a field of a `table` or a `fixed table` whose type is an integer
  (`int8`..`int64`, `uint8`..`uint64`), `| min = A` alone means
  `| min = A, max = <the type's maximum>` and `| max = B` alone means
  `| min = <the type's minimum>, max = B` (docs/SPEC-TABLES.md §4). The
  one-sided spelling IS the two-sided declaration: the same projection, build
  version, lock line, tables baseline row, wire and generated code, byte for
  byte. A one-sided range is still refused by name on a float, a fixed-point,
  `int128` or `uint128` field, a timestamp or a named type, beside
  `resolution`, and on a field of a `type` body or a packet — the sentence
  below is scoped to those, save that `max` alone on `uint8`..`uint64` is the
  zero-minimum spelling everywhere (the attribute discipline below), so it never
  reaches this rule. A one-sided range whose given side excludes zero
  needs a default in range exactly as a two-sided one does.
- **A range that excludes zero requires a declared default in range:**
  `x uint8 | min = 1, max = 255` is a compile error, because zero
  initialization is the rule (§4.2) and a field whose range starts above zero
  or ends below it would be born outside its own range —
  `x uint8 = 1 | min = 1, max = 255` is the fix, on integer, `int128`,
  `fixed`/`ufixed` and compressed-float ranges alike. An array takes no
  specified default, so an array field's ELEMENT range must reach zero.

  **A field marked `| required` (docs/SPEC-TABLES.md §2.3) is exempt and
  takes no default:** its fresh value is the storage zero, which is outside
  the range, so the writer refuses the record until the field is set, and a
  stored record lacking it is `missing_required` on read. A declared default
  on such a field stays legal. The text form refuses the same absence: a JSON
  object that omits the key is refused, naming the field.

  **A counted array's COUNT bound is the stated exception, and it is legal.**
  `[A..B]T` with A above zero compiles with no declared default, because the
  count is born at A rather than at zero (§4.2) and so is never outside its
  own range at rest. The element range above is a different bound and still
  must reach zero.

  **A count outside [A, B] on the WRITE is caller error, and it is a
  write-side contract like every other (§5.1, row 3).** The count is
  refused by each leg's own mechanism in §5.1's table: a debug-only assert
  where the language's idiom is one (`serialize_assert` in C++ and C,
  `debug_assert!` in Rust, `Debug.Assert` in C#, `assert` in Java and Dart),
  and a refusal in every build where it is not (Go returns
  `serialize.ErrValueOutOfRange`, Elixir raises `ArgumentError`).
  The READ is untouched: a decoded count outside [A, B] fails the read in
  every build, in every packet target. What such a write leaves on the wire, where it
  completes at all, is DEFINED BUT UNSPECIFIED: a reader may refuse it, or
  may accept some other message.
  The write-side contract is not a compile error
  but the other half of the same rule, and it is stated here because it is
  the rule generated code cites. The count guards the element loop and the
  pack subtracts the low bound, so a count below A wraps to a large unsigned
  value, and a release build then drives the element loop over a
  fixed-capacity array with nothing left to stop it: a bad count is an
  out-of-bounds READ of the caller's array and an out-of-bounds WRITE of the
  stream buffer, whose capacity serialize.h makes the writer's contract
  (issue #52). That is the same exposure a `string(N)` or a `bytes(N)` length
  past its bound already carries, and it is the ruling's intent rather than
  an oversight of it — the debug build's assert is where a bad count is meant
  to be caught, which is why every target catches it there and why no target
  catches it in release.
  Settled 2026-09-07: "consistency matters. writing packets
  correctness is the caller's responsibility, and it is our duty to catch it
  with asserts in debug."
- **Attribute discipline:** an unknown attribute key, a key repeated, an
  attribute on a type that does not take it, `min` without `max`, and
  `resolution` without both bounds are compile errors, each naming the field
  and the legal vocabulary for its type. A signed integer requires both
  `min` and `max` when ranged. On `uint8`/`uint16`/`uint32`/`uint64`,
  `max` alone declares a range whose omitted `min` is 0: it has exactly the
  same projection and protocol id as `min = 0, max = B`. `min` alone on an
  unsigned integer remains a compile error; the storage maximum is not a
  declared bound. This omission rule does not extend to `uint128` (raw only)
  or `ufixed` (both bounds required).
- **Non-finite compressed-float parameters are rejected:** each of
  `min`/`max`/`resolution` (§4.3's triple)
  must be finite at float64 AND at float32, where every runtime evaluates the
  triple — the diagnostic names the parameter. The grammar cannot spell NaN
  at all — a float literal beyond the double's range is a parse error,
  constant arithmetic is overflow-guarded, division by zero is refused — and
  an integer constant too large for float64 is an error in ANY float position
  rather than a silent infinity; the checker still carries the NaN arm as
  defense in depth. The derived float32 subtraction and division must also
  remain positive and at most `4294967040`, the runtime's upper clamp; a
  triple that overflows or requires that clamp is refused. **The decode is normative**: a reader computes
  `q := f32(index) / f32(count)`, then `p := q * delta`, then `x := p + min`,
  each one float32 operation correctly rounded (round to nearest, ties to
  even), in that order, with no fused multiply-add and no wider intermediate
  (JavaScript rounds after each with `Math.fround`; C and C++ build with
  `-ffp-contract=off`, §7.2). The top step must dequantize to a finite float32
  by that decode, `float32(1 * delta) + min`: every parameter can be finite and that add can
  still round past the largest float32 (`min = 3 * 2^103`, `max` the largest
  float32), and such a triple is refused. A reader still refuses a dequantized
  value that is not finite, as `non_finite_float`, wherever the declaration
  reaches it unchecked (a hostile announcement, §3.3 of SPEC-TABLES). Fractional counts
  below one legitimately encode one step. Codec widths use
  `ir.CompressedFloatParams`' float32 arithmetic. The projection's `steps`
  token retains its historical float64 formula, alongside all three original
  parameters, to preserve existing protocol IDs; it is not the codec width.
- **Degenerate ranges: min == max is legal and costs zero bits.** A ranged
  integer, `int128`, `fixed` or `ufixed` field with equal bounds carries
  nothing on the wire; the reader recovers the value from the range alone
  (`min` — for fixed point, the raw `min << F`). The generators emit the
  write-side range refusal and no wire call at all, because a bit packer
  requires at least one bit — which also means generated code needs no
  degenerate support from any runtime. What stays an error: an INVERTED range
  (min > max) anywhere; `[Min..N]T` with Min ≥ N (`[N]T` is the degenerate
  spelling); `string(N)` with N < 2; `bytes(N)` with N < 1;
  `[N]T` with N < 1; `[..N]T` with N < 1; `resolution` ≤ 0. An empty `type`
  body is legal — zero wire bits, presence as the payload; a unit with
  no `.schema` files is an error.

  **An enum with no variants is legal.** It holds only the implicit
  `None = 0`, so its wire range is the degenerate `[0, 0]` and it costs zero
  bits — the value is recovered from the range alone, under the same rule as
  any degenerate range.
- **A packet counted array of a zero-bit element is refused:** an `[..N]T`
  whose element `T` encodes in zero bits — an empty `type`, a ranged integer
  or fixed value with `min = max`, or a type all of whose fields cost nothing —
  is a compile error, because the count alone would be almost the whole cost
  on the wire while the reader still materializes the declared bound in
  memory, whereas a fixed `[N]T` stays legal because its extent is a
  compile-time constant.
- **A derived size past the cap:** an array bound, a `string(N)` and a
  `bytes(N)` are capped at int32 one at a time (§4.3),
  and what they multiply
  to is capped too. A field's wire width, an array's whole storage, a record's
  storage and a `MaxBytes` buffer bound are each refused past 2^40 bytes
  (2^43 bits), with a diagnostic naming the field and the product, so no
  generated file can carry a size the arithmetic does not represent.
- **One flat namespace, and the compiler's claimed names:** all declaration
  kinds share one unit-level namespace (`const Foo` and `type Foo` collide),
  and no unit declares `ProtocolId`. The checker likewise refuses user names
  that collide with per-declaration generated symbols
  (`Write*`/`Read*`/`New*`, `*MaxBits`/`*MaxBytes`, companion length/count
  names, an enum's `Max`, a flags declaration's `Count`, a
  union's generated tag surface). Diagnostics name the generated
  artifact that claims the name. A short list of unit-scope names is claimed
  on the table layer's behalf as well, most of it only in a unit that declares
  a `table` and a handful of reflection spellings in every unit;
  SPEC-TABLES.md §11 states which is which and why, and a schema that declares
  no `table` is refused none of the rest.
- `| max = K` on an enum: an enum takes no headroom (§4.2).
- **Duplicate field names anywhere in one type — including across branch
  sides.** One name, one field, declared once. (schema owns the type, and
  unique names keep the flattened generated output unambiguous.)
- **Retired field, table and enum-value names:** a field, table or enum value
  name (or wire id under `was`) that the unit's committed `tables.baseline` or
  `schema.lock` records as retired cannot be reused in the same scope with a
  new type or meaning; the checker refuses it by name (`VERSIONING.md`).
  Re-adding a retired name with the same meaning is allowed only where
  `VERSIONING.md` says so (when `--update --reason` acknowledges the
  resurrection in `tables.baseline`, or when a `| deprecated` field in
  `schema.lock` remains at its locked slot with its locked type and meaning).
- Back-reference violations (§4.5); `if` conditions that are not `bool`
  fields.
- Cycles in type composition, undefined types, duplicate declarations,
  `package` mismatch.
- **Target-name safety:** a schema name is legal in EVERY supported language,
  whatever target is generated (2026-10-21; `docs/rulings.json`,
  `target-name-safety`: "generated output never puts out keywords in Y").
  Every command — `check`, `generate --lang L` for
  any L, and the rest — checks a declaration or field name against the
  reserved words of all seventeen languages: C, C++, C#, Go, Rust, Java,
  JavaScript, Dart, Elixir, Lua, Luau, Moo, Squirrel, Goose, Lobster,
  Python and Ruby. The words
  live in ONE table in the checker (a language's keywords and literals, plus
  the predeclared names its generated code would shadow: Go's universe block,
  Dart's dart:core types and Object members, Elixir's arity-0 Kernel
  imports); an emitter that tests the spelling it maps a name to reads its
  language's words from that table, never from a copy, and a port cannot
  register without its row. A name that is a reserved word in any language
  (`type`, `match`, `impl`, `func`, `class`, `end`, `after`, ...), or that
  collides with another name after Go export-casing (`atRest` → `AtRest`), is
  rejected, with one diagnostic per name listing every language it collides
  with; every collision in the unit is reported in the same run. Outside the Go escape and the platform
  names below there is no escaping machinery; rename at the source.

  **The reserved-word table.** The rule is an EXACT, CASE-SENSITIVE match of
  the schema name against the union of the rows below (`Self` and `self` are
  each Rust's; `String` is Dart's and `string` is not). This is the checker's
  table word for word (`internal/check`, `reservedLanguages`); a change to one
  is a change to the other. The `cs` and `unity` targets share the C# row.
  Python's soft keywords (`match`, `case`, `type`, `lazy`, `_`) are not in its
  row, and Ruby's `next`, `alias` and `defined?` are not in its row: those
  targets carry them.

  | language | reserved words |
  |---|---|
  | C | `auto break case char const continue default do double else enum extern float for goto if inline int long register restrict return short signed sizeof static struct switch typedef union unsigned void volatile while _Alignas _Alignof _Atomic _Bool _Complex _Generic _Imaginary _Noreturn _Static_assert _Thread_local alignas alignof bool constexpr false nullptr static_assert thread_local true typeof typeof_unqual _BitInt _Decimal32 _Decimal64 _Decimal128` |
  | C++ | `alignas alignof and and_eq asm auto bitand bitor bool break case catch char char8_t char16_t char32_t class compl concept const consteval constexpr constinit const_cast continue co_await co_return co_yield decltype default delete do double dynamic_cast else enum explicit export extern false float for friend goto if inline int long mutable namespace new noexcept not not_eq nullptr operator or or_eq out private protected public register reinterpret_cast requires return short signed sizeof static static_assert static_cast struct switch template this thread_local throw true try typedef typeid typename union unsigned using virtual void volatile wchar_t while xor xor_eq` |
  | C# | `abstract as base bool break byte case catch char checked class const continue decimal default delegate do double else enum event explicit extern false finally fixed float for foreach goto if implicit in int interface internal is lock long namespace new null object operator out override params private protected public readonly ref return sbyte sealed short sizeof stackalloc static string struct switch this throw true try typeof uint ulong unchecked unsafe ushort using virtual void volatile while` |
  | Go | `break byte case chan const continue default defer else fallthrough false for func go goto if import interface map package range ref return select struct switch true type unsafe var append cap clear close complex copy delete imag len make max min new panic print println real recover any bool comparable complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr iota nil` |
  | Rust | `abstract as async await become box break char const continue crate do dyn else enum extern false final fn for if impl in let loop macro match mod move mut override priv pub ref return self Self static struct super trait true try type typeof unsafe unsized use virtual where while yield` |
  | Java | `abstract assert boolean break byte case catch char class const continue default do double else enum extends final finally float for goto if implements import instanceof int interface long native new package private protected public return short static strictfp super switch synchronized this throw throws transient try void volatile while true false null var yield record _` |
  | JavaScript | `await break case catch class const continue debugger default delete do else enum export extends false finally for function if implements import in instanceof interface let new null package private protected public return static super switch this throw true try typeof var void while with yield __proto__ __defineGetter__ __defineSetter__ __lookupGetter__ __lookupSetter__` |
  | Dart | `assert break case catch class const continue default do else enum extends false final finally for if in is new null rethrow return super switch this throw true try var void when while with bool double int num String List Object Endian ByteData dynamic hashCode runtimeType toString noSuchMethod` |
  | Elixir | `true false nil when and or not in fn do end catch rescue after else node self make_ref binding` |
  | Lua | `and break do else elseif end false for function goto if in local nil not or repeat return then true until while` |
  | Luau | `and break do else elseif end false for function if in local nil not or repeat return then true until while continue export type typeof` |
  | moo | `and break do else elseif end false for function if in local nil not or repeat return then true until while continue export type typeof` |
  | Squirrel | `while do if else break continue return null function local for foreach in typeof base delete try catch throw clone yield resume switch case default this class extends constructor instanceof true false static enum const __LINE__ __FILE__ rawcall` |
  | Goose | `as block break const continue else enum export extern false fn for from guard if import in inline let loop match namespace null pad recursive return reusable self simd struct thread_fn true type var varint while` |
  | Lobster | `nil return class struct import int float string any void def fn is from program private resource enum enum_flags typeof var let pakfile switch case default out_of_range namespace not and or attribute if for while super constructor guard abstract union member member_frame static static_frame operator elif else break continue bool true false` |
  | Python | `False None True and as assert async await break class continue def del elif else except finally for from global if import in is lambda nonlocal not or pass raise return try while with yield` |
  | Ruby | `and begin break case class def do else elsif end ensure false for if in module nil not or redo rescue retry return self super then true undef unless until when while yield __FILE__ __LINE__ __ENCODING__ BEGIN END` |

  A NEW language adds its row here and in the checker's table in the same
  change, before its target registers (the compiler refuses to register a
  target whose language has no row); from that change on, its words are
  refused for every target.
- **Platform names are the emitter's to carry.** A name no language reserves
  can still be one a target's platform defines, and where the target can
  say the name, its emitter does and the checker accepts it. A platform name
  some target's emitter still spells unqualified is refused for every target
  instead (platform-name safety, below). In C and C++ a
  declared type or table may spell a libc type, function or macro
  (`table uint8_t`, `table memcpy`, `type NULL`): the emitters write the
  declared types under a
  marker the pass after them maps back (`internal/codegen/cqualify`), so the
  emitter's own `uint8_t`, `memcpy(` and `NULL` stay the platform's. C++
  then names the platform's from the global root where a declared type hides
  it (`::uint8_t`, `::memcpy(`), and a type spelled like a macro the
  headers define takes its C++ spelling with one trailing underscore
  (`type NULL` is `struct NULL_`); C prefixes every declaration with the
  package already. A C header's include guard keeps the file base's case and
  spells every other byte in hex (`my_file.schema` guards with
  `SCHEMA_PROBE_my_5Ffile_h`), so no two files share one.
  C# names `global::System.Math`, and a unit with a declaration named in
  lowercase letters only disables CS8981 in its generated files. Elixir
  lowers a declaration to the module `<Ns>.<Name>` with its first letter
  raised (`enum kind` is `Probe.Kind`). Ruby spells a declaration whose
  name is no Ruby constant as the constant it maps to: a const in
  SCREAMING_SNAKE_CASE (`const max_items` is `MAX_ITEMS`), every other
  declaration in UpperCamelCase (`enum kind` is `Kind`, `table max_items`
  is `MaxItems`, and a union's tag module is that name and `Type`); a name
  that is already a constant is spelled as written. Every one of these is the target's
  spelling and nothing else: the wire name, every id, every projection, the
  descriptors and every diagnostic keep the schema name. The cases are
  `testdata/name-buildability-emit`, built by each target's toolchain.
- **The Go escape.** Go is the one target that carries a reserved word
  instead of refusing it. In every command, a name that is one of Go's words
  in the checker's list (a Go keyword, or a predeclared identifier the Go
  output would collide with, such as `byte` or `true`) is not refused in
  these positions:
  (1) a field name, a union arm name, and an enum or flags variant: Go never
  emits these bare. A field and an arm are emitted under their exported
  spelling (`select` → `Select`, `select_count` → `SelectCount`), a variant
  under its declaration's name followed by the variant (`Kind { go }` →
  `Kindgo`), and no Go keyword or predeclared identifier is spelled either
  way, so no escape is needed;
  (2) a `table` name, which Go emits verbatim as the type's identifier, is
  emitted as the name followed by ONE underscore: `table func` is
  `type func_ struct`, and every Go name derived from the table takes the
  escaped spelling (`func_Reset`, `func_Measure`, `func_Load`).
  The escape is the Go spelling and nothing else: the wire name, every id,
  the JSON keys, the projections (the protocol id's, the build version's,
  the fixed layout's), the descriptors' and the view's names, and every
  diagnostic keep the schema name, unchanged, so a table's Go output and its
  C++ output carry one identity. The escape cannot collide with a generated
  name: a Go word is lowercase letters only, every name generated from a
  declaration joins that declaration's name to a capitalised verb or prefix
  (`Reset`, `Write`, `Init`, ...), and §6.1's length, count and presence
  companions are members inside the type rather than package-scope names, so
  `w_` and `w_Verb` are spelled by nothing generated except the escaped
  table's own. A declaration actually named `w_` (or one whose generated
  names include an escaped table's) is refused by name, as a collision with
  the escape, in a run that generates Go. Every other declaration kind
  (`type`, `enum`, `flags`, `union`, `const`) and the package name keep
  refusing Go's words by name until the Go emitter carries the escape for
  them. The escape exempts Go alone: a word Go reserves that another
  language also reserves (`new`, `var`, `true`, ...) is still refused by name
  for that language, so only a word Go alone reserves reaches the Go output.
  **The output never calls a predeclared function a carried name could
  shadow**: an escaped table is a package-scope type, so the emitted code
  allocates by composite literal (`&T{}`) and sizes by
  `unsafe.Sizeof(*(*T)(nil))` rather than through `new`.
  **Go's predeclared identifiers are Go words.** The Go list carries the whole
  universe block: the builtin functions (`append cap clear close complex copy
  delete imag len make max min new panic print println real recover`), the
  predeclared types (`any bool byte comparable complex64 complex128 error
  float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16
  uint32 uint64 uintptr`) and constants (`true false iota nil`). A schema name
  equal to one takes exactly what every other Go word takes: a table is
  escaped (`table len` is `type len_ struct`), a field, union arm or variant is
  carried under its exported spelling, and every other declaration kind and
  the package name are refused by name in every command
  (the names the schema grammar already reserves, `bool`, `int32`, `string`
  and the rest, never reach this rule). Proved by `TestGenerateGoCompilesGoOnlyWords`
  (each word Go alone reserves, as a table and a field, builds),
  `TestGenerateGoRefusesGoReservedWords` (each Go word as a `type` is
  refused) and, for every language, `TestEveryReservedWordAsEveryNameKindIsRefused`
  (internal/check: every word of the table in every name position).
- **Package-name safety:** the package ident maps to every target's
  namespace/module/package concept verbatim (§6.1), which exposes it to three
  collision classes no declaration or field name can hit, each refused with a
  diagnostic naming the mechanism and the fix (rename the package), whatever
  target is generated. (1) A reserved word of any supported language: `package for` would generate `namespace for` and
  `package for`. (2) A C standard library identifier visible at C++ namespace
  scope — functions, types, and object-like macros of the C11 headers, which
  implementations also declare in the global namespace: `package exit` would
  generate `namespace exit`, which clang refuses against `<cstdlib>`. The
  refused set is a curated, per-header list in the checker; exact
  case-sensitive match (C++ namespaces are case-sensitive), so `exits`,
  `exit2` and `Exit` stay legal. (3) The name `main`, which makes the
  generated Go a program package that cannot be imported.
- **File-name safety:** a schema file's basename names its generated header
  (`Math.schema` emits `Math.h` in C++ and in C), so a basename spelling a C
  standard header is a compile error naming the file, matched
  case-insensitively against the standard's own closed list: with the
  generated directory on the include path, `Math.h` answers
  `#include <math.h>` and the whole libm surface disappears with nothing in
  the build naming the schema. The C++ headers' bare spellings are out of
  scope, because every generated name carries an extension and `<cmath>` has
  none.
  **Every target can spell every basename the checker accepts** (Rowan's
  ruling, 2026-11-21: a unit `schema check` accepts generates code that builds
  and loads in all 18 targets; strict wins, the same in every language). A
  basename names a module (Rust, Python, Ruby, Elixir, Lua, Luau, moo), an
  import (Goose, Lobster), a class file (Java, C#) or an include guard (C,
  C++), so whatever target is generated it is refused, naming the file and the
  targets that cannot express it, when it is:
  (1) not an identifier (`[A-Za-z_][A-Za-z0-9_]*`: `1x`, `my-file`);
  (2) a reserved word of any of the seventeen languages (the one table
  above), matched as written, and lowercased for Rust, which lowercases the
  basename into its module (`Enum.schema` is `mod enum`); Goose and Lobster
  import the basename as written, so `Def.schema` stays legal;
  (3) started with `_`, which the go tool reads as leaving the file out of
  the package and the Python package reserves;
  (4) the name of a standard module or of the runtime some target emits
  beside the generated modules: Lua's standard libraries (`coroutine`,
  `debug`, `io`, `os`, `package`, `string`, `table`, `utf8`, `math`), which
  `require` answers first; Rust's `core`, `std`, `main` and `lib`, lowercased;
  Goose's `std`, `main` and scalar types (`bool`, `i8` ... `u64`, `f32`,
  `f64`); `init`, which Luau and moo resolve to the directory's own module;
  `serialize`, and any basename starting with `serialize_` or `schema_`
  (the runtimes' module families); the support files `SchemaRuntime` (C),
  `PacketRuntime` (Elixir), `Schema` (Dart), `Int128` and `UInt128` (Dart,
  Java) and `descriptors` (Lobster), ignoring case; and `InvalidValue`,
  `PROTOCOL_ID` and `Refused`, which the Python package's `__init__.py`
  exports;
  (5) a Go build constraint in the file the Go target writes (`<base>.go`): a
  `_test` suffix, or a `_<goos>`, `_<goarch>` or `_<goos>_<goarch>` suffix;
  (6) equal, ignoring case, to another basename of the unit, because a
  case-insensitive file system (macOS, Windows) holds one file for the pair;
  or (7) equal, ignoring case, to the unit's view file name (SPEC-TABLES.md
  §8.5), which Lobster spells `<package>View`.
  The corpus that proves each rule is testdata/name-buildability: the checker
  holds every row's verdict in the fast lane, and the nightly
  (tools/namebuild) generates every accepted row in all 18 targets and builds
  and loads it.
- **Platform-name safety:** a declaration is a top-level symbol beside the
  names a target's generated code spells unqualified and cannot qualify, so a
  declaration named like one is refused for every target, naming the target:
  Rust's primitive types and crates (`u8` ... `u128`, `usize`, `i8` ...
  `i128`, `isize`, `f32`, `f64`, `str`, `std`, `core`), the same scalar names
  in Goose's namespace, the `dart:typed_data` list classes the Dart output
  imports unprefixed (`Uint8List` and the rest), the packages the Go output
  imports (`atomic`, `base64`, `binary`, `errors`, `fmt`, `goruntime`,
  `math`, `slices`, `strconv`, `sync`, `time`, `utf8`), Luau's and moo's
  `buffer` library, C#'s `Debug` and `InlineBuffer<N>` (`InlineBuffer4`,
  any length N), the 128-bit support classes `Int128` and
  `UInt128` (Dart, Java), Dart's built-in identifiers, which can name no
  class or extension type (`abstract`, `as`, `covariant`, `deferred`,
  `dynamic`, `export`, `extension`, `external`, `factory`, `Function`, `get`,
  `implements`, `import`, `interface`, `late`, `library`, `mixin`,
  `operator`, `part`, `required`, `set`, `static`, `typedef`), Elixir's
  support module `PacketRuntime`, and every macro the serialize runtime
  header `serialize.h` defines, which the generated C++ includes (C++: a
  function-like macro such as `write_int` or `serialize_fixed` expands at
  the `(` of a value-initialised `E()` or a conversion `E( v )`, an
  object-like one such as `SERIALIZE_DEBUG` everywhere; the 94 of serialize
  v2.1.6). A field or a union arm may take such a name: a member is spelled
  only after `.` or as a declarator, where no function-like macro reaches. A
  reserved word or a claimed name above takes its own diagnostic instead.
- **Generator-name safety:** the names generated code declares for itself
  inside its functions (locals, parameters, loop variables: `v`, `r`, `w`,
  `kind`, `len`, `at`, `vid`, ...) never hide a schema name, so a name the
  checker accepts may be any of them, as an enum, a field or a union arm, and
  is never refused for it. An emitter spells a schema name where no local of
  its own can reach it (the Dart table libraries spell an enum whose name
  starts lowercase through the import prefix `$enums`, which no schema
  identifier can spell) or names its locals so none can equal one (the Dart
  `enumName<E>` parameter is `$value` for an enum named `value`; the C++
  table header spells a declared name that starts lowercase from the
  global root, `::<package>::name`, wherever a parameter, a local, a loop
  variable or a lambda's parameter of the same name may be in scope: the
  reset `value.many[tail] = ::probe::count();`, the descriptors'
  conversions `::probe::v( v )` and the enum codecs' parameter types,
  `TableEnumRef( TableIds & ids, ::probe::ids value, ... )`; a name that
  starts with a capital is spelled bare, as before, since no generated
  local does). A field or an arm named like a libc type the unit also
  declares (`int32_t`) stays a member in C++: the pass that writes the
  emitter's own uses of the platform's type as `::int32_t` leaves a
  member's declarator (`Inner int32_t;`), its reads in a member function
  (`return int32_t;`, `&int32_t`) and `offsetof( T, int32_t )` bare. Where a
  target has no spelling a schema identifier cannot take, a generator-owned
  name carries the prefix `schema_`, which the checker refuses on every
  declaration (the Go descriptor closures' parameter `schema_v`, the Java
  `enumName<E>` parameter `schema_value`, the Go union record's payload
  extent `schema_payload`). A name a generator derives from schema names is
  a one-to-one function of them (two declarations never derive one name:
  the Dart text form's helpers are `schema_textName_<E>` and
  `schema_textFromName_<E>`, not `<e>Name` and `<e>FromName`, which met at
  `daysFromName` for enums `days` and `daysFrom`), and it is spelled by the
  emitter, never made by rewriting emitted text that holds schema names (a
  rewrite of `depth` or `SaveBody` reaches a field or arm of that name). A
  Dart union's tag type does not implement int, so an arm may share a name
  with any int member (`sign`, `floor`, `isNaN`). A name a target reserves
  outright is refused at check for every target, naming it: a declaration
  spelled `main` in Dart, which reserves `main` for the entry point.
  The Rust packet layer spells an enum as a tuple struct, which no let,
  parameter, loop or match binding may shadow, so every binding the Rust
  packet emitter declares, every binding of the table files that glob-import
  the crate (the fixed, message, block and cook modules and the message and
  cook runtimes), and the cooked union setter's parameter, carries the
  `schema_` prefix no declaration may take (`schema_value`,
  `schema_stream`, `schema_c0`, ...). A helper derived from two names is
  injective: a Rust table enum's JSON names are its associated
  `json_name` and `from_json_name`, never free functions spelled from its
  name, which `days` and `daysFrom` would share. What a target cannot
  rename is refused at check for every target: Rust's 2024 keyword `gen`,
  and the modules the generated crate's lib.rs declares (each file's
  lowercased basename always; with tables, `tables`, the table runtimes
  and each file's `_table`, `_cook`, `_records` and other table modules).
  The proof is the corpus rows `n_internal_*` of
  testdata/name-buildability: every such name the table emitters of all 18
  targets declare, each used as an enum, a table field and a union arm, and
  the nightly builds every row in every target. A (target, row) that does
  not build yet is written in the corpus's owed.txt with its cause, an exact
  set: the nightly fails on a failure the ledger does not name and on a
  ledgered pair that builds.
- **Emitter name rules:** the checker also runs the rules a target's
  emitter holds itself (for Ruby and Python, the emitter's whole name check
  under every surface a generate can select: a Ruby declaration's constant,
  as mapped above, is none the interpreter or the generated runtime defines
  and no other declaration's, so `foo_bar` beside `FooBar` is refused; a
  Python package is no standard-library module and no declaration a
  builtin; in both, no field or arm starts with `__` or the helper prefix
  `_s_` or spells a member the generated class defines; for Goose, the
  target's whole generate, so every name two writers of the one Goose
  namespace both declare (`_fleetFields` for a table `fleet` beside an enum
  `_fleetFields`) and every refusal by name it makes are the checker's, and a
  Goose namespace is no reserved one; for both C# targets, no declaration
  named `unmanaged`, the constraint keyword the generated
  `where T : unmanaged` spells, which a type of that name in the unit's
  namespace would replace; for Lobster, no declaration named like a Lobster
  keyword or the float literals `nan` and `infinity`, which its lexer never
  reads as an identifier) and the C and C++ wire-header name
  (`<Base>Wire.h`, so `Other.schema` beside `OtherWire.schema` collides), and
  a member (a field of a `type` or `table`, or a union arm, packet or
  table-closure) spelled like a named type some member of the same
  declaration is declared with, its own or a sibling's (an enum `kind`
  beside a field or arm `kind kind`, or `kind Kind2` beside `mode kind`: C++
  refuses the member as a declaration that changes the meaning of the type
  name, comparing the name as written, and Dart as a member that hides the
  type in the class body, comparing its lowerCamel spelling, so a field
  `Kind kind` is refused for Dart; `kind Kind` is two names in every target
  and builds, as does a field `kind` on a declaration none of whose members
  uses the type `kind`), and
  refuses for every target, naming the target, a unit one of them refuses,
  so those names are refused at check rather than at generate. Every refusal
  by name a target makes at generate is one of these, or one of the rules
  above: the name-buildability nightly generates every accepted row of
  testdata/name-buildability in every target
  (compiler, `TestEveryAcceptedCorpusRowGeneratesEverywhere`), and the
  fast lane holds that each emitter-rule row is refused at generate once the
  rules are taken away (`TestEmitterNameRulesAreTheOnlyGuard`). Where an
  emitter can keep two generated names apart it does, and nothing is refused: C gives every type
  the suffix `_t`, even a name already ending in `_t`, so `placed` and
  `placed_t` are `<pkg>_placed_t` and `<pkg>_placed_t_t`; the Goose view
  names a vocabulary's rows `_<name>VocabularyRows`, a suffix no other Goose
  name ends in, so an enum `fooView` beside `foo` builds; the Elixir file
  module steps aside to `<Base>File` when a declaration lowers to its name
  (an enum `other` beside `Other.schema`).

### 4.7 Strings and byte blocks — byte strings, one shape

**`string(N)` and `bytes(N)` are the same construct with two names**: N is
the max length; the wire is length in [0, N], align, then the used bytes;
storage is a pre-allocated fixed buffer plus a used count. The declared bound
exists for exactly one reason — it sizes the length prefix's bits.

**`string(N)` payloads are well-formed UTF-8, and the reader enforces it.**
The wire shape is unchanged and identical to `bytes(N)`. What the `string`
spelling adds is a read-side rule, stated once here and holding in every packet
target, in every build mode: **a payload that is not well-formed UTF-8
fails the read.** Not well formed means not well formed under Unicode Table
3-7, so overlong forms, surrogates encoded in UTF-8, code points above
`10FFFF`, truncated sequences and the bytes `0xFE` and `0xFF` all fail. This
is classic `serialize_string`'s own rule, mirrored exactly. **A refusal is
terminal** (§5), and refusal is the only conforming answer: no target traps,
panics or aborts on a malformed payload. An application with genuinely
arbitrary payloads uses `bytes(N)`, which remains exactly that.

Beneath the encoding rule, `string(N)` carries **bytes excluding 0x00** —
all generated readers reject interior nulls, and writes check them in every packet target, by the leg's own mechanism (§5.1) (NUL
is valid UTF-8, so the interior-null rule is its own, stricter check).
`bytes(N)` is the same wire with no interior-null rule and no encoding rule.
The byte-string tightening is what lets the targets agree:

- Classic C++ `serialize_string` is strlen-based — it cannot represent
  interior nulls; a writer in another language must not be able to produce a
  payload the C++ reader silently truncates.
- Rust `String` storage would heap-allocate per value, which §6.1 forbids,
  so Rust storage stays a fixed byte buffer and the encoding rule is a
  validation pass over those bytes rather than a conversion into a native
  string.

**A successful read terminates the C string.** In C and C++, a successful
read writes the **zero byte at index `length`**, always, so the buffer is a
valid C string after every accepted read. That is what the `+ 1` in those
two storage rows is for (§6.1). In C#, Rust, Java, JavaScript, Dart,
Elixir and Go, the used length is the truth, and a successful read writes
nothing past it, under §5's tail rule.

For every legal write the wire bits are identical to `serialize_string` over
a buffer of N + 1.

**Every packet target uses the same framing** — length over [0, N], then
align, then raw bytes. MOO emits a runtime `serializeString` call on both write
and read, and Python a runtime `serialize_string` call on both; C, C++, C#, Rust, Java, JavaScript, Dart, Elixir, Go, Lua, Luau,
Squirrel, Goose and Lobster compose the framing from primitives. This is a
generated-code consequence, stated so no backend discovers it late: the
runtimes' `serialize_string` is the **wire oracle** for `string(N)`, not
necessarily the emitted call. C# and Rust have no alternative: the §6.1
storage rules make the runtime string method unusable there — C# stores a
byte buffer but `SerializeString` takes `ref string`; Rust stores a byte
buffer but `serialize_string` takes `&mut String`, which allocates.
Dart, Java and Elixir have no runtime to call.
C++, C, Go and JavaScript may use their runtime string call for the framing
and do not. **The encoding check and the interior-null check hold in every packet
target, in every build.** MOO gets both checks from its runtime
`serializeString` call; the other packet targets enforce them from their
emitted read paths. Dart, Java and Elixir have no runtime at all, while
classic C++ read appends `'\0'` and would silently truncate.

**Goldens.** The read-side rule is pinned to serialize's shared corpus
(`conformance/string.txt`), which a `string(15)` field reproduces exactly,
its 4-bit length field being the corpus's `buffer_size` 16. The thirteen
refused vectors are `string-refuse-overlong-two-byte-nul`,
`string-refuse-overlong-two-byte-slash`,
`string-refuse-overlong-three-byte-slash`,
`string-refuse-surrogate-encoded-in-utf8`,
`string-refuse-low-surrogate-encoded-in-utf8`,
`string-refuse-code-point-above-10FFFF`, `string-refuse-five-byte-sequence`,
`string-refuse-lone-continuation-byte`,
`string-refuse-continuation-byte-after-ascii`,
`string-refuse-truncated-two-byte-sequence`,
`string-refuse-truncated-three-byte-sequence`, `string-refuse-byte-fe` and
`string-refuse-byte-ff`. Each is pinned beside the accepted vector the
corpus pairs it with, so a reader that refuses a byte class wholesale fails
an accept: `string-accept-shortest-two-byte-sequence`,
`string-accept-shortest-three-byte-sequence`,
`string-accept-just-below-the-surrogate-block`,
`string-accept-just-above-the-surrogate-block`,
`string-accept-astral-code-point`, `string-accept-the-largest-code-point`,
`string-accept-the-same-two-byte-sequence-completed` and
`string-accept-the-same-three-byte-sequence-completed`.

**Text is UTF-8 and nothing else.** There is no wide text: a program that
holds `wchar_t`, UTF-16 or UTF-32 text converts it to UTF-8 at its own
boundary (§4.12).

### 4.8 Unions — `union`, first-class one-of fields

A `union` declares a type that holds **at most one** of a named set of
payloads — first-class tagged-union machinery as a declarable type,
replacing the bool-guard idiom (`has_box bool` / `if has_box { box
BoxCollider }` repeated per shape), which spends one bit per absent arm and
makes illegal states representable — zero payloads, or several at once.

```
union ColliderShape
{
    box     BoxCollider
    sphere  SphereCollider
    capsule CapsuleCollider
    hull    HullCollider
}
```

An arm is a FIELD LINE, so an arm's type is any type a field's is, and an arm
may name no type at all:

```
union Value
{
    count  int32 | min = 0, max = 100
    label  string(64)
    offset Vec3
    ping
}
```

- **Grammar.** `union` is contextual like `flags`: `union ident { ... }`
  declares a union; `union` remains usable as an ordinary name everywhere
  else. **A body row IS a field line**, and the two are one shape under two
  productions (§4.2): `Field` carries a default and the optional `?`, and
  `UnionVariant` carries neither. A row is a variant name (field-style
  lower_snake, unique within the union), then the arm's type, then the
  value-shaping attributes that type takes: `| min`, `| max`, a compressed
  float's range and resolution — plus TAGS, which every declared item takes
  (§4.2), and `was`, the arm's rename (§4.2), including a bare-name arm,
  whose qualification section can hold nothing else. **A row that is a BARE
  NAME is an arm with no payload**
  (below). **What a row may not take is SPEC-TABLES.md §2.6's list**, each
  refused by name. A union FIELD likewise takes no valued
  attribute and no `= default` (it zero-initializes to None, joining
  arrays, strings, bytes and composites in §4.2's no-override
  list).
- **An arm is any field type, or none.** A variant's payload is what a
  field's type can be: a scalar with its bounds, a compressed float, a
  `fixed(I, F)`, a 128-bit integer, an `enum`, a `flags` mask, `string(N)`,
  `bytes(N)`, a bounded array `[N]T` or `[..N]T`, a declared
  `type`, another union, and, inside a table closure, a `table` and a pointer `*T`
  (SPEC-TABLES.md §2.6). **An arm may also have NO PAYLOAD**, written as
  its name alone: the arm selects and carries nothing, which is what a
  one-of wants for a case that is a fact rather than a value. It is not
  `None`, which says no arm was selected at all. Composition cycles through
  unions are compile errors exactly like type cycles (a payload that
  contains its own union has infinite size), and an arm whose type is a
  union joins that graph like any other edge. A union with **zero variants
  is legal**, mirroring the empty enum (§4.6): it holds only None, its tag
  range is the degenerate [0, 0], and it costs zero bits.
- **A union with an arm whose PAYLOAD is not a declared `type` is a
  TABLE-CLOSURE construct** (SPEC-TABLES.md §2.6, §11) — a `table` arm, a
  pointer arm, and an arm whose payload is a scalar, an enum, a flags mask,
  a string, a `bytes` or an array: its shape is emitted beside the tables,
  and a `type` body refuses it by name, naming the arm. **The packet wire's
  rule is nevertheless fixed, so no port guesses it**: an arm rides after
  the tag as the field encoding its type already has on this wire, a bounded
  integer in its minimal bits, a compressed float in its steps, a string in
  §4.7's form, and nothing new is encoded. What waits is that encoding in
  the packet backends, which is the named follow-on (SPEC-TABLES.md §15).
- **A PAYLOAD-FREE arm is not in that class.** It has no payload to place,
  so there is nothing for a port to guess: it rides the packet wire as its
  tag alone (the wire bullet below), and a `type` body takes it. `check` is
  target-neutral and accepts it, as it accepts every construct some target
  carries. **Every packet target carries payload-free arms on the packet wire.**
  C and C++ emit no member for such an arm; selecting it sets the tag alone.
  If no arm has a payload, their generated struct holds only its tag, with no
  empty storage union. The table side is C++ only (SPEC-TABLES.md §11, §15).
- **The implicit None row.** Entry 0 of every union is **None — no
  payload** — mirroring the enum sentinel-zero convention: optionality
  rides in-band as the natural stream terminator, a zero-initialized
  union field IS the empty union by construction (zero-value lists in §4.2
  and §5 include "None for a union"), and no separate has-flag exists to
  disagree with the tag. **Reserved variant names are checked over the
  EXPORTED spelling**: any variant whose exported form (the field-name
  mapping) is `None` or `Max` is refused — `none` and `max` included, not
  just the literal spellings. `Count` is not reserved on a union: no tag
  enum carries a `Count` member.
- **The tag enum is generated, named `<Union>Type`**: `None = 0`, then
  each variant **in declared order**
  (exported spelling per target, the field-name mapping), dense from 1, then
  the exported `Max` extent. Storage is per the enum storage rule, the
  smallest unsigned integer fitting max. A tag enum carries the same three
  parts a declared enum carries, so a reader logging which message arrived
  reaches for the enum's own surface and finds it. Declared order, not sorted: a
  union is one declaration whose author states the order, exactly as an
  enum's variants do — and reordering variants is a wire change (see id,
  below), so the spelling of the source is the truth of the wire.
  `<Union>Type` and its member constants are claimed names, and the claimed
  set covers generated-vs-generated collisions too — two declarations whose
  generated symbols collide are refused as one namespace. **Generated sets
  are usable in constant expressions and nowhere else**: `<Union>Type.Max`
  works in integer expressions (§4.2); no generated set is a declarable
  field type. Variant names pass
  the same target-name safety and post-export uniqueness rules as field
  names (§4.6): a variant named any language's reserved word is refused, and
  two variants whose exported spellings collide (`box_a`/`boxA`) are
  refused.
- **The tag enum carries a DEBUG-NAME function in every target**, on the
  declared enum's rule (§4.2's exported sets): it takes any wire value,
  out-of-set included, and returns the variant's spelling or a fixed
  unknown marker. It is for logs, tooling and diagnostics, it is on no read
  path and no write path, and no generated code calls it. Each target spells
  it its own way, for the tag enum `WeaponFireType`:

  | target | debug name |
  |---|---|
  | c | `enum_name_weapon_fire_type` |
  | cpp | `EnumName`, overloaded on the enum |
  | cs | `EnumNameWeaponFireType(ulong)` |
  | dart | `enumNameWeaponFireType(int)` |
  | elixir | `enum_name_weapon_fire_type/1` |
  | go | `EnumNameWeaponFireType(WeaponFireType)`, which returns its `String()` |
  | java | `enumNameWeaponFireType(long)` |
  | js | `EnumNameWeaponFireType(value)` |
  | rust | `enum_name_weapon_fire_type`; `as_str()` and `Display` too |

- **A TABLE-CLOSURE union's tag shape carries the same surface.** It is a
  different emitter, written beside the tables rather than among the packet
  declarations (docs/SPEC-TABLES.md §2.6), and it emits `None`, the variants,
  `Max` and the debug-name function, because it is the same construct
  to a reader. The table layer is the C++ reference's, so the shape has one
  emitter where the packet shape has one per packet target.
- **The wire.** This bullet is the TYPE wire's, which a union of declared
  `type` arms rides and a table-closure union does not ride at all (above).
  The tag encodes in **minimal bits for `[0, variant
  count]`** (the enum wire rule), then **the selected variant's payload
  only**, the payload being that arm type's own encoding whatever the type.
  **A payload-free arm is the tag alone.** It costs what tag 0 costs, and
  the two are told apart by the tag's value and by nothing else.
  Tag 0 = None costs the tag bits and nothing else. The read path
  **rejects a tag above the count** — refusal, never clamping, the ranged-
  integer rule. MaxBits = tag bits + the largest payload's MaxBits; a union
  no arm of which carries a payload has MaxBits equal to its tag bits.
  `Write<Union>` ASSERTS the tag before it rides. An out-of-set tag value in
  storage is a value off its declaration like every other, and it follows
  §5.1 (row 6) exactly: a debug-only assert wherever the language's idiom is
  one (C++, C, C#, Java, Dart), unrepresentable in Rust because the tag IS
  the enum discriminant, and a refusal in every build where the language has
  no such idiom. What a build whose check is compiled out writes for an
  out-of-set tag is DEFINED BUT
  UNSPECIFIED, and not bytes every reader is guaranteed to refuse: no arm is
  selected, so the payload the tag names never rides, but C++ writes no tag
  bits at all while C writes the tag unmasked — a 2-bit tag holding 4 rides
  as `00`, a legal `None`, with the spilled bit landing in whatever follows.
  A shifted-but-legal parse is reachable from either. The READ rejects a tag above the
  count in EVERY build, in every packet target.
- **Selection uses ordinary construction (§4.2).** Selecting an arm with a
  payload constructs it with the declared defaults, recursively. Application
  code initializes the payload before populating it and setting its tag;
  assigning the public tag alone does not initialize storage. A payload-free
  arm selects by setting its tag alone; it has no payload to initialize. A
  read performs this construction before decoding the selected payload on
  EVERY selection, including when the tag repeats. Mutable managed targets
  reuse their allocated objects and buffers in place. The payload then follows §5's normal decoding
  rules, including the treatment of untaken branches. Arms not selected by a read are
  unspecified: in the C/C++ union representation their bytes are
  indeterminate; in mutable targets whose storage lays every arm out separately
  (Go, C#, JS, Dart, Java) an unselected arm keeps whatever it last held — the reused-
  storage discipline (§5's stale-tail carve-out extends to unselected union
  arms; whole-object comparison in the conformance matrix is over a fresh
  output or the selected arm). Consumers read the selected arm only. Nothing branches on
  a union's tag in v1 — `if` takes bools only (§4.4) — and a `switch` over
  `<Union>Type` is ruled-not-now, banked with §4.4's switch design.
- **The arm setter (C++; C mirrors it, #449).** Selection is ONE call, so the
  tag and the arm cannot disagree. The generated C++ union struct carries a
  member function `Select<Variant>()` for every arm, `<Variant>` the arm's
  exported spelling (its tag member's). For an arm with a payload it sets the
  tag, constructs the arm in place with its declared defaults (the
  construction above) and returns a reference to the fresh arm, for the
  caller to populate: `shape.SelectSphere().radius = 2.0f;`. For a
  payload-free arm it returns `void` and sets the tag alone. The two-step
  form it replaces (construct the member in place, then assign the tag)
  stays legal, but a forgotten tag in it leaves None, and the payload is
  lost on the next write with no assert. The setter is additive: the wire,
  `Write<Union>`, `Read<Union>` and the Max constants do not move with it,
  and a read constructs its arm itself, not through the setter. A data
  header declaring a union with a payload arm includes `<new>` for the
  setter's placement construction. A setter whose name is the union's own
  name or an arm type's name cannot compile, and C++ generation refuses it
  by name.
- **A union field.** A union name is a field type inside `type` bodies,
  arrays included (`shapes [..4]ColliderShape`).
- **The id moves.** A union is wire structure: its arm order and count, every
  arm's NAME, and every arm's own field facts all shape bytes, so they
  project into the protocol id (§3.1). Declaring a union, adding, removing or
  reordering arms, changing an arm's type or its bounds, and RENAMING an arm
  each move the unit's id, and an arm's type moves it exactly as a field of
  that type in a `type` body would. The names are why a reorder is visible
  even when two arms carry the same type, and the rename is the price of
  that, exactly as it is for an enum or flags variant (§3.1). The one union
  outside all of this is a union with a `table` arm, which projects nothing
  at all, as the table does (§3.1). A union edit also moves the unit's BUILD
  VERSION (SPEC-TABLES.md §20).
- **Generated code, per target**: representation is per-language and
  explicitly NOT part of the contract; what binds every target is
  behavioral only — identical bytes, None is a valid empty read, an
  out-of-range tag is a validation failure. C++ generates a struct holding
  the `<Union>Type type;` tag over an anonymous union of the payload-bearing
  arms (member names = variant names), constructed as None, trivially copyable
  (asserted); a variant named `type` is refused at check time — the tag
  field's own name. **What an arm's own storage looks like is
  SPEC-TABLES.md §2.6's**, which states the companion an arm may need and
  the payload-free arm, whose whole surface is its tag value.
  C mirrors it with its named `as` union. Both omit that storage union when
  no arm has a payload. Go, C#, JS, Dart and Java lay the tag beside
  one pre-allocated arm per payload-bearing variant —
  nothing heap-allocates per value. Elixir, where no term is mutable and
  pre-allocated storage buys nothing, holds the value as `nil` (None),
  `{:arm, payload}`, or a payload-free arm's bare atom. Rust holds the value as a real
  `enum <Union> { None, Box(BoxCollider), ... }`, `None` the default — and
  STILL emits the `<Union>Type` tag newtype beside it: the tag surface
  (constants, `Max`) is uniform across targets whatever the value
  representation. Every union also gets `Write<Union>`/`Read<Union>` wire
  functions and `<Union>MaxBits`/`<Union>MaxBytes`, composable exactly
  like a type's.

### 4.9 A complete example

```
// Wire.schema
package protocol

const MaxObjects    = 1024
const MaxChatLength = 256

type Vec
{
    x float32
    y float32
    z float32
}

type ObjectState
{
    id       int32 | min = 0, max = MaxObjects - 1
    position Vec
    active   bool
    if active
    {
        orientation float32 | min = -180.0, max = 180.0, resolution = 0.01
    }
}

type Ping
{
    sequence uint16
}

type Pong
{
    sequence uint16
}

type Chat
{
    text string(MaxChatLength)
}

type Snapshot
{
    base_sequence uint16
    objects       [..MaxObjects]ObjectState
}

union Payload
{
    ping     Ping
    pong     Pong
    chat     Chat
    snapshot Snapshot
}
```

No tag enum is declared and no dispatch is written — the compiler generates
`PayloadType { None = 0, Ping, Pong, Chat, Snapshot }` and
`WritePayload`/`ReadPayload` from the union declaration (§4.8), and the
primitives compose into whatever framing the protocol wants: a `[..N]` array
of `Payload`, or a hand-written loop ending on the in-band `None`. (Ping and
Pong may both name a field `sequence` because they are separate types;
§4.6's unique-names rule is per type.)

### 4.10 Declined constructs

- **C++-style bitfields (`uint64 blah : 8`) — declined across the targets**,
  for three reasons. (1) The wire half already exists: `bits(N)` is exactly
  the bitfield's wire — N bits, named, packed back to back — with honest
  per-field storage. (2) As storage, only C++ has the syntax at all, its
  layout is implementation-defined (order and padding vary by compiler — the
  reason serialize itself never uses bitfields), and the other targets would
  need generated shift/mask accessors over a backing word — unnatural in all
  of them. (3) The decisive reason is addressability: generated serialize
  methods take `ref`/`&mut`/pointers, and bitfield members cannot be
  addressed. If memory packing of hot object arrays ever demands it, the door
  is an opt-in `[packed]` attribute on a type generating accessor-based
  storage — a generator-kind decision for a later pass, not a v1 wire
  construct.
- **`float16`, DECLINED for this major, with kind `34` reserved by name.**
  Half floats are a real want on a game's wire, and every route to them costs
  more than the construct returns today. The storage is a language-level
  problem before it is a wire one: C++ has no portable `_Float16`, C# has
  `System.Half` only on modern targets, Go and Elixir have no half type at
  all, and a generated struct that spells one differently in the original packet targets is
  the layout identity SPEC-TABLES.md §20.3 asserts against. The wire half is
  not the hard part and the conversion rules are: an `f32` to `f16` narrowing
  rounds, and a rounding rule is a conformance surface in every packet target
  before it is a feature. **The spelling a program uses today is `bits(16)`
  with the conversion in application code**, which costs the same sixteen bits
  on both wires, says exactly what it stores, and leaves the rounding where
  the application can see it. **Kind `34` is held by name** in the table
  wire's kind table (SPEC-TABLES.md §3) so that the number a later major
  spends on half floats is the one already written down, and reserving it
  costs no byte and no rule.
- **Relative integers (`serialize_int_relative`) are out of scope for
  schema.** The construct belongs to the delta layer, and the delta layer is
  replicant's and serialize.pro's, where it sits beside the entropy coding
  (rANS) that the same traffic wants. schema declares types and bitpacks
  them, so the primitive is not a v1 omission waiting to be filled. The
  classic use is a strictly-increasing sequence across array elements, with
  the previous element's field feeding the next, which the back-reference
  rule of §4.5 does not express, and a scalar-to-scalar form inside one type
  earns too little to carry the construct on its own.

### 4.11 Reserved and refused by name

schema declares a pure data contract — hardcoded structs, one protocol id,
same-or-refuse (§3) — and constructs outside that contract are refused BY
NAME rather than falling into a generic parse error:

- **`message`** — messages are not part of the language: a message set is a
  union of payload types plus your own framing (§4.8, and the pattern in
  §4.9's example).
- **`object`** — objects are not part of the language; wire types are
  `type`.
- **`contexts`** (contextual, at file scope) — build contexts are not part
  of the language; every field of a type is identical on every peer.
- **`round`** (the attribute) — rounding is not an attribute: it is the one
  fixed-point rule, half away from zero, everywhere (§4.3).
- **`doc`** (the attribute) — documentation is not an attribute: it is the
  `///` doc comment above the item (§4.1), and one text has one spelling.
  `| doc = "..."` is refused with the comment form named.

The projection (§3.1) keeps FROZEN tokens — `table=false message=false` on
every type line, `round=nearest` on every compressed-float field line — so
each refusal was id-neutral for every unit that never declared the
construct; changing a token is a `ProjectionVersion` bump, taken
deliberately or not at all. `table` declarations (SPEC-TABLES.md) never
enter the projection at all — a `type` line's token is `table=false`
forever, and packets and tables version independently.

**`column` IS RESERVED AS A PROJECTION TOKEN, AND THE RESERVATION IS OF THE
NAME AND NOTHING ELSE** (schema#554). No line emits it, no `ProjectionVersion`
carries it and no byte of any wire moves for it. It is held so that the token a
LATER WIRE LAW spends on a COLUMN LAYOUT for an array of one type is the one
every page already names: N instances written all of field 1, then all of field
2, which costs the same bits bitpacked and pays only once a compression stage
sits behind it, because runs of like values are what delta and entropy coding
consume. Reserving the name costs nothing today, on kind `34`'s own precedent
(SPEC-TABLES.md §3), and it keeps the token table and the declined-construct
list one document rather than two. The message form's batch (SPEC-TABLES.md
§3.3) is the first place a batch exists on a wire at all, and this is the door
the same idea walks through for types.

### 4.12 Text is UTF-8: no wide strings

**There is no wide text type.** Text in schema is `string(N)` (§4.7), and on
the table wire `*string` and the unbounded `string` (SPEC-TABLES.md §2.5,
§2.13.1), and every one of them is UTF-8. Wide text cannot be stored portably
across the targets — a `wchar_t` is sixteen bits on one host and thirty-two on
another, and half the targets hold no UTF-16 type at all — so the language
carries one encoding and the conversion belongs to the program that holds
the other one. This is serialize's own rule: its format 2.0 has no `wstring`
operation, and schema mirrors it.

**`wstring` is a reserved word and names no type.** Every spelling of it —
`wstring(N)` at a field, an element, an arm, a map key or value, `?wstring(N)`,
`*wstring` and the bare word — is refused by the parser with one diagnostic
that names the fix:

    wstring is not a schema type: text is string, which is UTF-8 — declare
    string(N) and convert wide text to UTF-8 at the application's boundary

(`declare *string` for the pointer spelling). The field reads on as the
`string` the message names, so the refusal is the unit's only diagnostic.

**Converting at the boundary.** A C++ program holding `std::u16string`,
`std::wstring` or `char32_t` text converts it to UTF-8 before it stores the
field and back after it reads it; serialize ships `serialize_utf.h` for
exactly that conversion, outside the format. Java, C#, JavaScript and Dart
strings are UTF-16 in memory and convert with the platform's UTF-8 encoder
(`StandardCharsets.UTF_8`, `Encoding.UTF8`, `TextEncoder`, `utf8.encode`).
Go, Rust and Elixir strings are already UTF-8.

**The table wire's kind `33` is retired.** It is held by name and never
reused, no writer emits it, and a reader meets it only as damage, exactly as
it meets the reserved kind `34` (SPEC-TABLES.md §3).

### 4.13 Timestamps: `timestamp`

**Declaration.** `f timestamp`. A timestamp is ONE KIND and not an `int64`
with a comment beside it: it is a count of **NANOSECONDS SINCE THE UNIX
EPOCH**, signed, 64 bits wide, and `0` is the ZERO TIME —
`1970-01-01T00:00:00Z` — which is what §5's zero initialization hands it for
free. It therefore takes no `= default`, no `min`/`max` and no other
attribute that changes its value (§4.2, §4.6), and a fresh value is the zero
time everywhere, on every wire, in every target. The word is a CONTEXTUAL
type word, not a reserved one (§4.1): `timestamp int64` still declares a field
named `timestamp`.

**The construct is a BARE TABLE FIELD in this major.** A `timestamp` declared
in a packet `type` — a field, an arm, an array element — is REFUSED BY NAME,
the diagnostic naming the construct and saying the table wire carries it and
the packet wire does not yet. No packet wire spells it, no `MaxBits` term
exists for it, and it takes its own card before any packet target emits one. In a table body an array of timestamps, an optional one, a
map value and a union arm are each refused by name as a named follow-on.
Every adopter today writes the same time convention by hand, an `int64` of
nanoseconds with `0` as the zero time and a hand-written range check; the
kind is that convention, written once.

**The wire is the int64's, and the kind is its own.** On the table wire a
timestamp rides under KIND `36` with an eight-byte two's-complement payload,
little-endian, the nanosecond count (SPEC-TABLES.md §3); `35` is the fixed
layout's optional wrapper and is not a wire kind. Its kind is distinct from
`5` i64 on purpose: on the variable wire a field respelled between `int64` and
`timestamp` is a KIND MISMATCH, skipped and counted, never reinterpreted
(SPEC-TABLES.md §4) — **and there is NO WIDENING TO OR FROM `int64` in this
major.** The §4 widening family is closed to it: refused, by name, until it is
ruled, because a widening is a promise that two kinds are one meaning and that
promise has not been made here. In the FIXED FORM it is an eight-byte slot at
its natural alignment, laid out exactly as an `int64` slot is and named in the
layout as kind `5` (SPEC-TABLES.md §2.11, §3.4), because the fixed layout's
kind set is closed and gains no member in this card; the fixed form therefore
does not tell the two spellings apart, and says so.

**The value in each language is that language's own time type, and Go carries
it first.** In Go the field is the `int64` count and the `time.Time` is the
accessor pair generated beside it, `<Field>Time()` in UTC and
`Set<Field>Time(t)`; the setter refuses BY NAME a `t` whose nanosecond count
is outside `Time.UnixNano`'s domain — the years 1678 through 2262 — rather
than storing a wrapped number, because an undefined conversion has no wire
value at all, and Go's zero `time.Time{}` is the zero time. Every other target
REFUSES the construct BY NAME until its own turn, the diagnostic naming the
construct, the target and that Go carries it first (SPEC-TABLES.md §11). **No
target converts through a float and none loses the count**: the nanoseconds
ride the wire as an integer and are placed into the host type as an integer.

**The text form is RFC 3339.** A timestamp's JSON is a STRING, RFC 3339 with
nanosecond precision and a `Z` offset — `"2026-10-15T12:34:05.123456789Z"`,
the zero time `"1970-01-01T00:00:00Z"` — and a JSON string that does not
parse as one is REFUSED BY NAME (SPEC-TABLES.md §16.2). A NUMBER token in a
timestamp field is the text form's ordinary wrong-JSON-type rule, skipped and
counted and never coerced.

**The protocol id needs no `ProjectionVersion` bump.** No packet `type` can
declare a timestamp, so no unit's projection carries one and no existing id
moves (§3.1).

## 5. Trust model — inherited

**Reads validate everything** — integer ranges, enum bounds, alignment
padding, constants, reserved bits, count bounds, string lengths, the
interior-null rule, the UTF-8 well-formedness rules of §4.7, and buffer
exhaustion (running out of input mid-read is a
read failure like any other) — and fail on any violation, because network
input is the trust boundary. Generated read code never lets a value that
controls iteration go unchecked before use.

**Read termination:** Every value has exactly one encoding, so a packet's end
is checked, not assumed. After the top-level object's last field, a whole
byte left over is a refusal, and so are non-zero unused bits in the final
byte. The end check runs **once**, after the top-level object, and never
inside a nested type's read. The generated public `Read<T>` of a type is the
one-packet read and ends with that check: it uses the leg's runtime end check
where the leg has a runtime (serialize format 2.0's `SerializeEnd` /
`serializeEnd` end call) and its own equivalent where the generated code owns
its bit reader (Java, Dart, Elixir and the JavaScript flat tier). A nested
type inside generated code is read through a per-type body that does not end.
Where a read reports bits consumed, it reports the logical count through
the end of the object, including internal alignment and excluding the unused
bits checked at the end of the packet. Framing several objects in one buffer
is not several `Read<T>` calls: use a top-level type
whose fields are the objects, or the leg's bit-offset entry where it has one
(§6.1), and the one end check runs once, after the last. Dart reports bits
consumed through a second entry, `read<T>Bits(value, view, numBits,
bitOffset)`, which returns the bits consumed or -1 and runs no end check; its
`read<T>` returns a boolean. Beside `Read<T>Flat`, `Read<T>FlatBits` returns
the bits consumed on success and refuses as `Read<T>Flat` does; it is the
framing entry and does not run the end-of-packet check.

**Writes check what the declaration does not admit in every packet target, by the leg's own mechanism (§5.1).** A language verifies correctness the way that language verifies
correctness: a debug-only assert where that is the language's idiom, a refusal
in every build where it has none. §5.1 is the whole of it: the contract, the
mechanism and build per leg, and the conformance surface that holds it. The
spec owes a conforming writer exact bytes; what a build whose check is
compiled out writes for a value off its declaration is unspecified, and the
reader on the other end refuses it (§4).

**None of this reaches the read side.** "Of course, on read side we MUST
always do the checks!" (2026-09-07). Every read-side refusal §4 and this
section name — ranges, counts, bounds, wire constants, reserved bits, enum
values, union tags, UTF-8 in `string(N)`, non-finite floats — runs
in every packet target, in every build mode, and a refusal is terminal. Readers
face untrusted bytes; writers do not.

The packet `Write` contract includes row 8 (§5.1): a zero byte or used bytes
that are not well-formed UTF-8. Each leg checks writes by its own mechanism.
C, C++, C#, Rust, Java and Dart use a debug-only assert; Go, JavaScript,
Elixir, Lua, Luau, Squirrel, MOO, Goose, Python and Ruby use a refusal in every build.
The reader independently refuses the same ill-formed text in every build
(§4.7). Ranges are trusted inputs everywhere: generated code never feeds
attacker-influenced values as min/max.

**Read failure leaves the output object in an unspecified state**; callers
use it only on success. **Read success fully initializes it**: fields in
untaken branches are set to their zero values — 0, 0.0, false, empty bytes,
zero count, `None` for an enum, `None` for a union, recursively zeroed for a
nested type, element-wise zeroed for a fixed array. **Zero values, not
specified defaults** — untaken branches retain this explicit zero rule.
Ordinary construction and union selection apply §4.2's declared defaults.
*Fully initializes* concerns the received fields and used prefixes:
elements past a used count and bytes past a used length are not rewritten by
a successful read, and a union's UNSELECTED arms are not rewritten either
(the selected arm is freshly constructed, §4.8). A reused ordinary object
keeps prior tail data. A selected union payload instead starts with its
construction values, so unread capacity retains those values.
**The tail rule has exactly one stated exception**, and it is the C string
terminator: in C and C++, a successful read of a `string(N)` writes the zero
byte at index `length`, so those buffers are valid C strings after every
accepted read (§4.7). Nothing else past a used length or a used
count is written, in any target. Whole-object comparison in the conformance matrix is
defined over a fresh output or the used prefix. Write reads only taken
fields.

### 5.1 The write contract

**Every writer checks a value its declaration does not admit, by the leg's own mechanism (§5.1).** 2026-11-03
(`docs/rulings.json`, `write-refusal`): "It is our intent to refuse the write
of out of range values. In low level languages like C/C++ our intent is to do
this at debug time for speed. Keep that behavior. In languages that do not
have asserts it is OK to refuse in release build. Some mechanism for refusal
of invalid values or write must exist." This section is the one
statement of the rule; [CONTRIBUTING.md](CONTRIBUTING.md),
[USAGE.md](USAGE.md) and [FIXED-FORM-ALGORITHM.md](FIXED-FORM-ALGORITHM.md)
§3.1 point here.

**The contract**, for every writer of both wires — the packet `Write`, the
table variable-form `Save` and its `Measure`, the fixed-form `FixedSave`, the
message-form `SaveMessages` and its `MeasureMessages`, the text writer — is the closed list of values
a caller can hold that the declaration does not admit:

| # | the value | the reader's answer to it (§4, SPEC-TABLES §4) |
|---|---|---|
| 1 | a ranged integer (scalar, array element, arm payload, map value), or a `fixed`/`ufixed` raw value, off its `min`/`max` | refused |
| 2 | a `bits(N)` value wider than `N` bits | refused |
| 3 | a counted array's count past its `Max` or below its `Min` (or negative) | refused |
| 4 | a `string(N)` or `bytes(N)` length past `N` (or negative) | refused |
| 5 | an enum ordinal outside its variant set | refused |
| 6 | a union tag outside its arm set | refused |
| 7 | a NaN or an infinity in a plain float (SPEC-TABLES §3.3) | refused |
| 8 | ill-formed text: a `string` that is not UTF-8 or holds a zero byte | refused |
| 9 | a `flags` value with a bit no variant names | refused: every table read refuses a bit at or above the reader's W `out_of_range` (SPEC-TABLES §4); the file writers refuse one at or above W, and the text and message writers refuse a bit no variant names |
| 10 | a compressed or ranged float off its range | refused (recommended name `invalid_value` on write; `out_of_range` on read) |
| 11 | a bare `intN`/`uintN` value outside its declared `N`-bit width: signed below −2^(N−1) or above 2^(N−1)−1, unsigned above 2^N−1 | not on the wire to refuse: the writer puts `N` bits, so the reader lands the low `N` bits and reads a different value. The writer's check is the only guard; a conforming writer never sends one. **The writer checks it** like rows 1–10, by the leg's mechanism, wherever the value can be held: in a language whose storage for the field is exactly `N` bits (C, C++, C#, Go and Rust store `int8`…`uint64` natively) the row is unrepresentable and there is nothing to check; where the storage is wider (Java's `int` for a `uint8`, a JavaScript, Lua or Python number, a Dart or Elixir integer) the write checks it |

**A writer refuses in EVERY form it writes.** The binary save, the text
(JSON) writer and the cook each hold rows 1-10 (a counted array below its `Min`
included, in the text writer as much as in the binary save). A field that
holds a value of the wrong kind (a list field holding a number) is refused,
never written as an empty list or a default.

**Rows 2 and 11 read an unsigned value unsigned.** A `bits(64)` or `uint64`
value with its top bit set (2^63 and up) is inside its width: it is written,
never refused. A reader that carries an integer wider than its kind (a
128-bit value slot) extends an unsigned kind with zeros, never by its top bit,
so a file it read saves back byte for byte (held by verify-tablegen
`pin:fwrec:first`, a `[2]` array of a type holding a `bits(64)` at 2^63).

**The mechanism is the language's own, and it decides the build.** A language
whose established idiom is a debug-only assert checks in its debug build and
pays nothing in release; a language without one refuses in every build, by its
own error idiom. No leg silently writes a value off the contract in the build
where its check is active. **The assert legs are a closed list: C, C++, C#,
Rust, Java and Dart, and Lobster for its packet `Write` only (its table
writers refuse in every build). Every other leg, and every NEW language, refuses in every
build**; a new port does not choose by its own reading of its idioms.
**In an assert leg (C, C++, C#, Rust, Java, Dart)
every write check is a debug assert and nothing else, the storage checks
included** (a count or length that would index past the array it describes):
correct writes are the programmer's responsibility, and the assert is how the
leg tells them they got it wrong. An assert leg's release build carries no
write-side check and no write-side refusal, and none is a defect. Reads are the
library's responsibility, because they arrive from the network, and every read
check runs in every leg, in every build (§4). (docs/rulings.json `write-refusal`, 2026-11-10)

| leg | idiom | build | how a refusal surfaces |
|---|---|---|---|
| C++ | `schema_assert` (tables), `serialize_assert` (packets) | debug: `NDEBUG` removes it | the assert; a routed `schema_assert` handler sees it first |
| C | `schema_assert`, `serialize_assert` | debug: `NDEBUG` removes it | as C++ |
| C# | `Debug.Assert`, `[Conditional("DEBUG")]` | debug: a Release build removes it | the assert (a `TraceListener` sees it) |
| Rust | `debug_assert!` | debug: `debug-assertions = false` removes it | a panic. An out-of-set enum or union tag cannot be built: both are native enums. A bare integer outside its declared width cannot be built either: the storage is `iN`/`uN` |
| Java | `assert`, one `checkWrite` predicate per type | debug: active under `-ea` | `AssertionError` |
| Dart | `assert` | debug: active under `--enable-asserts`, gone in AOT | `AssertionError` |
| Go | none | every build | `-1` and `TableRefuseInvalidValue` (`invalid_value`) from the `...Reason` twin; packets return `serialize.ErrValueOutOfRange` |
| JavaScript | none | every build | `null` from `Save`, `[-1, "invalid_value"]` from `MeasureReason`, `-1` from `FixedSave` |
| Elixir | none | every build | `{:error, :invalid_value}` from `save/2`; `ArgumentError` from the fixed and packet writers |
| Lua | none | every build | `nil, "invalid_value: <Owner>.<field>"` |
| Luau | none | every build | `nil, { name = "invalid_value", field = "<Owner>.<field>" }` |
| Squirrel | none | every build | `null`, the reason in `SaveReason` |
| MOO | none | every build | `nil, { name, field }` |
| Goose | none | every build | `SaveRefuseInvalidValue`, named by `save_refusal_name`; a packet `Write` returns a `SERIALIZE_ERROR_*` kind (value out of range, invalid UTF-8, embedded NUL) |
| Lobster | `assert` (packets; `--runtime-no-asserts` removes it) | debug packets; every build tables | `SaveChecked`'s `TableRefuseInvalidValue`; `save_reasoned`'s reason. The packet `Write` is a Lobster `assert`: the default JIT traps on it and the release configuration `--runtime-no-asserts` removes it, the assert placement the `write-refusal` ruling gives Lobster's packets alone; its table writers refuse in every build |

**One opt-in, for C packets: `--c-bounds refuse`.** The C packet writer has
one generator option that moves its ranged-integer check from the assert to a
refusal in every build: under `schema generate --lang c --c-bounds refuse`, a
packet write of an integer field (`int128` included, whose
`serialize_write_int128` range check is itself an assert) outside its declared
`min`/`max` returns 0 through `serialize_write_fail`, which latches the
stream's error. A struct's
direct scalar ranged-integer fields are all checked before its first bit is
written, so a refused write leaves no bit of that struct on the stream; a field
reached through an array or a union arm is checked where it is written. The
option changes nothing else: enums, flags, fixed-point, text, counts and the
table writers keep their asserts, reads are unchanged, and the wire of every
in-range value is the same bytes. The default (no flag, or `--c-bounds
assert`) is the assert leg above, byte for byte; no other leg has the option,
and the flag is refused for any other `--lang`. It exists for a consumer that
proves its generated C, where an assert that compiles out proves nothing
(addendum: [C packets under `--c-bounds refuse`](SPEC-CONFORMANCE.md#c-packets-under---c-bounds-refuse)).

**What each writer holds today.** The numbers are the contract's rows; "debug"
is the leg's assert, "every build" its refusal. These tables record the code as
it stands, not the contract: an "every build" entry in an assert leg is a
release-build check the contract does not ask for, and the contract for that
row is the debug assert. As a fact of today's code, C and Java
also refuse a count or length past the storage it indexes in a release
build, before the first byte, held by the `write-refusal-storage-release-<lang>`
gates.

**After a refusal, the caller's buffer is UNSPECIFIED.** Consistency is owed on
success, never after failure: a writer that refuses returns its refusal
(`false`, `-1`, `null`, an error) and promises nothing about what the buffer
then holds. It never reads or writes past the buffer it was handed. Some
writers do leave the buffer untouched, because they check or measure before the
first byte (Go's `FixedSave`, most legs' `SaveMessages`); that is a property of
that leg's writer, held by that leg's own tests, and no caller may depend on it
across languages.

Each leg's variable `Save` and its `Measure`:

<!-- One line per leg and writer, a blank line between every two: a change to one leg's line never touches the line next to another's. Edit your own line only; never reflow this list into a table. -->

- **C++**: 1–2 and 8 debug; 3–7 every build (8 too for optional text and text-list elements); 9 unchecked; 10 every build

- **C**: 1–4, 8 and 10 debug, on every field, element and arm payload (1, 2 and 10 also every build for a `required` field); 5–7 every build; 9 unchecked

- **C#**: 1–8 and 10 debug, the region `Save` and the managed cook included; 9 unchecked

- **Rust**: 1–4 debug wherever the value rides (a field, an optional, an array element or count, a `bytes(N)` length, a union arm's payload, a keyed slot), a `[N]T` or `[E]T` whose length is not exactly `N` (or the variant count) debug, never cut or padded (SF-34, SF-35), a count past `Max` clamped for the storage in every build; 8 debug for a `string(N)`'s zero byte (unbounded text refuses it every build; ill-formed UTF-8 is unrepresentable in a Rust `String`); 7 every build; 5–6 unrepresentable (native enums); 9 unchecked; 10 every build

- **Java**: 1–5 and 8 debug; 6–7 every build; 9 unchecked; 10 every build

- **Dart**: 1–5, 8 and 10 debug, on every field, element and arm payload (1 and 10 also every build for a `required` field); 6–7 every build; 9 unchecked

- **Go**: 1–8 and 10 every build; 9 unchecked

- **JavaScript**: 1–8 and 10 every build; 9 not audited

- **Elixir**: 1–6 and 8 every build, on every field, union arm payload and array element, `required` or not; 7 unrepresentable (a BEAM float holds no NaN or infinity); 9 unchecked; 10 and 11 every build

- **Lua**: 1–8 every build, `SaveRetain` included; 9 not audited; 10 every build

- **Luau**: 1–8 every build; 9 not audited; 10 every build

- **Squirrel**: 1–8 every build; 9 unchecked; 10 every build

- **MOO**: 1–8 every build; 9 unchecked; 10 every build

- **Goose**: 1–8 and 10 every build; 9 not audited

- **Lobster**: 1–8 and 10 every build (`save_reasoned`'s `invalid_value`; 7 its `non_finite_float`), a map key held twice and a deprecated enum variant (SPEC-TABLES §2.15), at every record the save graph reaches; `<Name>Cook` and `<Name>CookMeasure` run the same walk (`""` and `-1`, SPEC-TABLES §7.6); 9 unchecked

The other writers, over rows 1–8 and 10 (row 9 is not audited there: a file
read KEEPS an appended mask bit, the text writer refuses a bit it cannot name,
and the message form refuses a mask above its declared width rather than
truncating it, SPEC-TABLES §3.3 and §4.1).
Under strict-only, row 10 refuses exactly as rows 1–4 do: no reader clamps a
finite value off its range, and no writer quantizes one into it in the build
where its check is active (docs/plans/strict-only.md, decision 8).

**Every field the value carries is checked, `required` or not, and three
shapes a dynamic language's native value can hold fall under the same rule.**
A map whose native keys hold one schema key twice (an integer-keyed map holding
`7` and `"07"`, or one key stored twice), a fixed array `[N]T` handed more than
`N` elements, and an enum value that names no variant or names a deprecated
one (SPEC-TABLES §2.15) are refused by every writer that can be handed them,
the text writer included, by the leg's mechanism. A writer never writes a key
twice, never keeps one of the two, never cuts a list at `N`, and never writes
a deprecated variant.
**One rule holds in every leg on top of the table.** A count or a length that
would index past the storage it describes is a write check like any other: a
debug assert in an assert leg, a refusal in every build elsewhere. No release
build of an assert leg is required to refuse it, and no gate may require one.
A fixed-length array `[N]T` or an enum-keyed array `[E]T` handed to a
writer holds exactly N values: a writer checks any other length like a count
past its storage, and never cuts or pads it to N (SF-20,
docs/silent-failure-audit-1122.md).
A counted array `[A..B]T` holds a count from A to B in every direction. A
writer refuses a count below A (SF-21, SF-22, as it refuses one above B), and
**a reader meeting a count below A refuses it, `count_over_bound`, in EVERY
form it reads: the binary body, the text, the fixed file and the evolved
reader plan** (SF-01, SF-02; SPEC-TABLES.md §22.2). No reader places the short
array and no reader answers the damage class for it. A value that fails a
check is never replaced by something that passes it: a text writer refuses a
list field holding what is not a list and never writes `[]` over it (SF-28),
and the fixed form places a text value whose array field is not array-like as
held, so the check refuses it, never as the fresh defaults (SF-38). A packet
`[N]uint8` that the writer copies in bulk is refused unless its storage is a
`Uint8Array` of at least N bytes (SF-24). The message form holds an integer to
the range of the declaration that holds it, never to the looser range of
another declaration that shares its field name and wire kind (SF-23).
`FixedSave`'s row 8 includes a zero byte or a zero unit, because the fixed
reader refuses one as `text_ill_formed`: in the build where its check is
active, a writer never produces bytes its own reader refuses.

Each leg's `FixedSave`, `SaveMessages` and packet `Write` (rows 1–8, 10 and 11):

<!-- One line per leg and writer, a blank line between every two: a change to one leg's line never touches the line next to another's. Edit your own line only; never reflow this list into a table. -->

- **C++**

  - `FixedSave`: 1–6, 8 and 10 debug; 7 every build

  - `SaveMessages`: 1–2, 8 and 10 debug; 3–7 every build

  - packet `Write`: 1–8 and 10 debug; 11 unrepresentable (the storage is `intN_t`/`uintN_t`)

- **C**

  - `FixedSave`: 1–6, 8 and 10 debug; 7 every build

  - `SaveMessages`: 1–4, 8 and 10 debug; 5–7 every build

  - packet `Write`: 1–8 and 10 debug; 11 unrepresentable (the storage is `intN_t`/`uintN_t`)

- **C#**

  - `FixedSave`: 1–8 and 10 debug

  - `SaveMessages`: 1–8 and 10 debug

  - packet `Write`: 1–8 and 10 debug; 11 unrepresentable (the storage is `sbyte`…`ulong`)

- **Rust**

  - `FixedSave`: 1–6 and 8 debug; 7 every build

  - `SaveMessages`: 1–4 and 8 debug; 5–7 every build

  - packet `Write`: 1–5, 7, 8 and 10 debug; 6 unrepresentable; 11 unrepresentable (the storage is `iN`/`uN`)

- **Java**

  - `FixedSave`: 1–6, 8 and 10 debug; 7 every build

  - `SaveMessages`: 1–2, 8 and 10 debug; 3–7 every build

  - packet `Write`: 1–8 and 10 debug; 11 debug for an unsigned width whose Java storage is wider (`checkWrite`'s `assert value.<field> <= 2^N−1`); unrepresentable for a signed width and a `byte`-stored one, whose storage is exactly `N` bits

- **Dart**

  - `FixedSave`: 1–6 and 8 debug; 7 every build

  - `SaveMessages`: 1–5 and 8 debug; 6–7 every build

  - packet `Write`: 1–8 and 10 debug; 11 debug for widths below 64, held by `packet-write-bareint-dart`; a 64-bit field is a Dart `int` (a `uint64` its bit pattern), so 2^63 in an `int64`, and 2^64 or a negative in a `uint64`, has no Dart value: no 64-bit write is checked, and the test names those cases as not representable rather than running them

- **Go**

  - `FixedSave`: 1–8 every build

  - `SaveMessages`: 1–8 every build

  - packet `Write`: 1–8 and 10 every build, on the flat and the per-field path alike, returning `serialize.ErrValueOutOfRange` and never panicking (row 1 covers a ranged `int128` and a `fixed`/`ufixed` raw value, refused before the runtime call); 11 unrepresentable (the storage is `intN`/`uintN`)

- **JavaScript**

  - `FixedSave`: 1–8 every build; a `[N]T` or enum-keyed array whose length is not exactly `N` is refused, never cut at `N`, and row 3 holds the count to its `Min`

  - `SaveMessages`: 1–9 every build (9: a `flags` value that is negative or holds a bit at or above its declared width, `invalid_value`); a `[N]T` or enum-keyed array whose length is not exactly `N` is refused, never cut at `N`

  - packet `Write`: the flat tier 1–7 every build, whatever `NODE_ENV` says; 8, 10 and 11 every build on the flat and the runtime tier; a `[N]T` whose length is not exactly `N` is refused on both tiers, never cut at `N` (SF-20, held by `write-refusal-packet` `fixed_long` and `fixed_short`)

- **Elixir**

  - `FixedSave`: 1–6, 8 and 10 every build (`ArgumentError`); 7 unrepresentable

  - `SaveMessages`: 1–6 and 8 every build; 7 unrepresentable

  - packet `Write`: 1–8 and 10 every build (`ArgumentError`); 11 every build, held by `packet-write-bareint-elixir`

- **Lua**

  - `FixedSave`: 1–8 every build

  - `SaveMessages`: 1–8 every build

  - packet `Write`: 1–6, 8, 10 and 11 every build; 7 raises; a `[N]T` whose length is not exactly `N` is refused, never cut at `N` (SF-20)

- **Luau**

  - `FixedSave`: 1–8 every build

  - `SaveMessages`: no value encoder: it carries encoded bodies

  - packet `Write`: 1–6, 8 and 10 every build; 7 raises; 11 every build, held by `packet-write-bareint-luau`; a `[N]T` whose length is not exactly `N` is refused, never cut at `N` (SF-20)

- **Squirrel**

  - `FixedSave`: 1–8 every build

  - `SaveMessages`: 1–8 every build

  - packet `Write`: 2–6 every build; 1 every build, raising for an `int32` or `int64` field (the runtime's write-misuse trap) and refusing with `false` for every other kind, wherever it rides (an `int16` element or arm payload, an `int128`, a `fixed` raw value); a `[N]T` whose length is not exactly `N` refused with `false`, never cut at `N` (SF-20); 7 raises; 11 every build, held by `packet-write-bareint-squirrel` (a negative `uint64` is the same 64 bits as one in the width, docs/PORT-SQUIRREL.md); 8 and 10 every build, refusing with `false`

- **MOO**

  - `FixedSave`: 1–8 every build

  - `SaveMessages`: 1–8 every build

  - packet `Write`: 1–8 and 10 every build; 11 every build, held by `packet-write-bareint-moo`; a `[N]T` whose length is not exactly `N` is refused, never cut at `N` (SF-20)

- **Goose**

  - `FixedSave`: 1–8 every build

  - `SaveMessages`: 1–9 every build (9: a `flags` bit at or above its declared width, `MsgRefuseInvalidValue`)

  - packet `Write`: 1–8 and 10 every build, each returning a `SERIALIZE_ERROR_*` kind (value out of range, invalid UTF-8 or embedded NUL), not `SaveRefuseInvalidValue`, which is the file save's name; 11 unrepresentable (the storage is `iN`/`uN`); a `[N]T` of another length unrepresentable (the storage is a `T[N]`)

- **Lobster**

  - `FixedSave`: 1–8 every build (`FixedSave`, which `FixedSaveChecked` calls with a caller buffer)

  - `SaveMessages`: 1–8 and 10 every build

  - packet `Write`: 1 and 3–6 and 10 debug (a Lobster `assert`, removed by `--runtime-no-asserts`), a `[N]T` whose length is not exactly `N` included (SF-20); 2 (`bits(N)`) traps in every build, in the runtime (`serialize: value must fit in bits`), because the emitter writes no assert for it; 11 debug (signed narrow) and every build (unsigned narrow), held by `packet-write-bareint-lobster`; 7 traps

- **Python**

  - packet `Write`: 1–6 and 8 every build, raising `InvalidValue`; held by `write-refusal-packet`

- **Ruby**

  - packet `Write`: 1–6 and 8 every build, raising `Packetrefusal::InvalidValue` (the generated module's `InvalidValue`); held by `write-refusal-packet`

**The text writer** (§16) refuses a zero byte or a zero unit by row 8, as the
mechanism above gives it — a debug assert in an assert leg and a refusal in
every build in the every-build legs — and refuses ill-formed text by the same
row: its reader refuses a text that places `U+0000` (SPEC-TABLES §16.3), and a
writer never produces text its own reader refuses.

**Held by test**: five conformance surfaces (test/conformance/README.md). Four
hold the table forms, one per writer, each loading one instance, setting one
field and saving it. `write-refusal` saves through the variable-form `Save`,
`write-refusal-fixed` through `FixedSave`, `write-refusal-message` through
`SaveMessages` against a connection's vocabulary, and `write-refusal-json`
through the text writer. The fifth, `write-refusal-packet`, holds the packet
`Write` on a generated type carrying one field per row: a ranged scalar, a
`bits(7)` past its width, an enum ordinal, a union tag, a counted array's
count, a `string`'s length and content, a constant or reserved-range
field's only lawful value, a `[3]int16` handed four values and two, a ranged
`int16` as a fixed-array element, a counted-array element and a union arm's
payload, an `int128` and a `fixed(16, 16)` raw value. The Go leg runs it as `TestWriteRefusalPacket` in
test/conformance/harness, with a negative control that changes the emitter's
upper-bound comparison and requires the boundary row to go red. The every-build
scripting legs answer the same rows from test/conformance/write-refusal-packet
(see test/conformance/README.md). The assert legs
(C, C++, C#, C# (unity), Rust, Java and Dart) run a shared schema and
cases (test/packet-write-refusal/) in their debug build, where the assert is the
refusal, as `packet-write-refusal-<lang>` with a `-negative-control` beside it;
Rust names the union tag as not representable. The four table-form batteries
cover a ranged integer above and below its range, a `bits(6)` past its width, a
count past `Max`, a text past `N`, an enum ordinal and a union tag past their
sets, a NaN and an infinity, ill-formed UTF-8 (`61 FF 62`) and a lone surrogate
(`0061 D800 0062`), and every refused row has a lawful twin at the same
boundary that must be written, so a leg that refused everything would fail.
An assert leg answers from its DEBUG build — C and C++ fork one child per case
and read an abort as the refusal, C# installs a throwing `TraceListener`, Rust
catches the panic, the Java driver runs those surfaces under `-ea` and the Dart
leg builds a second binary with `--enable-asserts` — and every other leg
answers from its ordinary build. Each leg carries negative controls,
`conformance-negative-control-<lang>-write-refusal`, `-write-refusal-fixed` and
`-write-refusal-message`, that remove one check from a copy of the generated
code and require that surface to go red while `wire` (or `message`) stays green.

## 6. Generated code

### 6.1 What is generated

Per `type`, per target:

1. **The type itself.** Storage, complete — the integer family names its
   storage directly (the type name fixes the storage; the optional range
   refines the wire); everything else derives by fixed rule:

   | schema | C++ | C# | Go | Rust |
   |---|---|---|---|---|
   | `int8/16/32/64` (bare or ranged) | `int8_t/16/32/64_t` | `sbyte/short/int/long` | `int8/16/32/64` | `i8/16/32/64` |
   | `uint8/16/32/64` (bare or ranged) | `uint8_t/16/32/64_t` | `byte/ushort/uint/ulong` | `uint8/16/32/64` | `u8/16/32/64` |
   | `int128` (ranged) / `uint128` (raw) | `serialize::int128_t` / `serialize::uint128_t` (native `__int128` or the emulated pair) | `Int128Value` / `UInt128Value` (the emulated pair, every TFM) | `serialize.Int128` / `serialize.Uint128` (the two-qword pair) | `i128` / `u128` (native) |
   | `fixed(I, F)` (signed, ranged) | signed integer of I+F bits holding the RAW scaled value, in every target: `int8_t`..`int64_t`, `serialize::int128_t` at 128 | `sbyte`..`long`, `Int128Value` at 128 | `int8`..`int64`, `serialize.Int128` at 128 | `i8`..`i64`, `i128` at 128 |
   | `ufixed(I, F)` (unsigned, ranged) | unsigned integer of I+F bits holding the RAW scaled value: `uint8_t`..`uint64_t`, `serialize::uint128_t` at 128 | `byte`..`ulong`, `UInt128Value` at 128 | `uint8`..`uint64`, `serialize.Uint128` at 128 | `u8`..`u64`, `u128` at 128 |
   | `bits(N≤32)` / `bits(N>32)` | `uint32_t` / `uint64_t` | `uint` / `ulong` | `uint32` / `uint64` | `u32` / `u64` |
   | `bool` | `bool` | `bool` | `bool` | `bool` |
   | `float32` / `float64` (attributed or bare) | `float` / `double` | `float` / `double` | `float32` / `float64` | `f32` / `f64` |
   | enum `E` | `enum class E : uintN_t` (N = smallest fitting max) | `enum E : uintN` | `type E uintN` + consts | `#[repr(transparent)] struct E(pub uN)` + consts |
   | `flags E` | `uint64_t` + one mask const per variant | `ulong` + consts | `uint64` + consts | `u64` + consts |
   | `string(N)` | `char[N + 1]` + `int32_t` length (the `+ 1` holds the zero byte a successful read writes at index `length`, §4.7) | `byte[]` (capacity N, pre-allocated) + `int` length | `[N]byte` + `int32` length | `[u8; N]` + length |
   | `bytes(N)` | `uint8_t[N]` + `int32_t` length | `byte[]` (capacity N, pre-allocated) + `int` length | `[N]byte` + `int32` length | `[u8; N]` + length |
   | `[N]T` | `T[N]` | `T[N]` (pre-allocated) | `[N]T` | `[T; N]` |
   | `[..N]T` | `T[N]` + `int32_t` count | `T[N]` (pre-allocated) + `int` count | `[N]T` + `int32` count | `[T; N]` + count |
   | `[Min..N]T` | as `[..N]T`, count born at Min and validated to [Min, N] | as `[..N]T` | as `[..N]T` | as `[..N]T` |
   | `f Inner` (a named type) | `Inner` | `Inner` | `Inner` | `Inner` |

   The C target mirrors the C++ storage rules in C's own types (`bool` is
   C99's, from `<stdbool.h>`); JavaScript
   storage is `Number` for wire widths of 32 bits or fewer and `BigInt` for
   64 and 128 (the serialize.js value-domain seam).

   **The storage principle behind every row: nothing is dynamically sized.**
   Generated storage never heap-allocates per value in any target: every
   buffer is fixed at its declared capacity with a used length/count beside
   it — no Go slices as storage, no Rust `Vec`, no growing containers.

   An enum's representation is the target's choice — an integer-backed named
   type in every target but Elixir (a Rust newtype, C#'s `enum E : uint`, Dart's
   `extension type const E(int _value) implements int`, which is erased to
   the int and so costs nothing, holds every wire-legal value in
   `[0, variant count]` as `E(n)`, and types the fields, union tags and table
   accessors that store it). In Elixir a value is an ATOM (`:none` for 0, the
   variant's snake_case otherwise) and `E.to_int/1` / `E.from_int/1` convert
   at the wire. An enum's wire range is `[0, variant count]` and nothing else:
   a wire value above max is refused on read (§4.2), so no unnamed enum value
   exists on the read side.

2. **`Write(buffer, object) -> bytesWritten`** — straight-line write code in
   wire order. In Go, `Write<T>` returns `error` alone and the size written
   is the stream's own running count, `stream.BitsProcessed()` (bytes after
   `Flush`): a nested write's count is the enclosing stream's position, so a
   second return value would only repeat that counter at every call site.
3. **`Read(buffer, object) -> ok/error`** — straight-line read code with full
   validation, in each target's native error idiom — the list covers C, C++, C#, Rust, Java, JavaScript, Dart, Elixir and Go:
 `int` 1/0 in C, `bool` in C++, Dart and Java, `bool` +
   latched `Error` in C#, `error` in Go, `Result` in Rust, `{:ok, value}` or
   `:error` in Elixir, and `bool` + the stream's latched `error` in JS
   (generated validation refusals return `false` latching nothing, so callers
   tell the two channels apart exactly as in C#). The consumed size (§5)
   surfaces per target idiom — a success value that carries bits consumed
   where the idiom allows, an out-parameter where it does not. **In ELIXIR it
   is a SECOND ENTRY and not a second argument**, a binary carrying no
   position: `read_<name>_bits(data, num_bits)` returns `{:ok, value,
   bits_read}` or `:error`, and `read_<name>/2` is that function with the count
   dropped. Both are generated for every `type` and every `union`, the verdict
   and the refusals identical; `read_<name>_bits` is what frames a second
   object behind the first in one buffer, the next one beginning at
   `div(bits_read + 7, 8)` bytes in. The name is claimed like any other
   generated name, so a `type FrameBits` beside a `type Frame` is refused
   rather than silently taking the same binding (§4.11). **In JAVA it is a
   second entry too**: `read<Name>Bits(value, data, bitOffset, numBits)`
   returns the bit position after the value, or `-1`, and its twin
   `write<Name>Bits(value, data, bitOffset)` writes from any bit; `read<Name>`
   and `write<Name>` are the offset-0 forms.
4. **`MaxBits` / `MaxBytes`** — constants: the longest path through the
   schema, with worst-case (7-bit) padding assumed at each alignment point.
   Size write buffers from `MaxBytes`; conservative is correct for a buffer
   bound. **`MaxBytes` is rounded up to the 8-byte write-buffer granularity
   every serialize runtime requires.**
5. **`ProtocolId`** — one constant per unit (§3).
6. **For a `union` declaration (§4.8):** the `<Union>Type` tag enum
   (`None = 0`, then the variants in declared order) with its `Max`
   extent in the §4.2 spelling — a member of the enum's own scope in C++,
   Rust, Dart, Java and Elixir, a separate constant beside it in C#, Go,
   JS and C — and its debug-name function, the value
   representation in each language's own idiom, and
   `Write<Union>`/`Read<Union>` with the tag framing — representation per
   target, behavior identical.

**Generated symbol naming:** functions attach per target idiom — C:
lower_snake free functions carrying the package prefix,
`example_write_ship_create(stream, value)` for `package example`, with
`schema_<package>_`-prefixed internal helpers; C++: free
functions `WriteShip(...)` in `namespace <package>`; C#: `static class
Schema` members in `namespace <Package>`; Go: free functions
`WriteShip(stream, &ship)` in package `<package>` (no overloading — the type
name is in the function name in every target, for uniformity); Rust: module
functions in `mod <package>`; JS: exported free functions
`WriteShip(stream, value)`, one ES module per schema file. The `package`
ident maps to the target's namespace/module/package concept verbatim. JS
storage members are the language's own lowerCamelCase — `object_id` is
`objectId`, its companions `textLength`/`itemsCount`, a union's tag
`type` — the first-letter-lowered form of the PascalCase field mapping
(without Go's initialisms, below), so two fields collide in JS exactly when
they collide under that mapping and the checker's existing registry covers
them; the checker adds only the JS-specific claims (a field
spelt as an `Object.prototype` member, and the module-scope bindings every
generated module declares). The generated function names are the family's
own `WriteX`/`ReadX`/`ZeroX`, target first like the runtime tier's
`WriteX(stream, value)`: the flat tier is `WriteXFlat(view, value)` and
`ReadXFlat(view, numBits, value)`. Go then spells the schema's words in every
generated name with Go's initialisms, `object_id` as `ObjectID`, `ProbeId` as
`ProbeID`, `ProtocolId` as `ProtocolID`; the checker claims that spelling
too, so two names it would merge are refused.

**There is no generated measure function.** `Write` returns the actual size,
`MaxBytes` sizes buffers, and that covers the real uses. Anyone who genuinely
needs per-value sizing can hand-write stream code beside the generated
code — the runtimes are unchanged and the two mix freely on the same wire. If
a real need appears, an opt-in exact measure (a generated running bit count)
is a clean later addition.

The generated API mirrors serialize.modern's `schema<...>` members — `Write`,
`Read`, `MaxBits`, `MaxBytes` — so the two feel like one family.

**Canonical encoding is a CONTRACT:** for a given schema and target, equal
post-quantization values produce identical bytes — deterministically,
forever, across compiler versions; the golden-wire gate is what pins it
(§3.1, §7.2). Consumers may byte-compare encoded forms as a dirty/equality
check; a canonicalization slip under that use is a correctness bug, not a
size regression.

**Alignment is stream-relative**: a type containing `align`, `string` or
`bytes` has layout dependent on its entry bit offset. Generated functions are
correct at any entry offset; the same type works standalone and nested.
`MaxBits` covers the worst case.

**Reflection is emitted, never requested.** Every unit gets one view file
carrying the reflection descriptors of every declaration and the registry
over them; nothing in the schema asks for it and no flag selects it. A
project that walks declarations compiles that file; a project that does not
never includes it and pays nothing for it. The surface it carries, and the
gates it is held to, are SPEC-TABLES.md §8.

**Every generated header names the tool.** A generated file opens with its
`Code generated by the schema compiler ... DO NOT EDIT.` line, and directly
after it, in the target's comment syntax, the line ``Schema:
https://github.com/mas-bandwidth/schema — to change this file, edit the
.schema source and run `schema generate`.`` A reader who meets the file in
another repository finds the compiler and the command from the file alone.
Where a target's line-length limit cannot hold the line (Lua's luacheck 120
columns, Java's 100-column canonical form) it is wrapped onto two comment
lines after the dash, the URL whole on the first. The line is a comment: no
generated code, protocol id or wire byte depends on it. Its text lives once,
in `internal/codegen/genheader`, and `TestGeneratedHeaderNamesTheToolInEveryTarget`
generates every registered target and fails any header without it.

**Output layout.** Each target emits one generated file per schema file —
`examples/Constants.schema` → `generated/cpp/Constants.h` — so the generated
tree mirrors the schema tree a person navigates. What a target adds to that
one file is its own, and the bullets below state it in full: a wire header
beside a data header, a table-side file per surface, a runtime home per unit,
or a file per declaration where the language demands one.

- **C++: the header splits into a data/wire pair.** `<Base>.h` is the DATA
  header (constants, enums, flags, structs and MaxBits/MaxBytes bounds)
  and includes `serialize.h` only when a storage type demands it — 128-bit
  storage, `serialize::int128_t`/`serialize::uint128_t` (an `int128`, a
  `uint128`, or a `fixed` whose I+F is 128; a narrower `fixed` is a plain
  `intN_t`); `<Base>Wire.h` is the WIRE header (`Write*`/`Read*` and
  the union tag pairs)
  and includes `<Base>.h`, plus `serialize.h` when the file emits a wire
  function (a file of only constants, enums and flags has a wire header with
  no serialize dependency), with cross-file wire deps
  riding the deps' wire headers. The split exists so a consumer can base its
  math types on generated structs without inheriting the serialize runtime at
  all (a codebase may vendor an older serialize generation whose macro names
  collide): data consumers include `<Base>.h`; wire consumers include
  `<Base>Wire.h`. A unit may not contain files named both `X` and `XWire` —
  the emitter refuses the collision. Everything sits in
  `namespace <package>`, under `#pragma once`, with cross-file `#include`s
  derived from actual references. **The type wire is HEADER-ONLY**, and
  stays so by ruling ("I think it's OK for types to remain header only"): a
  type is a struct and its codec, both of which a compiler folds into the
  caller, so there is nothing to compile once and link. A unit that declares
  TABLES emits two further pairs per schema file. `<Base>Table.h` /
  `<Base>Table.cpp` carries the table wire's codecs, its reflection
  descriptors, its TEXT FORM and the cooked form's `<Name>Open`
  (SPEC-TABLES.md §7) — a pair rather than a header because the table wire
  has a RUNTIME the type wire has no equivalent of (SPEC-TABLES.md §6.1,
  §13.5). Beside it, `<Base>Block.h` /
  `<Base>Block.cpp` carries the block form, which nothing declares and every
  fixed table has (SPEC-TABLES.md §19): include the header and compile the
  source beside it only if you use the form, and `<Base>Table.h` carries not
  one symbol of it. They are table-side files and add nothing to a table-free
  unit. **Every unit emits one further pair per UNIT** —
  `<Package>View.h` and `<Package>View.cpp` — carrying the unit registry and
  the reflection descriptors of every declaration (SPEC-TABLES.md §8.3,
  §8.5). It is per unit rather than per schema file because the registry is
  the set of everything the unit declares, and it is named for the package
  because two units may share one output directory (§3.2). It includes the
  unit's DATA headers and no wire header, so a tool that walks declarations
  inherits no serialize runtime — and a project that never walks them never
  includes the header or compiles the source.
- **C:** the same data/wire header pair per schema file (`<Base>.h` /
  `<Base>Wire.h`), mirroring the C++ split in C's own types. A unit that
  declares TABLES emits one further pair per schema file — `<Base>Table.h`
  and `<Base>Table.c` — on the C++ pair's terms and for the C++ pair's
  reason, plus `<Base>Block.h` / `<Base>Block.c` for the block form
  (SPEC-TABLES.md §19). The split is WIDER here than in C++: C has no inline
  variables, so the reflection descriptors and the text form's generic walk
  are DEFINED in the `.c` and only declared in the header, and a translation
  unit that includes the header for the wire codecs pays for neither.
  **EVERY NAME A C UNIT DECLARES CARRIES ITS PACKAGE**, because C has no
  namespace: a type is `<package>_<snake>_t` (`Vec3` is `example_vec3_t`), a
  function or file-scope object `<package>_<name>` (`example_write_vec3`,
  `example_ship_config_load`), a macro, enumerator or other constant
  `<PACKAGE>_<NAME>` (`EXAMPLE_MAX_OBJECTS`, `EXAMPLE_SHIP_TYPE_BOMBER`,
  `EXAMPLE_PROTOCOL_ID`), and a name under the reserved prefix takes the
  package after it (`SCHEMA_EXAMPLE_…`, `schema_example_…`). The table
  runtime is spelled the same way — `example_table_report_t`,
  `example_table_writer_t` — because its types are shaped by the unit (the
  id vocabulary is sized by the unit's ids, a pointered unit's reader carries
  members a value-only unit's does not), so two units hold two different
  definitions of them. Comments, string literals and member names keep the
  schema's spellings, so reflection and the text form are unchanged, and so is
  every wire byte. The name-first surface SPEC-TABLES.md §11 states is
  therefore `<package>_<name>_load`, `<package>_<name>_from_json`,
  `<package>_<name>_table_type`, `<package>_<name>_block_open`. What is the SAME
  TEXT in every unit — `SCHEMA_UNUSED`, the inlining and alignment macros, the
  compile-time assert, the flag-name and UTF-8 helpers — lives in ONE shared
  header, `SchemaRuntime.h`, emitted beside every unit byte-identically and
  defined once per translation unit; it carries `SCHEMA_RUNTIME_VERSION`, a
  hash of its own text, and every generated header checks it with a hard
  `#error`, so two units from compilers whose shared runtimes differ refuse to
  meet in one translation unit rather than one silently using the other's.
  **Two units' headers may therefore share one translation unit** —
  `test/c-two-units` builds two generations of one schema into one under
  `-Werror` and carries a value across them — and their `.c` files link into
  one program. The qualification is one pass over both emitters' output
  (`internal/codegen/cqualify`), which refuses by name a unit whose names
  would collide after it.
  **The C target reserves `SCHEMA_` and `schema_`**, and it is the one place a
  generated name and a declared name meet with no compiler between them:
  constants, enum variants and flag masks are all `#define`s here, so a
  collision with a generated macro is a SILENT REWRITE rather than a
  redeclaration error — the generator's `#ifndef` sees the user's definition
  standing and skips its own. The front end refuses a declaration whose C
  spelling is one of the macros the generated sources define.
- **Go:** one `.go` file per schema file, all in `package <package>` — Go
  packages are order-free across files, so there is no topo sort and no
  include graph to refuse. A unit that declares TABLES grows three further
  files per schema file — `<Base>Table.go` with the table wire's codecs and
  its reflection descriptors, `<Base>Block.go` (SPEC-TABLES.md §19) and
  `<Base>Cook.go` (SPEC-TABLES.md §7) for the two accelerators — plus one
  `<Home>TableJson.go` per unit carrying the TEXT FORM's single generic walk
  over those descriptors (SPEC-TABLES.md §16). A Go package compiles whole,
  so the separate file does not let a consumer leave the walk out of the
  build; the LINKER drops what nothing calls, and the file is what keeps that
  legible. A table-free unit grows none of it.
- **Rust:** one module per schema file (lowercased basename) plus a generated
  `lib.rs` declaring and glob re-exporting them. A unit that declares TABLES
  grows three per-file modules and three per-UNIT runtimes, all declared by
  that same crate root: `<base>_table.rs` with the table wire's codecs, its
  reflection descriptors and its TEXT FORM (SPEC-TABLES.md §16);
  `<base>_cook.rs` with the cooked form's `<Name>Cook` handles, their open
  paths and the layout const asserts those rest on (§7, §20.3);
  `<base>_block.rs` with
  the block form's projection and open path (§19); and beside them
  `table_runtime.rs`, `cook_runtime.rs` and `block_runtime.rs`, which carry
  each surface's shared runtime and the text form's one generic walk. **The
  three runtimes are named by the PACKAGE and not by a file**, on the rule
  §19.2 states for every port: a unit is one crate, so a second copy would be
  a duplicate definition rather than C++'s harmless re-inclusion behind a
  guard, and a runtime that lived in whichever file sorted first would
  relocate whole whenever a corpus file sorted earlier. Two more modules are
  always compiled and belong to neither accelerator: `build_version.rs`
  (SPEC-TABLES.md §20 — one digest answering "which build?", which both the
  block form and the cooked form compare against) and `<base>_records.rs` (the
  blittable `<Name>Row` records with their layout contract, because a cooked
  record IS the blittable row). **The block and cook modules sit behind cargo
  features, both on by default**, so a consumer that reaches for neither
  compiles neither — the Rust answer to §19's "the form costs nothing unless
  you include it". A table-free unit grows none of it, and its packet modules
  are byte-identical either way.
- **C#:** one `.cs` file per schema file, types at namespace level and every
  function and constant on `public static partial class Schema`, in
  `namespace <Package>`. A unit that declares TABLES emits three further
  files per schema file — `<Base>Table.cs` carrying the table wire's codecs,
  its reflection descriptors and its TEXT FORM (SPEC-TABLES.md §16), and
  `<Base>Block.cs` and `<Base>Cook.cs` for the two accelerators (§19, §7) —
  plus one RUNTIME HOME per unit and per surface, `<Package>Table.cs`,
  `<Package>Block.cs` and `<Package>Cook.cs`, where everything shared lands.
  Each of the three is one file rather than the C++ header/source pair
  because a unit's C# files compile into one assembly, so the shared runtime
  and the text form's generic walk are emitted once per unit rather than once
  per translation unit behind a guard; the home is named for the PACKAGE on
  §19.2's rule for every port. Every unit emits one further file per unit,
  `<Package>View.cs`, on the same terms as the C++ pair above.
  **A `type` and a union are structs** (.NET 8 or later, C# 12 or later):
  fixed arrays, strings and bytes live inline as `[InlineArray]` buffers,
  nothing allocates per value, and `Write`/`Read`/`Zero`/`Init` take the
  value by `ref`. Assigning a value copies it. `new T()` is the construction
  form — a type with a specified default gets a constructor that runs
  `InitT` — while `default(T)` and a fresh array element are the §5 zero
  form until `InitT` runs on them. Until the table surface takes its values
  by ref, a unit that declares tables keeps its declarations as sealed
  classes.
- **Dart:** one library per schema file, cross-file `import`s derived from
  actual references, with `show` clauses naming exactly the symbols used. A
  unit that declares TABLES grows two further libraries per schema file —
  `<Base>Block.dart` and `<Base>Cook.dart` (the two accelerators,
  SPEC-TABLES.md §19 and §7) — plus one RUNTIME HOME per unit and per surface,
  `<Package>Block.dart` and `<Package>Cook.dart`, which the per-file libraries
  import. The id-table wire and the text form ride one library per unit,
  `<Package>Wire.dart`; the fixed form rides `<Base>Fixed.dart` with its home
  `<Package>Fixed.dart`, and reflection the optional `<Package>View.dart`
  (SPEC-TABLES.md §3, §3.4, §8, §16). **A Dart library
  IS a file**, so a runtime shared across a unit's files must be public, and
  the home is named for the PACKAGE on §19.2's rule for every port: a runtime
  that lived in whichever file sorted first would relocate whole the day a
  corpus file sorted earlier. The backend spells **no private library-scope
  name at all** — a schema identifier may begin with an underscore, so a
  generated `_foo` at top level would be a collision no registry covers
  (SPEC-TABLES.md §11). A table-free unit grows none of it, and its packet
  libraries are byte-identical either way. The packet libraries' shared
  helpers (the float conversion scratch, the compressed-float rounding, the
  unsigned compare, the UTF-8 check) are static members of one class,
  `Schema`, in one support library per unit, `Schema.dart`, which each
  packet library imports with `show Schema`; `Schema` is a name every unit
  already claims, and the library's text is the same in every unit.
- **Java:** one `.java` file per schema file for the packet half, in
  `package <package>`. A unit that declares TABLES FANS OUT: **a public Java
  type lives in a file of its own name**, so the two accelerators are one
  file per declaration rather than one per schema file — `<Name>Block.java`
  (SPEC-TABLES.md §19) and `<Name>Cook.java` (§7) per table, and
  `<Name>Row.java` for every blittable record in the closure, plain `type`
  members included (§20.3). The shared runtime fans out the same way, one
  file per runtime type (`TableBytes.java`, `TableBlockInfo.java`,
  `TableCookInfo.java` and the rest), which is file-order independent by
  construction rather than by a rule and is why this port needs no named
  home; each of those spellings is claimed for every backend (SPEC-TABLES.md
  §11). `BuildVersion.java` is always emitted beside them and belongs to
  neither accelerator (§20). Java emits no table-wire source
  (`<Base>Table.java`): its port of the table wire wrote the form that
  preceded the id-table wire and was removed; schema#517 brings the current
  wire to Java. A table-free unit grows none of it.
- **Elixir:** one `.ex` file per schema file, carrying one `defmodule` per
  declaration under the unit's own namespace plus the file-scope module
  `<Ns>.<Base>` for constants, flags masks and the file's codecs, and one
  per-UNIT support module `<Ns>.PacketRuntime` (`PacketRuntime.ex`, a claimed
  name) holding the helpers every file's codecs import. When a
  declaration (type, enum, union or union tag module) of the unit already takes
  `<Ns>.<Base>`, the file-scope module steps aside to `<Ns>.<Base>File`; a
  fixed table whose value struct the table backend emits as `<Ns>.<Base>`
  (SPEC-TABLES.md §3.4) forces the same step-aside, and a declaration that also
  takes the stepped-aside name is still refused. A unit that
  declares TABLES grows the two ACCELERATORS' READ side per schema file —
  `<Base>Block.ex` (SPEC-TABLES.md §19) and `<Base>Cook.ex` (§7) — and two
  per-UNIT runtimes, `BlockRuntime.ex` and `CookRuntime.ex`. It emits no
  table-wire module (`<Base>Table.ex`, `TableRuntime.ex`): the Elixir port of
  the table wire wrote the form that preceded the id-table wire and was
  removed rather than carried; schema#515 brings the current wire to Elixir.
  `BuildVersion.ex` (SPEC-TABLES.md §20) is always emitted and belongs to
  neither accelerator, because a build version answers "which build?" and not
  "which form?". Each
  runtime is named for the PACKAGE and not for a file, on the rule §19.2 states
  for every port: a unit's modules compile into one application, so a second
  copy would be a duplicate module rather than C++'s harmless re-inclusion
  behind a guard. **The two accelerators are READ-ONLY here**, and that is the
  language rather than the port: a BEAM term has no layout a producer could
  write, so this backend opens a block or a cook another build wrote and reads
  every slot at its offset. A table-free unit grows none of it, and its packet
  modules are byte-identical either way.
- **JavaScript:** one ES module per schema file, cross-file `import`s derived
  from actual references; classes whose constructors initialize every member
  in declaration order. `InitX` restores a type's construction values in
  existing storage; `ZeroX` applies the §5 zero form. **Generated JS never imports the serialize runtime** —
  every wire call is a method on the stream parameter, so no wiring file
  exists. Every JavaScript packet writer checks in every build; generated
  modules read no `NODE_ENV` of their own. An enum's or a tag's frozen variant object holds
  its variants only — the extent is the module constant `<Name>Max` — so
  `Object.values` enumerates variants. Beside it, **every schema file that
  declares types or unions also emits `<Base>Flat.js`** — the FLAT tier, a single-word bitpacker
  inlined at every field with no runtime import at all, held byte-identical
  to the runtime tier by a standing gate. The flat tier's writer holds its
  checks in every build, whatever `NODE_ENV` says: it reads no `NODE_ENV`
  and selects no production variant. It emits one writer per type, so a value
  its declaration does not admit refuses in every build.
  The READ side is never configurable in either tier. **Every packet module
  ships its TypeScript declarations beside it** — `<Base>.d.ts` and
  `<Base>Flat.d.ts`, emitted from the same IR walk, accepted by `tsc
  --strict` and by `tsc --checkJs` consumers; a table-tier module carries
  none yet, and a declaration naming a table class types it `object`. A unit that
  declares TABLES emits three further modules per
  schema file — `<Base>Table.js` for the table wire's codecs, its reflection
  descriptors and its TEXT FORM (SPEC-TABLES.md §16), and `<Base>Block.js`
  and `<Base>Cook.js` for the two accelerators' READ side (SPEC-TABLES.md
  §19, §7). They are three modules rather than the C# single file because a
  block and a cook are compiled by a consumer that opts into them, and
  because a Table module carrying one block symbol is what the zero-cost gate
  refuses. Everything SHARED by a unit — the table runtime, the text form's
  generic walk, the record accessors — is emitted ONCE into
  `<Package>Table.js` / `<Package>Block.js` / `<Package>Cook.js` and imported
  everywhere else: an ES module is file-scoped, so a second copy would be a
  second, unequal binding, and naming the home for the PACKAGE keeps file
  order from moving it (SPEC-TABLES.md §19.2).

Each generated file is headed by the source file's BASENAME
(never an invocation-relative path — the same input must produce the same
bytes wherever the compiler runs), the protocol id, and a do-not-edit line.
Output is **deterministic to the byte** for identical input; no external
formatter runs in the build or test path (goldens pin the emitters' own
output — formatter version drift must not be able to break a golden). The
emitters are written to produce formatter-clean code instead — except the Go
emitter, which routes its output through the stdlib `go/format` in-process
(not an external tool; versioned with the compiler's own toolchain):
gofmt-clean by construction, and a free refuser — generated code that does
not parse fails generation loudly.

### 6.2 Code shape — a stated divergence from serialize.modern

serialize.modern's zero-overhead contract is enforced by disassembly: no
calls, no loops, one spliced constant path per branch outcome and per
possible array count. That is the right contract when fighting the template
abstraction penalty from inside the consumer's compiler. schema emits
**source**, and its contract is different on purpose:

> **Generated code is the code a careful expert would hand-write against the
> runtime's serialize API: separate read and write functions, sequential
> field operations, honest loops for arrays, honest branches for `if`.**
> Register allocation, unrolling and constant-folding are the target
> compiler's job — it sees straight-line calls into an inline-friendly
> library with every width and range a literal constant, which is precisely
> the input optimizers are built for.

Read and write are generated as separate, tailored functions per type and per
view — no unified `Serialize` template. A unified function was always C++'s
trick for keeping read and write from drifting apart; the schema is that
single source of truth now, so the trick retires from generated code. The
runtimes' own unified paths are untouched — they serve people hand-writing
serialization beside the generated code.

Two refinements sit inside this contract in the C++ reference, both
byte-identical to the plain form and both measured. A fixed `[N]uint8` array
at a statically byte-aligned position rides ONE `write_bytes`/`read_bytes`
rather than a per-byte loop (the bulk path's internal align is zero bits
there; ~2x on byte-array-heavy types). And every generated `Write*`/`Read*`
is spelled `SCHEMA_WRITE_INLINE`/`SCHEMA_READ_INLINE`, an unconditional
always-inline demand (plain `inline` where a compiler has no spelling for
it), because a fallible read chain otherwise decays below the inliner's
cold-callsite threshold.

"Sequential field operations" is the C and C++ shape, not every port's.
Rust, Go, C#, Dart, Elixir, Java and the JavaScript flat form fold each
maximal run of fixed-width fields into whole words at generation time:
values are packed with literal shifts and masks and handed over a word at a
time, and a read unpacks them the same way behind one bounds check per word.
The wire is bit-identical to the per-field form; the source shows packed
words instead of one call per field, and Rust names each word's field bit
spans in a comment beside it.

What this buys: generated source stays small and reviewable, count ranges
need no cap, and the backends stay simple enough to verify against each
other. What it forgoes: the last-mile instruction-level guarantees of the TMP
splicer. The v1 performance thesis is that eliminating unified-function
branching and runtime range computation captures most of the win; a
bitpacker-level emission mode for fixed-layout structs remains available
behind the same byte-identity tests if measurement ever shows a gap worth
closing.

### 6.3 Per-target notes

C, C++, C#, Rust, Java, JavaScript, Dart, Elixir and Go are covered below, in the two groups §1 draws. The six that read
and write through a serialize-family runtime:

| | C | C++ | C# | Go | JavaScript | Rust |
|---|---|---|---|---|---|---|
| emits against | `serialize_write_stream_t`/`serialize_read_stream_t` free functions | `WriteStream`/`ReadStream` methods (or `serialize_*`-equivalent calls) | sealed `WriteStream`/`ReadStream` (`ref` params, `bool` returns + sticky `Error`) | `WriteStream`/`ReadStream` concrete types (no interface dispatch) | methods on the stream parameter — generated JS never imports the runtime | `WriteStream`/`ReadStream` via the `Stream` trait, monomorphized |
| error idiom | `int` 1/0 early-out; the stream latches the error, generated validation refusals included (`serialize_read_fail`) | `return false` early-out | `bool` early-out; counts checked before loops; latched `Error` for callers | sticky stream errors; counts checked before loops; `return stream.Err()` | `bool` early-out; validation failures return false without latching, stream failures latch on `stream.error` | `?` propagation of `serialize::Error` |
| buffer contract | write buffers multiple of 8; read allocations extend ≥8 bytes past packet data (required) | write buffers multiple of 8 (asserted); read allocations extend ≥8 bytes past packet data (required) | write buffers multiple of 8 (throws); reader takes (buffer, bytes), no slack required | write buffers multiple of 8; ≥7 bytes read slack for the fast path | caller-owned DataViews; the flat tier requires ≥8 bytes read slack past the payload | write buffers multiple of 8; ≥8 bytes read slack for the fast path |

JavaScript is typed by declaration files rather than JSDoc: each packet
module ships `<Base>.d.ts` (and `<Base>Flat.d.ts`) beside it (§6.1), with the
stream parameter typed structurally by the serialize.js methods the code
calls.

The three self-contained targets — no runtime library, so there is no stream
object to emit against; the bit reader and writer live in the generated code:

| | Dart | Java | Elixir |
|---|---|---|---|
| emits against | free functions over a caller-owned `ByteData` view | `static` methods on the file's class over a caller-owned `byte[]` | module functions over a binary; read and write thread the output, scratch and bit position as rebound accumulators — no stream struct |
| error idiom | `bool` early-out | `boolean` early-out | `{:ok, value}` or `:error`; the body throws `:invalid` to a catch at the surface |
| buffer contract | write buffers hold `<name>MaxBytes` (a multiple of 8); read buffers need NO slack past the payload | write buffers hold `<NAME>_MAX_BYTES` (a multiple of 8); read buffers need NO slack past the payload | `write_<name>!/1` returns the binary and raises `ArgumentError` on a contract violation, `write_<name>/1` returns `{:ok, binary}` or `{:error, message}`; read buffers need NO slack past the payload |

**Dart runs on the VM, AOT and dart2wasm, not on dart2js.** The generated
Dart holds 64-bit values bit-transparently in `int` and moves them through
`ByteData.getUint64`/`setUint64` and `Uint64List` views. dart2wasm has a
64-bit `int` and compiles and runs it; dart2js has neither 64-bit integers
nor those typed-data members, and it refuses the output at compile time (the
protocol id, a 64-bit literal, is the first error). A web build of a
schema unit takes dart2wasm, or the JavaScript target.

## 7. The compiler

Go, zero third-party dependencies, one static binary: `schema`.

```
schema check      [--verbose] [dir|files...]   // parse + typecheck; exit code for CI
schema generate   [--lang c|cpp|cs|dart|elixir|go|java|js|rust]
                  [--out <dir>] [--verbose] [dir|files...]
schema id         [dir|files...]               // print the protocol id
schema projection [dir|files...]               // print the wire shape projection (§3.1)
schema build-version [--facts] [dir|files...]  // the cook/block id, and the text it digests (SPEC-TABLES.md §20)
schema tables-baseline [--update --reason "..."] [--verbose] [dir|files...]
                                               // the table wire's evolution gate (SPEC-TABLES.md §18)
schema fmt        [--verbose] [dir|files...]   // the canonical formatter, and the only command that writes a schema file
schema pack       --root <Table> --out <file> [--message [--announce <file>]] [--verbose] <tree-dir> [dir|files...]
schema unpack     --root <Table> --in  <file> [--announce <file>] [--one-file] [--verbose] <tree-dir> [dir|files...]
                                               // a text tree to a table-wire file, and back (SPEC-TABLES.md §17)
schema cook       --root <Table> --in  <file|tree-dir> --out <file>
                  [--byte-order little|big] [--attribution <file>] [--verbose] [dir|files...]
schema cook-check [--root <Table>] [--attribution <file>] [--verbose] <file.cook> [dir|files...]
schema uncook     --root <Table> --in  <file.cook> --out <file> [--attribution <file>] [--verbose] [dir|files...]
                                               // the cooked form: produce, validate, and back to the wire (SPEC-TABLES.md §7)
schema version
schema help
```

**Thirteen commands, plus `help`, which prints exactly the thirteen.** Six
serve the type wire this document specifies; the other seven belong to the
table wire and are specified in SPEC-TABLES.md, because one binary reads one
set of declarations and both wires are declared in it.

Success is silent. Commands whose printed output is their answer (`id`,
`projection`, `build-version`, `version`) print it; everything else prints
nothing unless `--verbose` asks for the per-file report — the files
`generate` wrote, the files `fmt` rewrote, `check`'s ok line, the
header facts a cook was written with. Errors and
diagnostics always reach stderr, and exit codes do not depend on verbosity.
`pack`, `unpack` and `cook` exit nonzero when their read refuses the input;
a report that counts only lawful evolution — an unknown field from a newer
writer, a widening — prints its line and exits 0.

**`fmt` is the only command that writes a schema file.** Every other command
loads the unit as it sits on disk and leaves it byte for byte alone, so a
read-only checkout, a sandboxed build, a concurrent generation and an editor
integration all work, and a command that answers a question never edits the
source it answered about. Formatting decides no answer: the unit a canonical
file declares is the unit its unformatted twin declares, and the protocol id
depends only on the wire shape (§3.1). One style, no options, no separate
binary; a file already in format is never touched. The formatter carries two
built-in refusers: it re-parses its own output and structurally compares the
AST against the input's, refusing to write on any difference (a formatter must
never change meaning), and it verifies its own idempotence on every run.

### 7.1 Pipeline

```
*.schema → scanner → parser → AST → resolver/checker → IR →
         {c, cpp, csharp, dart, elixir, golang, java, js, rust} backends
```

- **Scanner/parser: hand-written, recursive descent**, in the style of the Go
  toolchain's own `go/scanner`/`go/parser`. No parser generators. The
  language is LL(2); hand-rolled parsing is what makes precise diagnostics
  cheap. The parser recovers at declaration boundaries so one error does not
  hide the rest.
- **Resolver/checker**: name resolution across the unit's files, constant
  folding (arbitrary-precision with per-use fit checks, §4.2), the shape
  checks of §4.6, and the dominance rule of §4.5.
- **IR — the load-bearing design decision.** The checker lowers to a small,
  fully-resolved intermediate representation, and backends consume only the
  IR — a per-target divergence must be written into a printer to exist at
  all. **The IR preservation invariant: the IR keeps every parameter that
  affects (a) the bits written, (b) the value decoded from given bits, or (c)
  the set of inputs a read rejects.** Concretely: ranges stay exact
  `(min, max)` pairs with derived widths (width alone loses the reject set —
  a [0,5] and a [0,7] range share a width and differ in what they reject);
  compressed floats keep `(min, max, resolution)` with derived step count
  (min and resolution determine decoded values); enums keep
  `(variant count, max)`; strings, bytes and arrays keep exact bounds;
  `const` keeps `(value, bits)`; back-references resolve to field indices;
  branches and counts are explicit; names of structs, fields and variants are
  carried — the backends print them. The IR's stability obligation is what
  the golden-wire gate (§7.2) holds still across compiler versions.
- **Backends: dumb printers.** Hand-written emitters (a small indent-aware
  writer helper), not `text/template` — codegen wants precision. Each backend
  is a small package a reviewer can hold (two to seven files).

### 7.2 Testing

The conformance program is seven gates. `make test` runs all of it;
`make update-goldens` re-pins deliberately.

1. **Golden source tests**: schema in, generated source compared
   byte-for-byte against checked-in goldens, every backend. Deterministic
   output makes this exact.
2. **Golden ids**: `schema id` over the conformance corpus pinned as exact
   values — the tripwire on §3.1's hash: any change to how the id is computed
   breaks every pinned value loudly.
3. **The wire oracle**: for each conformance schema, a hand-written
   classic-serialize stream twin in C++. Generated C++ must produce
   byte-identical output to the twin and each must decode the other — the
   same gate serialize.modern runs, against the same oracle.
4. **The cross-language matrix — the whole point**: every writer × every
   reader, property-driven random instances, identical bytes, identical
   decoded values under §5's whole-object rule. This needs per-target
   generated test scaffolding — instance generators respecting every
   range/branch/count, and a canonical dump format for cross-language value
   comparison — budgeted as part of the conformance harness, not
   hand-written per schema.
5. **Malformed-input agreement**: bit-flip sweeps over valid packets; all
   generated readers must agree on accept/reject — and, for accepted inputs,
   on the decoded value (§5 leaves rejected outputs unspecified).
6. **Compiler robustness**: Go-native fuzzing on scanner, parser and checker;
   every diagnostic in the suite asserted by exact message and position. The
   diagnostics suite covers generated-name collisions: companion length/count
   names, the dispatch surface, and the per-declaration generated symbols are
   claimed names the checker refuses (§4.6). **Each refusal the annotation
   rules add carries its accepting twin**, so no case can go green by the
   checker forgetting it: a `///` block above `package`, above a `const( )`,
   `reserved( )` or `align` item, and above a closing brace; a `///` block
   held off its item by a blank line and by a `//` line; and a `///`
   trailing code on an item's own line — each beside the same text written
   `//` and accepted as an ordinary comment (§4.1); a `}`
   on the same line as a qualified variant, beside the two-line spelling
   accepted; a bare `min` on a `string(N)` field, beside `min = 0` on a
   ranged integer accepted (§4.2); a reserved word written as a tag; a
   repeated tag; and a tag repeating a valued key already on the line. **The
   two variant-list LEXER rules are held here too**: a list whose commas lead
   their lines parses as one separator per variant rather than two, and a
   mixed comma-and-newline list parses and re-emits under §7.4's rule 5.
7. **Golden wire bytes**: per conformance schema, fixed instances with
   checked-in expected wire bytes, every target. This is the one artifact
   that survives a coordinated emitter-plus-oracle change, and a golden-wire
   break is the stop-the-line event §3.2 describes — never a quiet re-pin.

**Selected-arm construction (§4.8).** `examples/ArmDefaults.schema` has a
seven-bit independent packet oracle, byte `0x51`: arm `first`, zero used
entries, marker `5`. Every language's packet suite checks the written byte
and bit count, then reads it twice. Targets with backing capacity poison
the selected payload before each read and require declared defaults in both
unused entries; managed targets also check that existing storage is retained.
JavaScript exercises both runtime and flat readers, and a second bulk-bearing
case exercises C#'s ordinary reader beside its batch reader. Elixir checks
fresh immutable construction. `make packet-arm-defaults-negative-controls`
restores zero-only selection independently in each changed decoder path and
requires the selected-payload default assertion to fail; a compile failure
does not satisfy that control. These controls also run through `make test`.

**Floating-point discipline.** Strict IEEE-754 arithmetic is the normative
wire for compressed floats: a fused multiply-add diverges by one quantization
step at boundary values, so every leg computes a compressed float's
quantization without fused multiply-add — the C and C++ conformance builds
compile with `-ffp-contract=off`, Go rounds each product explicitly (an
explicit rounding conversion of each product), and java, cs and elixir rely
on the language's strict semantics (2026-10-12; `docs/rulings.json`,
`strict-ieee-arithmetic`, all features across all languages) — and the
golden-wire corpus pins compressed-float values
chosen to DISCRIMINATE — values where a fused or double-precision build
produces a different step index — with the discrimination property itself
asserted in the C and C++ legs, so a vector cannot quietly stop
discriminating.

CI needs every target toolchain for gates 3–5 and 7; that cost is accepted —
it is the product's central claim.

### 7.3 The corpus discipline

The examples corpus (`examples/`) is the language's proving ground: a
construct earns its place by a realistic example needing it, and a construct
no example needs is a construct the language may not need. The corpus must
always compile under the spec as written (`make check`), and it feeds the
golden pins of §7.2 — so the language's own examples are also the compiler's
first test suite.

### 7.4 schemafmt — the one style

gofmt's philosophy: one style, no options. Built as the parser's first
consumer, and run by `schema fmt`, which is the only command that writes a
schema file. Rules:

1. **Indent: 4 spaces** per block level, never tabs. **Braces are Allman**
   (§4.1): a multi-line block's `{` on its own line at the construct's
   depth, `else` alone between its braces; a one-line `{ ... }` group stays
   whole. One field or declaration per line.
2. **Alignment groups**: within a contiguous run of fields — broken by blank
   lines and by comment lines — pad names to align the type column, and pad
   past the longest DEFINITION (the type plus any `= default`) to align the
   `|` qualification column. The same rule aligns `=` in const runs. Single
   space minimum between columns. **A `///` DOC comment does not break the
   group** (§4.1): it belongs to the field under it rather than standing between two
   fields, and a run whose every field is documented would otherwise become a
   run of one-field groups and lose the column the rule exists to produce.
   Any other comment line breaks the group as before.
3. **Qualifications**: `| min = 0, max = MaxHealth` — a space each side of
   `|`, spaces around `=`, comma-space between entries. Valueless markers
   first, then valued keys — the PARSER accepts any order and this rule is
   where the one order comes from (§4.2). A trailing `//` comment survives
   after the section.
3b. **Migration is a one-shot mode, not the formatter's default**:
   `schema fmt -migrate` additionally accepts the two RETIRED spellings —
   the trailing `[ ... ]` attribute block (with its default after the
   attributes) and the `[<= N]` bound — and re-emits the file in the
   CURRENT canonical form: qualifiers moved right of `|`, the default moved
   before the pipe, a qualified declaration's body brace moved to the next
   line, then the ordinary rules above. An attribute block wrapped across
   lines (the old grammar allowed it) is refused with "unwrap the attribute
   block first" — a wrapped block can carry interior comments that have no
   home right of a pipe. Plain `schema fmt` refuses retired spellings
   exactly as the compiler does.
4. **Expressions**: single spaces around binary operators.
5. **Enums**: the variant list is one line while it fits (a qualified enum
   is two lines by grammar — the list is the measured unit); the wrap
   trigger is decided at the first multi-line instance (no line-length
   limit exists). **A list in which any variant carries a qualification or a
   doc comment is one variant per line with NO commas**, the separator being
   the newline (§4.1), and the `|` column is aligned across the list by rule
   2. That is the one form in which the comma and the pipe would compete for
   the end of a line, and the formatter answers it the same way at every
   list rather than mixing the two spellings inside one. **A MIXED list — a
   comma after one variant and a newline after the next — is accepted by the
   parser and normalized here**, to this rule when any variant is qualified
   or documented and to the comma form otherwise. Two separators is what
   admitting the newline cost, and the formatter is where that cost is paid
   rather than in a diagnostic.
6. **switch/case** (reserved for `switch`'s return): `case` at the same
   indent as its `switch`; a single-item case body inline after the label,
   bodies column-aligned across the cases of one switch; multi-item bodies on
   following lines, one level in.
7. **Blank lines**: collapsed to one; preserved as group separators.
8. **Comments preserved, never reflowed** — file-header block, section
   dividers (`// ---- name ----`), and doc comments stay attached to what
   they precede.
9. **schemafmt never reorders declarations** — a formatter formats; it does
   not move code. (Declaration order at file scope carries no wire meaning
   (§3.1), so the aspect layout (§2) stays a convention. The order of
   variants INSIDE an enum, a `flags` or a union is the opposite — declared
   order is the wire, an enum's ordinal and a `flags` bit position and a
   union's tag alike (§4.2, §4.8) — and that is the second reason a
   formatter never sorts.)

## 8. Repository layout

The public Go API is `compiler/` and `ir/`; everything under `internal/` is
implementation, with no compatibility promise (VERSIONING.md).

```
cmd/schema/            the CLI — a client of the public API, and nothing more
compiler/              PUBLIC: the driver — load, generate, format, and
                       the generator registration interface
ir/                    PUBLIC: the lowered form; the wire shape projection
                       (§3.1); the derived parameters the backends share
internal/scanner/      tokens, positions
internal/parser/       AST construction, error recovery
internal/ast/
internal/check/        resolver, constant folding, shape checks, dominance rule,
                       the protocol id
internal/format/       schemafmt
internal/codegen/      one directory per backend (c/, cpp/, csharp/, golang/,
                       ...) — registered on the driver through the public
                       generator interface — and beside each its table
                       emitter (ctable/, cpptable/, cstable/, gotable/, ...)
                       (SPEC-TABLES.md)
internal/fuzz/         compiler fuzzing (gate 6)
internal/publicapi/    the acceptance gate: an external module, public API only
examples/              the corpus — always compiles under this spec as written
examples128/           the fixed-point + 128-bit corpus
testdata/              golden generated source, golden ids, golden wire bytes
test/                  the per-language wire test legs
bench/                 the benchmarking program (see bench/BENCH-STANDARD.md)
notes/                 extracted runtime API contracts (design inputs, non-normative)
SPEC.md                this document
```

License: AGPL-3.0, with an explicit additional permission for generated
output — see LICENSE.

## 9. Open questions, gathered

Rows keep their numbers permanently — code and corpus cite them as `§9 qN`.
Every row to date is settled, deferred with its design banked, or discarded.

1. ~~Strings as byte strings~~ — settled: §4.7. One shape for
   `string`/`bytes`; every backend composes the wire from primitives; the
   UTF-8 encoding check and the interior-null check are generated-code
   validation in every target.
2. ~~Storage-type overrides~~ — settled by the integer family: storage is
   declared by the type name (`thrust int8 | min = 0, max = 100`); no
   override mechanism exists.
3. ~~Wide strings and relative integers~~ — text is UTF-8 `string(N)` and
   there is no wide text (§4.12). Relative integers are out
   of scope by decision (§4.10): the construct belongs to the delta layer,
   which is replicant's and serialize.pro's.
4. ~~`schemafmt` timing~~ — settled: built early, as the parser's first
   consumer; rules in §7.4.
5. ~~Doc comments~~ — settled: §4.1, and OPT-IN. A `///` block binds to the
   declaration, field, variant or arm below it and rides the IR verbatim into
   the `doc` descriptor column (SPEC-TABLES.md §8) and into line comments in
   the generated code; a plain `//` block above the same item stays an
   ordinary comment and reaches nothing. No id moves either way.
   `| doc = "..."` is refused by name (§4.11) — one text, one spelling.
6. ~~A root/packet marker~~ — discarded.
7. ~~Const expressions over enum counts~~ — settled: `E.Max` (§4.2);
   `const NumTeams = Team.Max`. `len(Team)` was declined: it has three
   plausible meanings, and every one sizes enum-indexed tables wrong — the
   max is the true primitive.
8. ~~Platform-conditional constants~~ — settled: constants are
   platform-uniform (§4.2); platform-varying tuning stays in application
   code.
9. ~~Explicit enum variant values, flag enums, the separator~~ — settled:
   canonical enums only (§4.2) — explicit and sparse values are declined
   permanently; `flags` is supported (§4.2); variants are comma-separated.
10. ~~Sentinel-terminated collections~~ — deferred to the delta pass,
    which designs all three measured terminator idioms at once
    (bool-continuation, sentinel value, stop action). Readers are
    structurally oblivious to packet splits, so the language owes readers
    only a terminated-stream loop.
11. **Enum subranges, and the enum-as-index pattern** — deferred; the design
    is banked here for its return, likely with the claiming/index pass. Two
    kinds of enum-driven value are both required: an enum that can carry null
    (`None` — the plain `enum`), and an index over an enum's valid values
    that excludes it (laser index, missile index). The banked `enum_index`
    design: a type-level declaration; wire = value − 1 in [0, max − 1];
    storage keeps 0 as an unset sentinel that is never wire-legal. The v1
    consequence, stated plainly: a kind field is a plain `enum`, so a
    `[1, max]` create wire is not expressible — one unused wire value is
    spent per kind field. The derived-range rule stays normative (§4.2); the
    general `index(Set)` feature stays deferred with `index` informally
    reserved (§1).
12. ~~`int` → `int32`?~~ — settled by the integer family: bare `int` is
    gone; every integer names its width, and `int`/`uint` are reserved purely
    to give a helpful diagnostic.
13. ~~Interpolation policy~~ — settled: no interpolation generation;
    interpolation stays hand-written until a claiming pass assigns per-tag
    actions (§4.2, Tags).
14. ~~The replication-policy boundary~~ — discarded: no send-scheduling
    knobs (priority/TTL/coherence) exist in this architecture, and no policy
    attributes ever will. schema fully owns serialization; nothing else was
    ever in scope.
15. ~~The engine interop surface~~ / 16. ~~The engine adoption asks~~ —
    discarded; externally-derived interop and adoption material is out of
    this repo.
17. ~~The unsigned fixed-point spelling~~ — settled: the explicit
    `ufixed(I, F)` keyword (§4.3, §4.6), storage always manifest in the type
    name — the integer family's own int/uint precedent. Deriving signedness
    from `min >= 0` was declined because a field's storage type would
    silently change when a bound crossed zero.
