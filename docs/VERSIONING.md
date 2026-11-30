# Versioning

If anything is going to be wrong with this library, it is going to be that we
did not think something through for versioning. Serialization libraries do not
die of slow code. They die in year three, when a save file written by a build
nobody has anymore meets a build the writer never saw, and something that was
promised on a page turns out not to be true in the bytes. This page is the
promise, stated so that it can be checked. Every fact on it is one of three
things: held by a test in the repository (a pinned *golden* the tests compare
against, or a *negative control* that breaks the guarded thing and confirms
the gate goes red), cited to the issue that will hold it, or wrong. There is
no fourth category. A pull request that changes any fact here changes this
page in the same pull request.

## The promise

The table wire is pre-release until 3.0.0. Before that release its files may
change in a minor version, announced first, and the promises below are made
at 3.0.0. The packet wire's promises are held within a release by the pinned
goldens, and across releases by the previous-release differential (#463),
named in its section below.

1. **From 3.0.0, a newer build reads the data of every older build of the
   same major, and nothing crashes on any input.** A table wire from an older
   build reads in a newer one across every lawful edit; an older build given a
   newer build's data may refuse it by name, which is lawful (R17, 2026-11-22:
   "the newer reader can read old data, but never the other way"). On the
   newer reader: an unknown field is skipped and counted, a widening is
   counted, and an edit the reader cannot honour (a changed kind, a value
   past a tightened bound) refuses the whole load by name and never crashes.
2. **Nothing is misdecoded.** A value is read as what it was written as, or
   the load refuses by name. The edits the wire cannot report, the *silent
   class* (the bold cells in the table below), are refused at compile time by
   a committed baseline, so commit one before the first build whose data
   leaves the building; the one the repository could not refuse until the
   retired-names ledger landed, a retired name reused, is #441.
3. **Identity is the name.** A field, an enum variant, a union arm and a
   table are identified on the table wire by the hash of their name. Add
   anywhere, remove, reorder. A rename that must keep its data declares the
   old name with `was`, and a `was` moves nothing anywhere. `was` is an
   attribute of a table's own fields, of a table declaration, of an enum
   variant and a union arm, and of the fields of a `type` that a table
   reaches. Every name the table wire carries can be renamed under it.
4. **Two ids and no third.** The *protocol id* versions the packet wire and
   is the only thing two peers compare before they talk. The *build version*
   versions the cooked and blocked forms and addresses every cooked asset. An
   edit inside a `table` body moves the build version and never the protocol
   id. An edit to a `type`, to an enum or union declaration a `type` REACHES,
   or to any `flags` declaration, moves both, a variant or arm reordered or
   renamed included, because that order is the wire. An enum or a union only
   tables reach moves the build version alone, which is what makes a content
   addition a table edit (SPEC.md §3.1). A `was` rename moves neither.
5. **Same-build forms match or refuse.** A cook or a block opens under
   exactly the build version that wrote it, by a header match, and otherwise
   refuses: `Open` returns null, and the tool's `uncook` names the mismatch.
   They are never read across a version.
6. **The kind set is closed within a major, and the newer reader reads old
   data, never the other way** (R17). A kind outside the set is damage to a
   reader of this major wherever it is met, and the whole load refuses. Kind
   `31`, once the escape a later major would have ridden for an older reader
   to skip (#434), is held by name and never written.
7. **Ids are 64 bits, and the wire form is versioned.** Every id on the table
   wire is a 64-bit name hash, carried in an id table and named by a
   reference: once per FILE under the variable form, and once per CONNECTION under
   the message form, which announces the unit's whole vocabulary and then
   carries none of it (#523). The first byte is the form version, so a reader
   that meets a later form
   refuses by name rather than reading it as damage (#435). A 2.x table file
   is not a 3.0.0 table file: a studio already shipping on 2.x keeps its 2.x
   binary, renders each file to text with it, and packs the text with 3.0.0.
   The text form is keyed by names and carries no version, which is what makes
   it the bridge.
8. **Peers connect on the protocol id and may differ in build version.**
   Cooked assets are local on both sides, so a build-version difference is
   not a connection question, and table data crossing a connection between
   builds is the ordinary case.
9. **A patch release never moves the protocol id or the build version's form,
   and never changes a byte under an unchanged id.** A minor may move either
   only together with the wire, announced first. A major is when your world
   breaks. The cross-release gate that proves this is the previous-release
   differential, `make release-differential` (#463).
10. **A build can keep what it cannot name, when the caller asks.** Unknown
    fields are dropped on rewrite by default, and the never-clobber rule below
    is the consequence. A caller that opts in at `Load`, with bounded side
    storage it declares and owns, keeps every unknown FIELD's bytes, and `Save`
    writes them back into the body they came from, so a player who rolls back
    to an older build, saves, and rolls forward again keeps the newer build's
    fields. **The promise is exactly as wide as the sharp edge below says.**
    It is a REGION round trip and not a builder one, so a root of the variable
    class has it and a fixed-class root has none. It covers unknown FIELDS
    and not unknown enum variants, union arms, keyed-array slots, node
    records, node indices or the node table itself. And it covers the
    `unknown` class alone; everything else a reader cannot take, it refuses
    whole, so there is nothing else to lose. It is opt-in, it
    allocates nothing, and every gap counts `retain_lost`. Specified in
    SPEC-TABLES.md §6.6. The C++ reference, C# and Go carry it; C, Rust, Java,
    JavaScript, Dart and Elixir do not yet.
11. **This page moves with the facts.** #446's golden now reads the evolution
    table below — `TestEvolutionTableFrames` in `internal/baseline` runs a
    fixture per row through all three frames and pins the verdicts, and
    `TestEvolutionTableEveryRowHasAFixture` refuses a row with neither a
    fixture nor a named reason — and the rest is review.

## Two wires, two stories

Schema produces two wires from one language, and their versioning stories are
opposites on purpose.

The **packet wire**, what `type` declarations produce, is positional and
compact. Every bit is placed by the schema; nothing on the wire says what it
is. Two sides can read it only if they agree on the schema exactly, and the
protocol id is how they find out. There is no evolution on this wire, no
optional-field machinery, no tags, because a packet is read by the build that
was shipped with the one that wrote it. This is where the bytes-per-packet
budget is won.

The **table wire**, what `table` declarations produce, is self-describing and
carries evolution. Every field carries its identity and its kind; a reader
skips what it does not know, defaults what it does not find, and refuses
everything else by name (SPEC-TABLES.md §4, §6.5). It costs bytes for that,
deliberately: this is the wire for data that outlives the build that wrote it,
whether on disk or crossing a connection between builds. A five-year-old file
reads in today's build, and the reader learns exactly what it could not
understand.

**Anything that outlives a build rides tables.** A replay recorded as packet
streams dies with the first type edit; a replay recorded as tables reads for
years. A save is a table. A cooked asset's source is a table. A packet is for
the wire between two builds that ship together, and for nothing else.

## The packet wire and the protocol id

The protocol id is the low 64 bits of SHA-256 over the unit's *wire-shape
projection*, where a unit is a directory of `.schema` files compiled together.
The projection is a text rendering of every fact that determines packet bytes:
field order and names, kinds, widths, bounds, capacities, defaults, branch
structure, enum storage, flags bits, enum and flags variant names in
declaration order, union arm order and arm names. It excludes what the bytes
cannot see: comments, `///` doc comments among them; layout; declaration order
across records; `const` declarations, whose values are already resolved into
the bounds it carries; tags and native-type attributes, wherever they are
written; and every declaration no `type` reaches, `flags` excepted. A source-text hash would
produce spurious mismatches, and hashing the compiler's internal structures
could produce a spurious *match*, which is the dangerous direction. The
projection is the thing in between. `schema id` prints the id and
`schema projection` prints the text it is taken over.

Two version lines ride the top of that text, and bumping either moves every
protocol id in existence:

- **`ProjectionVersion`**, the rendering's own version, for the day the
  projection must describe something it previously did not.
- **`WireLaw`**, the codec law's version, for what the rendering cannot see.
  Any compiler change that can alter, for the same schema and the same
  values, the encoded bytes, the inputs accepted, the reads rejected, the
  defaults materialized, or a numeric conversion bumps it. The invariant:
  **no generated byte and no read decision may change for the same schema and
  input without the protocol id changing.** Generated files carry the id
  alone, so a bump costs no churn in a consumer's tree. The gate that proves
  the invariant across releases is the previous-release differential below
  (#463).

**The previous-release differential** (`make release-differential`,
`tools/releasediff`, #463). The newest v tag's compiler and the release
commit's, each built from its own tree, encode the same instances, and a
unit whose protocol id is equal under both must produce the same WIRE bytes.
Generated source is not compared; it changes in every release by design.
The packet wire is encoded by the C++ reference: each packet driver the
Makefile builds (`test/main.cpp`, `test/ludicrous_main.cpp`,
`test/bench/main.cpp`) is compiled from one source against each side's
generated C++ and writes every pin it holds. The table forms are encoded by
the Go engine each compiler carries, `schema pack` over every instance of the
conformance manifest that carries text, in the variable and message forms. A
differing byte refuses, naming the unit, the instance and the first
differing byte, and so does a driver that passes its own checks on one side
only. A unit whose id moved is listed and not compared, and so is a unit
either compiler refuses, a driver that does not build on both sides, and an
instance one side refuses to encode. Its negative control,
`release-differential-negative-control`, moves every union arm's tag by one
in the C++ packet writer, and writes a true bool as 2 in the Go engine's
variable form, each under an unchanged protocol id, and each must go red on
its own wire alone; its guard leg runs one compiler against itself and must
pass having compared both wires.

`make release` runs it before anything else and tags nothing on a
difference, held by `release-refuses-on-differential` and its negative
control; certify.yml runs it nightly. The table forms are compared from 3.0.0
on; before 3.0.0 the previous release cannot read most table units, so they
are listed, not compared, and the gate's report says so. Against v2.5.0 it is
green: 44 packet encodings over the three drivers and the 5 variable-form
encodings of `tables/blobs`, the one table unit v2.5.0 reads, are the same
bytes.

**Variant order is the wire, and the names carry it.** An enum value rides as
its declaration ordinal, a flags variant as its bit position, a union arm as
its tag, so a reorder changes what every stored ordinal, every set bit and
every tag means while the shape stays put. Each declaration's variant or arm
names therefore enter the projection in declaration order, which is the only
way a reorder can be seen. A union's payload types carry its arm order only
while the arms differ in type: two arms of the SAME payload type reorder with
every projected type unmoved, and the names are the whole of the difference.
The consequence is that a *rename* moves the id too — order is spelled in
names and nothing else — and under the redeploy rule below that is free.

**Same or refuse.** Two peers holding the same protocol id interoperate; two
holding different ids refuse each other instead of misreading each other.
Whether the id travels on the wire, in a connect token, in a `const` field,
or out of band, is the application's choice. There is no negotiation and no
fallback, and everything downstream of the connection is simpler for it.

**What the same-or-refuse rule costs, and who pays.** The projection is the
CLOSURE over the unit's `type` declarations, plus every `flags` declaration
(SPEC.md §3.1). So any `type` edit moves the id, an unused helper type moves
it, since every `type` is a root because nothing in the language says which
types go on a wire, and so does any edit to an `enum` or `union` a `type`
reaches, or to any `flags` declaration at all. **What does NOT move it is a
declaration only tables reach.** Adding an item kind, a quest or an
achievement to a content enum no packet carries is a table edit, and it costs
no redeploy. That is the one concession, and it is aimed at the game that
takes the README at its word and keeps packets, saves, config and assets in
one unit. The price of every id move that remains is a coordinated redeploy of
both ends. This project's own games redeploy both sides of every connection
together, always. Cross-platform studios with certification lag ship both
store builds dark behind a gate and flip the server when both have cleared. A
studio that cannot force-update its clients is outside this model, and should
know it before choosing the packet wire for anything long-lived.

**`flags` is held in the projection deliberately, and it is the exception to
the closure.** A mask is the table wire's one positional vocabulary, so an
insert, a reorder or a rename in place is the silent class's second member and
no read report can see it. The protocol id is the only frame that refuses two
peers holding different bit assignments while they exchange table data over
one connection. Content never rides in a flags declaration, because
sixty-four bits is the ceiling and the law is append at the end, so holding it
in costs nothing the closure was meant to buy.

**Table bodies never enter the projection.** No edit inside a `table` body
can move the protocol id. That independence is held by test, and it is the
reason the two wires can have opposite stories without a third id to
reconcile them.

## The table wire and identity by name

On the table wire a field is `id reference, kind, payload`; a node, one
table's worth of data, is a record of `type id reference, length, body` inside
the node table. A REFERENCE names a slot of the id table the wire carries once
(the layout section below), and the **id** in that slot is the hash of the
declared name. That one decision produces the whole evolution story:

- **Add a field anywhere.** A new reader meets an old file without the field
  and reads the declared default.
- **Remove a field.** The old file's field is unknown to the new reader, which
  skips the payload by its kind, counts one `unknown`, and continues. Nothing
  else moves. That skip is what the rule exists for (a new reader of old
  data), and what the message form and retain-unknown stand on; an old reader
  skipping a field added after it is incidental and not promised (R17).
- **Reorder freely.** Position carries nothing.
- **Rename with `was`.** `speed float32 | was = "velocity"` keeps the wire id
  `hash("velocity")` forever; the source name is for people. **`was` names the
  field's first wire name, forever.** A second rename keeps the same `was`; it
  is never re-pointed at an intermediate name, and a committed baseline
  refuses one that is — the intermediate spelling hashes an id no byte was
  ever written under. `was` keeps the wire id and not the TEXT key, which is
  the field's own name, so the edit that adds a `was` also draws a one-line
  hint to pair `json = "velocity"` when the field has no key of its own.
- **A rename without `was` is the edit to fear, and the compiler cannot see
  it.** The compiler retains nothing between builds; to it a bare rename is a
  removal and an addition, both of which pass. Every value stored under the
  old name reads as the default from then on, counted `unknown`, and nothing
  reports that the two names were one field. A committed baseline is the one
  place the shape of a rename is visible — a removal and an addition in one
  table in one edit — and it warns on that pair, naming both and the `was`
  and `json =` that declare it. Two independent edits in one commit are
  legitimate, so it is a warning and never a refusal.
- **Collisions are refused at compile time.** Two names in one vocabulary
  whose hashes coincide, or a `was` colliding with a live name, are a compile
  error naming both, and the refusal fires when the *new* name is added,
  before it has shipped, so a collision costs a naming wart and never a
  stored value.

**Every vocabulary, the same rule.** Enum variants and union arms are
identified by name hash exactly as fields are; a table's name is the node's
type id. Ids are 64 bits, `fnv1a64(name)`, in every vocabulary, one rule with
no fold and no rebound. A 64-bit id gives a million-variant vocabulary an expected
0.00000003 collisions over its life. The wire does not pay eight bytes per
field for it; the layout is in the wire form section below.

**Flags are the one positional vocabulary.** A mask rides raw, so a variant's
identity is its bit. The rule for flags is *append at the end*; insert,
reorder and rename-in-place are the silent class and the baseline refuses
them. Removing a variant frees no bit: retire the name, keep the position.
The newer reader reads old data, and never the other way (R17, 2026-11-22): a
mask carrying a bit at or above the reader's own width W refuses the load
`out_of_range`, which only new data meeting an old reader can produce.

**Defaults are part of the wire contract.** A field equal to its declared
default is elided from the wire, and an absent field reads as the default. So
a changed default changes what every stored file *means* without touching a
byte, and `was` does not cover it: `was` preserves an identity, not a value.
Change a default the way you would change data, by rewriting the files you
hold, or add a new field and leave the old one alone. Tuning values that move
weekly belong in configuration the studio holds, where rewriting is a
pipeline step; player saves hold state, which has no weekly default.

## The three frames

Three mechanisms judge an edit, and each sees what the others cannot:

- **The read report** says what a *reader* can tell happened: on a read that
  returns, the evolution counters `unknown` and `widened`; on a refusal, the
  verdict "refused", with its reason as per-language diagnostic detail that is
  never compared (SPEC-TABLES.md §4, §6.5). Every read is strict: damage, a kind
  mismatch, a value out of range and a count or length past its bound each
  refuse the whole load. A
  caller that opts into retain-unknown reads two more on the same struct
  (SPEC-TABLES.md §6.6), and they report on retention rather than on the read.
- **The baseline** says what the *compiler* refuses to let you do to data
  already written: the edits the wire cannot report, caught before they ship.
- **The build version** says whether a cooked or blocked file this build
  wrote is still this build's.

One table reconciles them. It is the single statement of what an edit does;
SPEC-TABLES.md §4, §18.2 and §20.4 derive from it by citation, and #446 gives
it a golden — one fixture per row, each edit run through all three frames with
the verdicts pinned (`TestEvolutionTableFrames`), so that it can go red. Every
cell was run against the tool; the rows that name an issue describe the
committed rule and say what the repository does today.

| the edit | the read report | the baseline | the build version |
|---|---|---|---|
| a field added, removed or reordered | `unknown` on the side that lacks it | passes; a removal AND an addition in one table in one edit is the bare-rename row below | moves (the record's layout moved) |
| a field renamed under `was` | nothing | passes; the edit that adds the `was` hints the `json =` pairing | **nothing**: keyed by wire id, not source name |
| a field renamed a second time, the new `was` naming the INTERMEDIATE spelling instead of the first | `unknown` on every old file; the new id was never written to | **refuses** | moves |
| a field renamed bare | `unknown` on every old file; the new field reads its default | warns: a removal and an addition in one table in one edit is the shape of a rename | moves |
| a field of a `type` that a table reaches, renamed under `was` | nothing: the field id is the old name's hash (SPEC-TABLES.md §5) | passes; the edit that adds the `was` hints the `json =` pairing | **nothing**, and the protocol id does not move either |
| a field of a `type` that a table reaches, renamed bare | `unknown` on every old file, and the field reads its default | warns: a removal and an addition in one body in one edit is the shape of a rename | moves, and so does the protocol id |
| an enum variant or a union arm renamed under `was` | nothing: the id is the old name's hash (SPEC-TABLES.md §5) | passes, and the file records the alias beside the id | **nothing**, and the protocol id does not move either |
| an enum variant or a union arm renamed bare | `unknown` on every old file: the value or the union reads `None` | warns that the old name was removed | moves |
| a variant or an arm renamed a second time, the new `was` naming the intermediate spelling | `unknown` on every old file, and the new id was never written to | **refuses** | moves |
| a scalar's default changed | **silent**: the same bytes mean something else | **refuses** | moves (a meaning fact) |
| a string, bytes or flags default changed | **silent**: an absent field reads as the new default | **refuses**, as a scalar's default change does (SPEC-TABLES.md §18.2) | moves (a meaning fact) |
| a bound raised or lowered, a capacity or array bound grown | refuses `count_over_bound` or `length_over_bound` where a stored value exceeds it | passes; warns on a shrink | moves |
| a range tightened | refuses `out_of_range` where a stored value is past it | warns | moves |
| a field's kind changed (`T`→`*T`, `string`→`bytes`, `int64`→`int32`) | refuses `kind_mismatch` | **refuses** | moves |
| a field's kind WIDENED (`int32`→`int64`, `uint8`→`uint32`, `bits(8)`→`bits(9)`, `float32`→`float64`) | `widened`, and the value decodes exactly (SPEC-TABLES.md §4) | **passes**: a widening, and the new reader reads every old value exactly; an OLD build given the new file stops on it, `kind_mismatch` by name, which is lawful and never promised to work (R17; SPEC-TABLES.md §4 THE ONE WIDENING RULE, §18.2) | moves |
| `T`→`?T` | nothing: non-default content shares bytes, and a present field at its defaults reads (SPEC-TABLES.md §4.1) | passes: a widening, with presence determined by the form (SPEC-TABLES.md §4 THE ONE WIDENING RULE, §18.2) | moves (the presence flag is storage) |
| `?T`→`T` | nothing on the variable form: one framing (the fixed form is SPEC-TABLES.md §3.4's) | **refuses**, naming the field: a narrowing, and once a field is optional it stays optional (R16; SPEC-TABLES.md §4 THE ONE WIDENING RULE, §18.2) | moves (the presence flag is storage) |
| an enum variant added or removed | `unknown` where a stored name is gone | passes; warns on a removal | moves, and the protocol id with it where a `type` reaches the enum |
| an enum variant reordered | nothing | passes | moves, and the protocol id with it where a `type` reaches the enum |
| an enum variant renamed | the old name reads `None`, counted | warns | moves, and the protocol id with it where a `type` reaches the enum: order is spelled in names |
| a `fixed` field's `F` moved | **silent**: the raw integer reads at the new scale | **refuses** | moves |
| a field's referent replaced by one that cannot stand in (a nested table swapped for a same-shaped twin) | **silent** | **refuses** | moves |
| a field or a union arm changed between an enum and its raw integer | refuses `kind_mismatch`: an enum has a kind of its own | **refuses** | moves |
| a union arm's declared type changed | refuses `kind_mismatch` where the kind moved, `wire_damaged` where the length no longer frames it | **refuses** | moves |
| a flags variant inserted or removed | silent | refuses | moves, and so does the protocol id |
| a flags variant reordered or renamed in place | **silent** | **refuses** | moves: the cook projection digests each variant's bit position, and the protocol id moves too |
| a union arm reordered or renamed | `unknown` for an arm this reader lacks; a reorder is silent and safe | warns on a vanished name | moves, and the protocol id with it where a `type` reaches the union: the arm names are what a same-typed reorder moves |
| a keyed array made positional | refuses `kind_mismatch` | refuses; and in a TABLE body and in a UNION ARM the positional spelling is refused by name, on the bound's provenance, so `[E.Max]T`, `[E.Count]T` and `[N]T` under a `const N` that folds from either are all refused there (SPEC-TABLES.md §2.4, §11) | moves |
| a keyed array's key enum swapped for another | `unknown`, one per slot; the kind stays | refuses | moves |
| a map's KEY kind changed, or its KEY bound tightened (SPEC-TABLES.md §2.8) | a changed kind refuses `kind_mismatch`. A tightened bound refuses `length_over_bound` on a key that no longer fits | **refuses** a changed kind, warns on a tightened bound | moves |
| an array changed between `[]T` and `[..N]T` (SPEC-TABLES.md §2.9) | nothing where the count fits the new bound, refuses `count_over_bound` past it: the two are the same bytes | warns on the direction that ADDS a bound, as any capacity shrunk; passes on the one that removes it | moves: the storage is a reference and a count on one side and the maximum inline on the other |
| an unbounded array's ELEMENT retyped, or moved to or from `[]*T` (SPEC-TABLES.md §2.9) | refuses `kind_mismatch` | **refuses**, as any element kind changed | moves |
| a guard added or removed | nothing | passes | nothing |
| a `json =` key changed | nothing on the wire | passes | nothing |
| a `///` doc comment or a tag added, changed or removed (SPEC.md §4.1, §4.2) | nothing: neither is a fact a codec reads | passes; neither enters a baseline row | **nothing**, and the protocol id does not move either, so annotating a shipped schema is a free edit |
| `\| required` added to a shipped table field | a reader refuses the record with `missing_required` (the field is named) | **refuses** (the baseline's `required` token; a NEW `\| required` field on a shipped table is refused too) | **nothing**: no cooked or blocked byte moves, and the protocol id does not move either: it hashes the `type` wire, which a table field never reaches (SPEC-TABLES.md §2.3) |
| `\| required` removed from a table field | nothing — the writer starts eliding at the default again | passes | **nothing**, and the protocol id does not move either |
| a table renamed bare | nothing when it is held by value (a declaration name is not on the wire); every pointer to it reads null and counts `unknown` when it is a pointer target | warns | moves |
| a table renamed under `was` | nothing: the node type id is the old name's hash (SPEC-TABLES.md §5) | passes, and the file records the declared name beside the wire name | **nothing**, and the protocol id does not move either |
| a retired name re-added with a new meaning | **silent** | **refuses**: the retired-names ledger and `schema.lock` record retired field, table and enum-value names and refuse reusing one in the same scope with a new type or meaning; re-adding it with the same meaning is allowed only when `--update --reason` acknowledges the resurrection in `tables.baseline` (#441) | moves |
| a language added to the build | nothing | nothing | nothing |

Enum, flags and union declarations are shared by both wires, which is why some
rows move the protocol id as well. An enum or a union does so only where a
`type` reaches it, and a `flags` declaration always does: see the packet wire
section.

## The read report

**There is one read, and it is strict** (the maintainer, 2026-11-03: "Cut the tolerant
wire. It's too much work. It was a mistake to try to do it." and "It's best to
consistently refuse. Too much undefined behavior per-language by trying to be
tolerant."). A load returns the whole value or refuses the whole load. The verdict is
the cross-language contract; the reason is per-language diagnostic detail,
never compared, and the RECOMMENDED names are (SPEC-TABLES.md §6.5):
`wire_damaged` for damage on the binary wire,
`malformed` for a text that is not this dialect's JSON, `kind_mismatch`,
`out_of_range`, `count_over_bound`, `length_over_bound`, `missing_required`,
`non_finite_float`, `blob_shared`, `integrity_mismatch`, a form refusal, and
the fixed form's layout refusals. Nothing is clamped, nothing is kept in part,
and nothing is read past damage.

A load that returns reports EVOLUTION, and only evolution. `unknown` is the
ordinary sound of a newer writer and fires on every forward cross-version load
by design. `widened` names NO LOSS: an integer kind read into a wider one of
the same signedness, or an `f32` into an `f64`, decodes exactly, and the count
says the bytes were not the shape this reader declares rather than that
anything was dropped. It fires on the NEW build reading the OLD file, and never
the other way, which is the whole shape of the pattern below. A game alarms on
a refusal and logs the counters.

**`<Name>ReadStrict`** answers the root or the reason in one call, and every
plain name — `<Name>Load`, `<Name>LoadBuilder`, `<Name>FromJson`,
`<Name>FixedLoad`, `<Name>LoadMessages`, `<Name>LoadText` and the retaining
loads — refuses exactly what it refuses and leaves THIS read's report in the
one the caller passes, so `report.Err()` is the typed reason on a refusal and
nil on a read that returned. There is no tolerant twin under any name.

**A fixed table's file can be refused before any counter exists**, and the
refusal says what the reader knows. `layout_unsupported` is a layout the
reader's lineage holds and has retired: upgrade the client. `layout_unknown` is
a layout hash the lineage does not hold, reported with the file's hash and
nothing else: it may be a newer writer's, an older layout nobody locked, or a
damaged header, and it does not say which. Every leg answers `layout_unknown` for it; `layout_newer` is retired, because
nothing on the wire or in the lock proves a layout newer (SPEC-TABLES.md
§21.3). A refused load moves no counter. The error preserves the fixed
refusal's own reason name (`layout_unknown`, `count_over_bound`, and the other
section 3.4 reasons). Only a refusal of a form byte the call does not carry answers
`unknown_form`; `TableReport.Err()` follows that rule (SPEC-TABLES.md section 6.5).

**Two more counters ride on the same struct and stay zero unless a caller asks
for them**: `retained` and `retain_lost`, the retain-unknown pair
(SPEC-TABLES.md §6.6). They report on RETENTION and not on the read. A
retained field still counts `unknown`, because `unknown` says what a reader
could not name and that stays true, so no existing counter changes meaning and
no existing caller sees a number move.

**The never-clobber rule, and the opt-in that lifts it.** Unknown fields are
dropped on rewrite BY DEFAULT: everything in schema has a schema, and a tool
built from an older schema that rewrites a newer file drops what it does not
know and counts it. That is a SHARP EDGE, not a promise: nothing promises that
an older build reads a newer file (R17), and one that does may drop what it
cannot name or refuse the file by name. A studio that runs old builds against
new files anyway (a rollback, a staged rollout) takes the edge on itself, and
the never-clobber rule is the guard it writes if it does: **a save cycle or a
rewriting tool never overwrites a newer program's file without retention.**
Write beside the file, retain, or refuse the rewrite; retain-unknown stays the
opt-in. The read
counters (`unknown` among them) are per-language diagnostics a caller may
consult to decide; they are not compared across languages and no rule depends
on their exact value.

**RETAIN-UNKNOWN is the opt-in that answers the case the rule exists for**
(SPEC-TABLES.md §6.6).
A caller that hands `LoadRetain` bounded side storage it declares and owns,
a buffer for the records and a list for their ids,
keeps every unknown FIELD's bytes, and `SaveRetain` writes them back into the
body they came from. Retention covers the `unknown` class and nothing else, and
its guarantee is the OUTPUT: **an older program that loads with retention and
saves writes a newer program's fields back unchanged, byte for byte, in every
language.** That is what conformance holds and precisely what retention buys;
`retained` and `retain_lost` are diagnostics beside it. A refused load has nothing to
rewrite, and a load that returned changed no value.
**`widened` names no loss**, on either side of the opt-in: a widened field decoded exactly, so a rewrite loses nothing, and the
counter is there to say the file's bytes will change shape rather than that
its values did (SPEC-TABLES.md §4).
The condition is read after the SAVE and not only after the load, because a
retained record can also fail to be placed. The default is unchanged, every
existing caller keeps the behavior it has, and a caller that treats
`retain_lost` as fatal and refuses its own rewrite is back at the rule above
with no code path of its own.

## The baseline

`tables.baseline`, in the unit's directory, is a committed projection of the
table closure, everything the unit's tables reach by value: every wire fact
of every field, evaluated, keyed by wire id. `schema check` (and so
`generate`) diffs the current schema against it and **refuses any edit that
would make data already written unreadable or quietly change what it means**:
the silent class above, plus kind changes, keyed-array respellings and
referent drops, and a second `was` aimed at a field's intermediate spelling.
It warns on shrinks, tightened ranges, removals, declaration renames and the
removal-and-addition pair a bare rename leaves, hints the `json =` pairing at
the edit that adds a `was`, and passes in silence on everything the wire
reports. `schema tables-baseline` prints the projection, and with `--update`
rewrites the file.

**Commit one.** The baseline is opt-in, no file, no check, and every
"refuses" in the table above holds only for a unit that has one. A unit whose
data leaves the building commits its baseline the day the first such build
ships, because **the first baseline covers only what comes after it**: data
written before that day was written against a shape nobody recorded. `schema
check` says so: a unit that declares a table and holds no baseline draws one
line on stderr naming the command that commits one, with the exit code
untouched, and committing one silences it.

**Moving it is explicit and reasoned.** A refused edit that is nonetheless
intended is accepted with `--update --reason "..."`, which rewrites the file
and appends a dated entry to its history section naming every edit, old value
to new. `--update` without a reason is refused. The history survives every
later `--update` verbatim. A plain removal writes "no compatibility-affecting
edits" in the history, because the wire absorbs it, and leaves a `## retired`
ledger entry beside it: the retired section records the name, id, vocabulary
and date, `--update` appends to it and never drops it, and a re-added field,
table or enum-value name or id is refused by name until `--update --reason`
acknowledges the resurrection with the same meaning (#441). In `schema.lock`,
deprecation and table retirement are one-way: keeping a `| deprecated` field in
place at its locked slot with its locked type and meaning is allowed, and
re-adding a retired field, table or enum-value name in the same scope with a
new type or meaning (or un-retiring a retired `fixed table`) is refused by
name.

**Merging two branches of one schema.** Merge the `.schema` text; keep either
parent's baseline; run the check, whose refusals name every semantic
divergence the textual merge introduced; then `--update --reason "merge"` and
read the entry. The history sections are unioned by hand.

**Its own version.** The baseline's rendering carries a version on its first
line. Any new judged token bumps it, which makes every committed baseline
stale at once, deliberately and visibly; `--update` repairs a file it cannot
read, salvaging the history. The window during which that repair runs is the
one window the check is off, marked in the history as "could not be diffed";
review the schema diff of that commit by hand.

**Before 3.0.0's evolution claims:** the retired-names ledger (#441) is in
the baseline, and the reuse of a retired name or id now refuses.

## The build version

**Any divergence in the bytes a cook would produce is a new build version.**
The id is the low 64 bits of SHA-256 over the unit's *cook projection*, which
digests three groups of facts: the protocol id (the type wire's shape), the
layout of every record in the table closure (sizes, offsets, kinds, wire ids,
array classes and bounds, strides), and the meaning a wire load puts in those
slots (defaults, effective ranges, enum and union vocabularies, and each
flags variant's bit position). It is compiler-settled:
tooling cooks before any game binary exists, so the id must be knowable from
the schema alone. `schema build-version --facts` prints it with the facts it
was taken over.

**What moves it:** anything that moves the protocol id; a record added,
removed or renamed bare; any offset, size, alignment, kind or wire-id move;
any change to which declaration a field names; a declared maximum raised or
lowered; a default, range or vocabulary edit; a variant inserted into a keyed
enum (a keyed enum is a layout fact: its `Max` sizes every array keyed by it,
so a content edit re-cooks every asset of the unit); a `ProjectionVersion`,
`WireLaw` or cook-form bump.

**What does not:** comments, layout, declaration order across records; a
`was` rename, because a rename must not invalidate every cooked file in
existence and the layout is keyed by wire id to make that true; a guard; a
`json` key; anything only the baseline judges; adding a target language.
**Byte order is not an input in effect:** the projection carries a byte-order
line that is `little` for every target, so one id serves every target of a
game; #432 makes the cache key say so.

**Its two jobs.** It *addresses* a cooked artifact, the studio's cook cache
is indexed by it, and it *refuses* one: `Open` checks it out of the header.
There is no second version id anywhere in the cooked or blocked forms; a
form's identity is its magic.

**The release policy.** The build version's *form*, its projection rendering
and the cook form it names, can move only by a deliberate version bump in
the compiler, and such a bump invalidates every cooked asset in every cache
at once. So: no patch release moves the build version's form; a minor release
may bump it only together with a wire change, announced first in the release
notes, exactly as the protocol id's rule reads; a major may. A schema edit
moving the id is the user's own act and is priced by the cook cost model
below. `make release` holds the first rule: `tools/releasetag` reads
`BuildVersionForm` out of `ir/buildversion.go` at the newest v tag and at the
commit, and refuses a patch release whose form differs, by name
(`TestReleaseFormGate`, with `release-form-gate-negative-control` beside it).
The minor's condition, with the wire and announced, is the release's review.

**Earlier form-5 amendment, superseded by the pending form-6 amendment below.**
The earlier planned-major note read: "3.0.0 moves the form to 5, as a major may."
Its historical release-note wording was: "the
build version's form is 5: it now covers an array's element kind; cooked files
from earlier builds are refused, as any build-version change is". Form 5 puts
an unbounded array's element kind on its line in the cook projection
(SPEC-TABLES.md §20.2), because without it `[]int32` and `[]float32` shared
a build version, and a cooked list of one read as the other with no refusal.
Every unit's build version moves with the form. This paragraph records the
form-5 rationale; it does not assign a release tag or override the prospective
form-6 policy below.

## The same-build forms: cook and block

A **cook** is a table's data laid out as the target build's in-memory
records, in the target's byte order, so that loading is a header match and a
pointer. The fix-up for byte order happens where the target is known,
offline, once, on the writing side, and never on the reading side, which is
what makes `Open` a match and a point rather than a pass over the region. **A
cooked artifact is content-addressed by a triple: the hash of its source wire
file, the unit's build version, and the target byte order** (#432). Tooling
produces a cook under that triple; the cache is indexed by it; the game does a
lookup. `Open` on a hit refuses only a corrupt, truncated or wrong-version
file, by returning null, and the caller falls back to a wire load, the path
that carries every version. **Meter that fallback rate.** A cache that evicted
last week's build version turns a rollback into a fleet-wide slow load with
no error anywhere, nothing in the runtime meters it, and the metric is the
only witness.

**The cook cost model: a new build version is a new cook.** Nothing finer
than the unit is keyed, because a finer key buys a smaller re-cook and pays
for it with a second id. A weekly-tuned live game shipping full cooks to
players pays real bandwidth for that; the answers are binary diffing at the
patcher, which is its layer, and tunables in studio-held configuration rather
than in cooked assets.

**The dev loop runs on the wire.** Cook and block are ship-load accelerators;
if load time does not demand one, the game loads the table from the wire,
which hot-reloads across any edit and reports what changed. No "ignore build
version in development" flag exists, because the path such a flag would open
already exists and carries evolution.

A **block** is a fixed table's rows at a compiler-computed stride, for data
one language writes and another reads at frame rate. It is same-build in the
strictest sense: a prologue of magic, build version, byte order and the row
facts, and `BlockOpen` either matches every one or refuses. Its evolution
story is that it has none: any layout edit moves the build version, any ABI
drift is a build error on both generated sides before it is anything else.

## The kind space and the wire form

Every field on the table wire carries a kind byte from a closed set: bool,
the integers by width and sign, the floats, string, table, array,
union, keyed array, pointer index, the 128-bit integers, the fixed-point
widths, a
kind of its own for enums so that an enum and its raw integer can never be
confused on the wire, and the payload-free kind a union arm
takes. **A kind is spent only to close a silent
edit**; blocks spend none. Three numbers outside the set are HELD BY NAME and
never written. `31` was the escape a later major would have ridden for an
older reader to skip; the newer reader reads old data and never the other way
(R17), so it is gone. `33` is RETIRED: wide text is not part of schema, and text is
UTF-8 `string` (SPEC.md §4.12), so the number that once named it is never
reused. `34` is RESERVED for `float16` (SPEC.md §4.10), so the construct a
later major adds has its number written down before it is built. A reader of
this major meets any of the three only as damage.

**A reader that does not know a kind cannot skip it.** That is the nature of
a closed set, and it is why a new kind is a wire change: a later major's
reader reads it, and a reader of this major refuses it (R17). **The file's
first byte is the wire form's version**, so a reader can say "newer form"
rather than "malformed" when it meets one (#435). It is not an
envelope: no identity, no magic and no content hash ride on the table wire,
and a file that needs to say what it is puts a field on its root table,
`format uint32 = 3`, which a foreign file defaults, and that default is the
provenance signal.

**The layout.** After the form byte comes the body, every id a reference and
every width variable: a field is `ref, kind, payload`, and the field list ends
with a zero ref. References are 1-based, unsigned LEB128, canonical (a
non-minimal encoding is malformed); lengths, counts, node indexes and node
counts are the same varint, 64-bit in capability and one byte for the small
values they nearly always are. An enum value, a union's arm id, a keyed
array's slot keys and a node's type id are all references. A union arm's
header is a field header, so an arm carries its own kind byte and a retyped
arm is reported like a retyped field. The file ends with the id table: the
distinct 64-bit ids the body used, in first-use order, then the count as a
fixed u64, so that a one-pass writer never patches and a reader, which holds
the whole buffer anyway, reads the count from the end, resolves the table
once against its own descriptors, and dispatches every field through an array
index. There is no mode: no implicit table, no width byte, no magic, no build
version in the header. The measurements that chose this layout are on #435,
and SPEC-TABLES.md §3 is the encoding.

## The message form: a batch of bitpacked bodies under one announced vocabulary

A table file carries its own id table, and that is the right trade for the
shape the wire was designed against: a config bin or a save naming forty
distinct ids across ten thousand fields pays eight bytes an id once and spends
one byte a field header for the rest of the file. A four-field message between
a game and a backend is the opposite shape, and it pays the trade in full with
nothing to amortize it against. Measured on #523, three ordinary backend
messages ran 106, 273 and 104 bytes against proto3's 49, 189 and 40, and the
id table alone was 48 of the first and 56 of the third.

**The message form is form byte `2`, and it does two things.** It moves the id
table off the message and onto the connection, announced once. And it BITPACKS
what is left, so a body is a bit stream of references at the width the
vocabulary needs and values at the widths their declarations state, with no
kind byte, no length and no alignment inside a body or between bodies.
SPEC-TABLES.md §3.3 is the encoding.

**The design statement is the owner's.** The message form is the table wire
optimized for BANDWIDTH, versioned by name like every table, as close to the
PACKET wire as tolerance allows. The residual over the packet wire is the price
of evolution: a reference per field so a reader can name it or step over it,
and a terminator per body. On a sparse message elision puts the form UNDER the
packet wire, because the packet wire is positional and pays for every field
whether or not it holds anything.

**The scope is the ANNOUNCEMENT, not the transport.** What the form needs is
that the announcement arrive ONCE, RELIABLY, BEFORE THE FIRST BODY, which a
connect handshake gives it or a reliable channel does, and that it never arrive
again for the life of the connection. The BODIES then ride ANY channel, reliable or not, ordered or not,
one self-delimiting batch per datagram on an unreliable one. A body from a peer
that never announced is refused by name. A second announcement RETURNS A
REFUSAL, closing the connection being the application's act and not this
library's, and a refused announcement sets no vocabulary at all, so every body
after it is refused for want of one. A stateless request-response transport stays out of scope by name, because
an announcement would ride every request and cost more than the id table it
replaced, and the variable form rides there. yojimbo's connect handshake is the
carrier the form was shaped against (yojimbo#344): reliable by retry, ahead of
every channel, and needing no knowledge of what it carries.

**The primitive is a BATCH.** The owner's ruling: *"Make sure that the primitive
is that we are sending a number of messages, not a single message. eg. data
oriented principles."* `SaveMessages` takes an array of bodies of one root and
writes one buffer, `LoadMessages` reads one buffer into the caller's storage,
and a single message is the batch of one. On the wire that is one form byte, one
count, and the bodies as one continuous bit stream with no per-message
alignment, each ending at its own zero reference and the batch adding none of
its own. There is no singular verb. The batch is stated as the unit so that
three later passes have somewhere to stand, none of them in this version: a
value repeated across a batch written once, a delta between consecutive bodies
of one table, and a batch-level dictionary the bodies index.

**The vocabulary is the UNIT's whole closure, announced once and never again.**
A peer sends an announcement before its first body: an ordinary form-`1` file
whose two required fields are the build version under a reserved id and the
VOCABULARY under a second, and whose vocabulary is every entry the peer's unit
closure can put on this wire, in a compiler-settled order. **An entry is a
TRIPLE, an id, a wire kind and a SHAPE**, the shape being the width and range
facts a reader needs to skip a field it cannot name and to decode one whose
declaration has moved. That is what pays for there being no kind byte and no
length on the wire, and it is what keeps every row of the evolution table above
standing: a range, a capacity and an array bound are WIDTH facts under
bitpacking, and a receiver that meets a width it did not expect reads the
sender's, reconstructs the value from the sender's own base, and holds it to its own
bound, refusing `out_of_range` past it, rather than losing the field.

**Three properties follow from announcing the unit rather than the message.**
The vocabulary is a pure function of the build version, so two peers at one
build derive one vocabulary and the key is literally a key. The whole
announcement is therefore a compile-time constant of the unit, and the writer's
slot numbers are compile-time constants baked into the generated field headers,
so there is no runtime lookup on the send path. And the receiver resolves once,
at the announcement, and dispatches every body after it through one array index.
The price is that a unit pays for its whole vocabulary rather than the part a
connection uses, and for a tail that carries the node-table id, the blob type
ids and every table's name id whether the unit has a pointer or not, so that a
slot number never drifts under an edit that has nothing to do with it: a unit of
500 entries announces about 5 KB once.

**The build version KEYS the vocabulary and does not gate the connection.**
Promise 8 stands exactly as written: peers connect on the protocol id and may
differ in build version, and a receiver never refuses a body because the
announced build version is not its own. What the key buys is that a build's
vocabulary is derivable from that build alone, that a refusal can name the build
version it could not resolve, and that a vocabulary is traceable to one
compilation of one unit in a log.

**Form byte `2` keeps its number, and the byte-framed body it carried is
replaced rather than versioned around.** That body landed in the tree and was
never released: no tagged version carries it, no port ever grew a message verb,
and the only readers that ever existed are the reference and the tool in the
same repository. A form byte with no reader outside the tree that defines it is
a number and not a wire. Taking `3` would have left `2` as a form no writer
writes, which every reader in nine languages would carry forever or refuse by
name and explain in every page. The form byte is exactly what made that safe: a
reader meets a byte it does not know, refuses by name, and never reports damage.

**The cost rule is this form's own, and it is not the diagnostics law.** The
owner: *"It's OK if bit reading is slightly slower than a byte read (it probably
will be). We just need to get it less bytes than protobufs, and not be massively
slower."* So the form is accepted on fewer bytes than proto3, on the three
measured messages and on the general shape, and on read and write within A
FACTOR OF TWO of the byte body over the same values, measured later at a named
sitting and recorded on the page. **Above two on either path the bitpacked body
REOPENS**, because the byte body is a wire that works and doubling the CPU to
save a third of the bytes is not a trade that has been made. #546's law
prices something different: a DIAGNOSTIC must cost nothing on the read or write
path, because it buys the reader information and never buys the wire a byte. A
wire is allowed to spend CPU to buy bandwidth. The two coexist and neither is an
exception to the other.

**What the arithmetic says.** Bytes, hand-sized from each wire's own model over
the same instances, with the packet wire in the table so the residual is a
number:

  | instance | packet wire | variable form | byte body | bitpacked body | proto3 |
  |---|---:|---:|---:|---:|---:|
  | `LoginRequest`, full | 46 | 106 | 58 | 52 | 49 |
  | `MatchResult`, full | 115 | 273 | 225 | 148 | 189 |
  | `StorePurchase`, full | 36 | 104 | 48 | 43 | 40 |
  | `LoginRequest`, defaults | 14 | 10 | 2 | 3 | 0 |
  | `MatchResult`, defaults | 115 | 43 | 27 | 11 | 40 |
  | `StorePurchase`, defaults | 15 | 10 | 2 | 3 | 2 |
  | the three full, one batch under an envelope | 196 | 550 | 350 | 244 | 285 |

The batch row is three envelopes in every column, one root holding a union of
the three messages, because a batch is of one root. Against the byte body it
is 10%, 34% and 10% off, and 59% off `MatchResult` at
its defaults. Against proto3 the batch is 14% under and `MatchResult` is 22%
under, and the two blob-shaped messages are three bytes OVER each, which the
page states rather than averages away: `player_id`, `client_build` and
`price_minor` are declared BARE, so this wire writes 64, 32 and 32 raw bits
where proto3 writes a varint whose value happens to be small. Declaring the
ranges those fields actually hold takes each to within a byte and costs nothing
new, and the batch closes the rest. Against the
packet wire the residual is 6, 33 and 7 bytes, and on `MatchResult` 30 of the 33
are ten rows of three references and a terminator, which is the price of naming
a field inside an array of tables.

**Damage discards the whole batch, as it discards the whole load on every
form** (SPEC-TABLES.md §4). A reference above the entry count, a length
running past the batch, and exhaustion each refuse the batch `wire_damaged`,
and nothing it decoded is a value to use. What does NOT stop is EVOLUTION: an unknown field is stepped over exactly, by the
width its announced shape gives it, and counted, which is the case that actually
happens between two builds.

**Nothing else moves, and the one thing that does is named above.** No kind is
spent, no payload of the variable form changes, no skip rule of the variable form
changes. The protocol id does not move, the build version does not move, the
baseline does not move, the text form does not move, the cook and the block do
not move, no EVOLUTION row of the table above moves, and neither does the
damage rule. A `flags` mask rides at its declared W bits here rather than
as a raw `uint64`, the packet wire's rule taken for the packet wire's reason,
and it moves no row, because both forms hold a mask to W: a load refuses a bit
at or above the reader's W `out_of_range` and a save refuses to write one
(SPEC-TABLES.md §4, A TABLE LOAD HOLDS A MASK TO ITS WIDTH). Sixty-four bits for a three-bit mask is the largest fixed overspend
a small message has, and a mask is the one payload whose file width comes from
its storage rather than from anything the schema declares. The read report keeps
its counters and their meanings. The packet wire is
untouched apart from one token reserved by name, `column`, which no line emits
and which holds the door for a later column layout (SPEC.md §4.11, schema#554).

**Retention crosses the forms in one direction, and refuses in the other.** A
body loads with retention exactly as a file does. A `SaveRetain` writing form `2`
refuses by name and returns `-1`, because a form-`2` writer names entries through
slots of a compiler-settled vocabulary and a retained id has neither a slot nor
an announced shape. It is a misuse refusal on §6.6's own precedent and never a
silent drop. A caller that must carry unknowns across a rewrite writes the file
form. A relay that must forward them forwards the sending peer's announcement
and its batch bytes verbatim, which loses nothing and costs nothing.

Two sharp edges come with it, and both are the same fact seen twice.

- **A batch is not readable on its own.** A capture without the connection's
  announcement cannot be decoded, and a form-`2` wire stored as a file is
  refused by name rather than read. proto3 makes the same trade, since a
  `.proto` is required out of band, and the build version is what makes this
  one nameable: a receiver says which build's vocabulary it lacks. `schema pack`
  and `schema unpack` write and read the VARIABLE form, and reach the message form
  only when asked: `pack --message` writes a batch and `--announce` writes the
  unit's announcement beside it, and `unpack --announce` reads a batch back
  against that announcement, because the vocabulary is the other half of the
  wire.
- **The announcement has to arrive first, and it has to arrive.** That is the
  form's whole requirement and it is a requirement on ONE message, not on the
  channel the bodies ride. Where nothing can carry it once and reliably, the
  answer is the variable form, which is self-contained, or the packet wire, which is
  positional and carries no identity at all.

## The text form

The text form is JSON keyed by *names*. It carries no version, no schema
reference and no envelope, and reads by the wire's own rules: absent
keys keep their defaults, unknown keys are skipped and counted, and a value
outside a range refuses `out_of_range`, so a text and a wire loaded from the
same data give the same answer. One consequence to plan for: **the text's identity is the
name, and `was` does not carry it.** A field renamed under `was` is safe on
the wire and breaks every hand-edited configuration file and editor that
spelled the old key, unless the rename is paired with `| json = "old"`, which
keeps the text key while the wire keeps its id.

## The compiler's own version

The compiler follows [semantic versioning](https://semver.org/), and the thing
being versioned needs saying precisely, because for a code generator two
different things can change: the compiler the user runs, and the wires their
schemas produce. Each has its own version, and they are not the same number.

**Major**: the user's world breaks. Existing `.schema` files stop compiling
or change meaning, the generated API breaks, or the wire's closed set gains a
kind. Expect a migration note. Nothing less than this earns a major.

**Minor**: additive features. New language features, new attributes, new
backends, better diagnostics, generated code that is faster or cleaner. New
syntax you have not used cannot affect you. A minor release may also carry a
wire change, *with* its protocol id bump, or a build-version form bump: the
bytes and the id move together, so deployed peers refuse newly built ones
rather than misread them, and the release notes state the bump first. Before
3.0.0 the table wire's goldens may move in a minor under this rule; that is
what pre-release means here.

**Patch**: bug fixes and documentation, and one promise, kept verbatim: **"no
PATCH release will break protocol id"**, nor the build version's form, nor a
byte under an unchanged id. Take any schema, rebuild it with a newer patch
release of the same minor, and its protocol id and its build version are the
same ids and its bytes are the same bytes. Patch releases are always safe to
take.

The pinned goldens in CI enforce this within a release: the conformance
corpus's golden wire bytes pin every construct's encoding, and `schema id`
and `schema build-version` over the corpus are pinned as exact values, so a
compiler change that moves any of them stops the build until it is argued
for and the release that carries it takes the number these rules assign.
Across releases, the previous-release differential above proves it.

**Recorded wire-affecting amendments.** The rules above are policy; this
records the instances, so the history of "a release moved bits" lives where
the compatibility rules do.

- **Pending announced minor, fixed-file identity v2; WireLaw 3.** Fixed-file
  definition identities now bind constraints to their wire field/arm paths and
  preserve full-width integer/fixed bounds and counted minima. Every fixed root
  receives the new digest prefix, including a root with no constraints. This
  changes fixed-file header and per-record hashes for unchanged schemas, so
  `WireLaw` moves from 2 to 3 under the existing rule. Every protocol id and
  derived build version moves, including packet-only consumers: coordinated
  peer redeployment and cook-cache invalidation are the deliberate cost. Packet
  payload encoding itself is unchanged by this amendment. `ProjectionVersion`
  remains 3. `BuildVersionForm` moves from 5 to 6: counted arrays now project
  `countmin=` separately from scalar element bounds. The old form 5 omission let
  distinct announced count minima share a build id; the new projection binds
  that shape fact for fields, nested records and general union arms. Frozen
  form 5 projection bytes/build ids remain historical evidence. Fixed file form
  remains 3.
  This must ship in an announced minor (or an already planned major), never a
  patch. This amendment does not assign or publish a release tag. The release
  operator must
  verify the then-current tags before choosing the release number.
  Lock rendering 9 preserves historical entries and adds the new own identity;
  validated legacy writer snapshots select their recorded digest scheme.
  Already-colliding historical writer files remain indistinguishable without
  trusted per-file provenance. Rebuilding both sides of a fixture with the new
  compiler is not cross-epoch proof: release evidence must also preserve old
  writer bytes, demonstrate new-reader acceptance of unambiguous retained keys,
  and old-reader refusal of new keys. Generated ids/fixed-wire pins and the
  previous-release differential are reviewed with this announcement; a green
  report that skips moved protocol ids alone does not establish backward reads.
- **2026-08-15, fixed-point rounding unified: half away from zero.** The
  generated fixed-point narrowing changed from the bare arithmetic shift
  (ties toward +infinity) to the one fixed-point rounding rule, ties away
  from zero. This moved the bytes generated code produced only on exact ties
  of negative raw values in that narrowing, and the protocol id did not move:
  the projection carried no codec law line at the time. It is the worked
  example of why that line exists — under the rule now in force it bumps
  `WireLaw` and moves every id, in a minor, announced first.
- **3.0.0, the build version's form is 5.** The cook projection carries an
  unbounded array's element kind (`elemkind=`, SPEC-TABLES.md §20.2), so a
  same-size element retype moves the build version as §4.1 says it does.
  Every unit's build version moves, and every cooked file from an earlier
  build is refused at `Open`. Released in a major, as the release policy
  above allows.

Both sides of every connection redeploy together, so an amendment that moves
bytes is priced by that rule and not by the fiction that deployed halves must
interoperate across the change.

**What is not covered.** The protocol id is not a version number; it is a
hash of your schema's wire shape and changes when your schema's wire changes,
independently of the compiler's version. Generated files do not record the
compiler version, deliberately: stamping it would put a diff in every
generated file in every downstream repository on every release, saying
nothing about whether the wire changed; generated code carries the protocol
id and the build version instead, which are the things that govern
compatibility.

**The Go API under `compiler/` and `ir/` is covered; `internal/` is not.**
`github.com/mas-bandwidth/schema/v3/compiler` loads and checks units and
generates through registered generators; `github.com/mas-bandwidth/schema/v3/ir`
is the checked unit those generators read. Breaking their exported surface is
a major, adding to it is a minor. Everything under `internal/`, the scanner,
parser, checker and the per-language emitters, carries no promise and may
change in any release. In `ir`, the table-wire kind vocabulary (the
`TableKind*` constants and `TableScalarKind` / `TableFieldKind` /
`TableElemKind`) is wire law and therefore frozen within a major.

**The SPEC is versioned with the compiler.** [SPEC.md](SPEC.md) and
[SPEC-TABLES.md](SPEC-TABLES.md) are normative; where the compiler and a spec
disagree, one of them is a bug, and the goldens say which.

**The serialize runtimes version separately.** Generated code targets a small
runtime per language for the packet wire, and those are their own projects
with their own version numbers:

| runtime | |
|---|---|
| [serialize](https://github.com/mas-bandwidth/serialize) | C++ |
| [serialize.c](https://github.com/mas-bandwidth/serialize.c) | C |
| [serialize.cs](https://github.com/mas-bandwidth/serialize.cs) | C# |
| [serialize.go](https://github.com/mas-bandwidth/serialize.go) | Go |
| [serialize.js](https://github.com/mas-bandwidth/serialize.js) | JavaScript |
| [serialize.rs](https://github.com/mas-bandwidth/serialize.rs) | Rust |

They share one wire standard and are checked against each other. CI pins
each to a released tag, never to `main`, and newer runtimes keep working with
older generated code. Dart, Java and Elixir generate self-contained output
and need only their pinned SDKs.

**Tags: a promotion tag on every main merge, a version tag only on a
release.** Two kinds of tag name a commit of this repository, and nobody makes
either by hand.

- **Promotion tags, `main-<shorthash>`.** Every promotion to `main` (the
  merge commit that lands the development line on `main`) is tagged
  `main-` followed by the first 12 hex digits of that commit's own hash, so
  `main-0123456789ab` names exactly commit `0123456789ab...`.
  `.github/workflows/promotion-tag.yml` makes it on every push to `main` by
  running `make promotion-tag PUSH=1`. A commit that already carries a
  `main-` tag is skipped, never retagged. That workflow is a seconds-long job
  that runs no build and no test, so it is not the heavy suite the owner's
  NO PUSH TRIGGER rule in `certify.yml` keeps off push; certification of
  `main` stays nightly and dispatched.
- **Release tags, `vMAJOR.MINOR.PATCH`.** A release is made only by
  `.github/workflows/release.yml`, dispatched by hand with the version, which
  runs `make release VERSION=vX.Y.Z PUSH=1`. It refuses, by name, a version
  that does not parse as `vMAJOR.MINOR.PATCH` (no prefix-less, pre-release or
  build forms, no leading zeros), a version that is not greater than the
  newest `v` tag already in the repository, a commit that is not on
  `main`, a patch release that moves the build version's form, and, before
  any of those, a commit whose compiler encodes different wire bytes than the
  newest `v` tag's under an equal protocol id (the previous-release
  differential). It tags that one commit with that one annotated tag and pushes
  nothing else, and the workflow then publishes the GitHub release on that
  tag: a release is never a bare tag. What must be green on the commit first
  depends on the release's lane, and the two lanes promise different things:

  - **The full lane** (`lane=full`, any release, and the only lane for a
    minor or major one): `make release` refuses unless a `ci-full.yml` run
    at that exact commit concluded success and its `proof` job's report is
    green there. That is the whole `go test`, the pins, every language's
    conformance legs, the negative controls, Windows, MSVC, big-endian and
    vuln, before the tag.
  - **The fast lane** (`lane=fast`, the workflow's default, patch releases
    only, Glenn, 2026-11-21: "Only run fast CI checks for the point
    releases."): `make release` refuses unless a `ci-fast.yml` run at that
    exact commit concluded success. Nothing more is proven before the tag.
    A fast-lane release does NOT run, before it is tagged: `ci-full.yml`
    (the whole `go test` with `SCHEMA_SLOW=1`, the pins, the conformance
    legs, the negative controls, Windows, MSVC, big-endian, vuln and the
    proof report), `certify.yml` (every `tables-<lang>-release` gate, the
    release wire-fuzz campaigns, the inline gate, the nightly negative
    controls), `nightly-conformance.yml`, the per-language hostile-corpus,
    fuzz, resource-bound and strict-analysis workflows, `tla-nightly.yml`,
    or `ci-fast.yml`'s dispatch-only leg gates; and the CI fast run it
    takes tested only what that run's planner selected from the push's
    diff. Those run nightly on `main` and on dispatch, so they may first
    see a fast-lane release's commit after it is published. The
    previous-release differential and the tagger's own refusals run in both
    lanes.

The rules for which number a release takes are the ones above; the tooling
checks the form and the order, and the person dispatching it chooses the
number. Between releases an adopter pins a promotion tag
([USAGE.md](USAGE.md#embedding-the-compiler)); a Go module pin on
`main-<shorthash>` resolves to that commit's pseudo-version, which is the same
commit the tag names.

The Go module path carries the major version, as Go requires for v2 and on:
it moved from `github.com/mas-bandwidth/schema/v2` to
`github.com/mas-bandwidth/schema/v3` at v3.0.15, the first v3 tag Go can
resolve. Tags v3.0.0 to v3.0.14 were cut while go.mod still named `/v2`, so
Go resolves none of them, and `schema pin` refuses them by name
(`internal/modulemove.FirstV3ModuleTag`).

The build stamps `git describe --tags --match 'v[0-9]*'` into the binary, so
`schema version` on a release build reports the exact release tag and on any
other build the newest release tag plus commits-since plus hash (promotion
tags are not version numbers and are not matched); quote that line in bug
reports, because a refusal message cites the spec that binary was built
against and a stale binary will contradict the current page.

## Patterns

The features above answer most of what a live game does to a schema over
years, and several of the answers are patterns rather than syntax.

- **Widen a field.** A NEW build reads an OLD file's narrower integer of the
  same signedness, and its `float32` as a `float64`, exactly, counting
  `widened` (SPEC-TABLES.md §4), and the baseline passes the edit. What is
  free besides, for the NEW reader: growing an array bound, a string or bytes
  capacity, loosening a range; an OLD reader refuses a value or a count past
  its own bound by name. **The widening does not run backwards, and nothing
  promises that it does** (R17, 2026-11-22: "the newer reader can read old
  data, but never the other way"): the OLD build meets `int64` where it
  declares `int32` and refuses the file `kind_mismatch` by name, which is
  lawful. So `int32` to `int64` is one line, and what it asks of a fleet is
  an order: put every reader on the new build before a new file can reach it.
  Where an old reader must still read the new files, keep the old field: `gold2 ?int64`
  beside `gold`, old saves read `gold2` absent, the load shim copies `gold`
  across, new saves write it present, retire `gold` after the horizon. Nothing
  widens across the signed and unsigned ladders, out of the fixed-point kinds,
  or from a `float64` back to a `float32`.
- **Split, merge or move a field.** Identity is (table, name); nothing
  carries a value across that boundary. Keep the old fields declared through
  the migration horizon, shim on load, retire after. Five years of shims is
  the migration system; keep them in one file.
- **Change what a field means.** A meaning change is a new identity: rename
  *without* `was`, or add a field. The deliberate orphaning is correct, and
  it is the only judge of meaning there is: a field whose declaration is
  unchanged while its unit changes from meters to centimeters is invisible to
  every frame.
- **Retire a field.** Removal is free and reported; there is no deprecation
  marker because removal is what deprecation exists to fake elsewhere. Do not
  re-add the name with a new meaning: the baseline's retired-names ledger
  (#441) records the name and id and refuses the reuse until you acknowledge
  it with `--update --reason`.
- **Ship a schema change to a mixed fleet.** A table-body edit never forces a
  redeploy, and neither does an edit to an enum or a union no `type` reaches,
  which is where content lives. A type or flags edit always does, and so does
  an enum or union edit a `type` reaches. Running an old build against new
  files is a sharp edge, because only the newer reader is promised the older
  data (R17): the old build may read a new file and drop what it cannot name,
  or refuse it by name, as it refuses a WIDENED field `kind_mismatch`,
  lawfully (SPEC-TABLES.md §4). If you roll back anyway, write the
  never-clobber rule first, or turn retain-unknown on and check
  `retain_lost`. Put every reader on the new build before any writer widens.
- **Debug an old file.** A newer `unpack` renders any older wire file to text
  and reports what it did not understand; an older `unpack` given a newer file
  may refuse it by name (R17). A damaged file is refused,
  because a bit with no name has no text spelling. `uncook` renders a cook written by
  this build's version and refuses any other. The baseline history says what
  changed and why, by date. The `format` field on the root table says which
  schema wrote a restored backup.

## Sharp edges

A versioning page that hides its edges is how the failure this page exists to
prevent happens. These are the places the design chose a cost, or has one
still open.

- **Unknown fields do not survive a rewrite unless the caller asks, and even
  then not all of them.** The default is a drop, with the never-clobber rule
  as the required consequence and no runtime enforcement. Retain-unknown
  (SPEC-TABLES.md §6.6) is opt-in, is bounded by the buffer and the id
  list the caller sizes, and is a REGION round trip only: `LoadRetain` loads
  into a region and `SaveRetain` saves from that region, and the BUILDER path
  carries no retention, because a builder has no node directory to anchor a
  record on and re-derives its numbering from the reader's own declaration
  order. A FIXED-class root has no region either, so it gets no retention and
  `LoadRetain` on one is refused by name. **Six classes are still dropped and
  each counts `retain_lost`.** A field whose payload carries a node index
  anywhere in it, which is kind `17`, an array whose element kind is `17`, and
  any unknown table, union, array or map the resolving walk meets a `17`
  inside at any depth, the whole record going with it because a node index
  means nothing in a numbering this reader re-derives. The reserved
  node-table field itself, which is that numbering. An unknown enum variant,
  an unknown union arm and an unknown keyed-array slot, none of which is a
  field the reader can append. And a node record whose type id is unnameable,
  which is a whole node. A field with damage inside it refuses the whole load
  `wire_damaged`, retention on or off.
- **Retention covers `unknown` and nothing else**, and nothing else needs it:
  every other condition refuses the load, so there is no partial value to
  rewrite.
- **The widening path runs FORWARD only, and that is the promise** (R17,
  2026-11-22: "the newer reader can read old data, but never the other
  way"). A new build reads an old file's narrower integer of the same
  signedness, and its `float32` as a `float64`, exactly, counting `widened`,
  so the baseline passes the edit. An OLD build reading a NEW file refuses
  the load `kind_mismatch` by name, which is lawful and never promised to
  work. A rolling deploy that widens a field therefore stops every peer still
  running the old build from reading the new files: put the readers on the
  new build first. The pairs are the two integer ladders and the one
  float rung and no others (SPEC-TABLES.md §4), which is what keeps the rest of
  the kind space refusing loudly instead of guessing.
- **A variant or union arm reordered or renamed is a lockstep redeploy**
  wherever a `type` reaches the declaration, a spelling fix included: those
  names ride in the projection in declaration order, because a reorder changes
  what every ordinal means and nothing else can see it, so a rename moves the
  protocol id with it.
- **The protocol id no longer guards a table-only vocabulary, and that guard
  was real while it lasted.** Scoping the projection by reachability (SPEC.md
  §3.1) ends an INCIDENTAL protection: two peers whose enum or union
  declarations disagreed used to refuse each other before they exchanged a
  byte, table data included, and they now connect. Nothing is misdecoded, and
  the reason is the table wire rather than this id. A variant and an arm ride
  as name hashes, so a reorder is invisible and safe and a rename is
  `unknown`, counted. **Two things had to be true for that to hold, and both
  were made true rather than found true.** `flags`, the one vocabulary where a
  reorder IS silent, is held in the projection. And a positional array whose
  bound folds from an enum is refused in a table body and a union arm on the
  bound's provenance rather than its spelling, `[E.Max]T`, `[E.Count]T` and
  `[N]T` under a `const N` that folds from either (SPEC-TABLES.md §2.4, §11),
  so the other positional vocabulary a
  table body or a union arm could have had is gone rather than excepted. The
  same array held by a `type` a table closure reaches stays kind `14` under
  that `type`'s kind `13` body (SPEC-TABLES.md §2.4, §11). The `type` is a
  projection root, so the enum its bound names still moves this id. The
  residue is that a
  table-only enum or union is guarded by the tables baseline and the build
  version and no longer by the connect gate.
- **A field of a `type` that a table reaches renames under `was`** exactly
  as a table's own field does (SPEC-TABLES.md §5): the nested body's field
  ids are name hashes, the alias keeps the id, and a bare rename orphans
  every stored value and warns in the baseline.
- **`bits(N)` grows freely, and across a storage width it now costs a
  counter rather than the values**: `bits(9)` to `bits(16)` is one kind and is
  silent, and `bits(8)` to `bits(9)` moves kind `6` to kind `7`, which the
  widening rule decodes exactly and counts `widened`, and the baseline passes
  it. Old builds reading the new file refuse it `kind_mismatch` by name,
  which is lawful (R17), on the row above.
- **`string(N)` and `bytes(N)` are different kinds** on the table wire though
  the packet wire treats them as one construct; respelling one as the other
  is a kind change.
- **Optional is a widening, and it runs one way** (R16, 2026-11-22: "once a
  field is optional, it must stay optional forever"). **`T`→`?T` passes the
  baseline**. A variable-form reader sets presence only when the old field
  rode. A fixed-form reader sets presence for the old plain slot
  (SPEC-TABLES.md §2.3, §3.4). **`?T`→`T` is refused by the baseline**,
  naming the field: it is a narrowing, the one the variable wire cannot see,
  so the check holds it (SPEC-TABLES.md §4 THE ONE WIDENING RULE, §18.2).
- **A field whose type changed refuses the whole load** (R14, 2026-11-22):
  `int64` to `string`, a field moved to or from `*T`, and `int64` to
  `timestamp` are not widenings, and every reader refuses them
  `kind_mismatch`, never defaulting the field and reading on. Only the
  widenings of SPEC-TABLES.md §4 THE ONE WIDENING RULE read.
- **A tightened range refuses every stored file holding a value past it.** A
  narrowing is a data edit; migrate or back the files up first. A committed
  baseline warns on it, from either end and on a range declared where the
  field had none, but the warning is a report and not a rescue.
- **`None` means both "unknown variant" and "never set."** A retired variant
  and an unset field read the same; a game that must tell them apart keeps a
  separate presence field.
- **One `const` edit is as many silent edits as fields use it**, acknowledged
  under one `--reason`. Read the entry.
- **Flags are guarded by the opt-in frame and by a re-cook.** Reorder and
  rename in place move no counter, and they move the build version, so a
  cooked mask from before a reorder does not open under the new build. The
  wire stays silent. Commit a baseline; append at the end.
- **The baseline can be regenerated from nothing**: its deletion is a
  reviewable diff, not an invisible act, but a regenerated file starts the
  coverage clock over.
- **An unused type moves the protocol id**, and therefore the build version:
  a cleanup that deletes dead helper types is a redeploy and a re-cook. Batch
  cleanups with the next wire-moving release.
- **Two 64-bit hex ids sit side by side in every unit that declares a
  table**, and nothing at the type level stops a build engineer keying a cook
  cache on the protocol id. Key it on the build version, in the triple.
- **`Open` NAMES its refusal, and a caller that ignores the name is back
  where it was.** A wrong-version, foreign-order, truncated or corrupt cook
  returns null and fills a `TableRefuseReason` beside it (SPEC-TABLES.md §7),
  and `BlockOpen` answers the same enum, as does `LoadMeasure`'s `-1`
  (SPEC-TABLES.md §6.5) — which is why the enum is named for the REFUSAL and
  not for `Open`. The parameter is optional in every
  target so that no existing call site had to move, which means the silence is
  now the CALLER's choice rather than the design's: a fallback that logs the
  reason tells a build engineer whether to re-cook, to fix a cross-endian
  pipeline, to re-download, or to fix its own unaligned pointer, and one that
  passes nothing learns none of it. `unaligned_base` is the value worth
  checking first, because it is the one the caller caused.
- **Tiny messages pay for 64-bit identity, in the VARIABLE form.** A file carries
  each distinct id once at eight bytes, so a three-field message is about 45
  bytes and an empty table is ten. A stream whose peers ship together is a
  `type` stream; one whose peers do not is the message form above, which sheds
  the trailer, bitpacks what is left, and takes that empty table to three bytes,
  a form byte, a batch count and a terminator.
- **Deep pointered saves have no text form** past the text reader's depth
  cap of 128 levels; the "debug an old file" pattern hits that wall on the
  largest saves.
- **The enum vocabulary has three shapes**: a name hash on the wire, an
  ordinal in the cook and the block, storage at a derived width in memory.
  Reflection walkers read the descriptor, never the kind's width.
- **The C port writes the nested pointered form today**, and its files are
  not readable by the flat readers; the 3.0.0 parity gate blocks the release
  on it, and no shipped save exists for the hazard to replay against.

## Attacks considered

A red team argued every change a game team makes to a schema over five years
and every fleet, rollback, backup and ecosystem situation that breaks
versioning; a blue team answered each attack with the feature and a worked
example, and was allowed to be wrong. The competitors' versioning machinery,
Protocol Buffers, FlatBuffers, Avro and Cap'n Proto, was mapped mechanism by
mechanism onto this design. The record, all three documents verbatim with the
tally, is #464; the gaps it found are the issues in the list below.

## Owed before 3.0.0

Each of these is a claim this page makes in the present tense with the
repository not yet behind it. The 3.0.0 release holds the list at zero.

- #435: the uniform 64-bit wire, the form byte, the id table, the enum kind,
  flags bit positions in the build version, the reserved-id refusals. The C++
  reference and `internal/tablewire` carry all of it, held by the conformance
  lock. What is owed is the eight ports (#511 to #518), each of which writes
  the previous form today.
- #523: the message form, form byte `2`, the batch primitive and the bitpacked
  body, the announcement and its two reserved ids, the announced unit vocabulary
  of id, kind and shape triples in its compiler-settled order, the two
  announcement bounds, the batch bound, the mask's declared width, and the names §11 owes it. The C++ reference
  carries the form and `internal/tablenames` claims §11's names. What is owed
  is the eight ports and the form's `LoadRetain` (SPEC-TABLES.md §3.3), whose
  form 2 write refuses by name and whose form 2 read is not built.
- #554: the `column` projection token, reserved by name on the packet wire and
  emitted nowhere.
- #434: the reserved escape kind, REMOVED by R17 (2026-11-22): the newer
  reader reads old data, never the other way, so kind `31` is held by name
  and every reader refuses it.
- #432: the cook triple, and the byte-order sentences in five places.
- #525: retain-unknown in the eight ports. The C++ reference, the two report
  counters, `internal/tablewire`'s own retention, the wire fuzzer's retention
  leg, which needed it, and the conformance manifest's retain rows are built.
  The message form carries no retention: it is fixed tables only (SPEC-TABLES
  §3.3).
- #523: the unbounded array, `[]T` and `[]*T`, its refusals and the
  `list_migrates` golden that pins "the same bytes" as `[..N]T`
  (SPEC-TABLES.md §2.9). The C++ reference carries the construct and the
  golden is pinned. What is owed is the eight ports and the tool's cook and
  uncook halves (SPEC-TABLES.md §7.4).
- #439 and #460: the standard's own contradictions on `T`→`*T`, the flags
  row, writer misuse, the declaration-rename row, the count of silent edits,
  and the pages that still say schema is not an evolution system.

When two sentences in the repository disagree, the one with the golden wins,
and the other is a bug in prose. A full read of the standard, front to back,
is re-run before each major.
