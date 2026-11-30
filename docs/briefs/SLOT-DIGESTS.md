# Slot spec digests (shared across languages)

One digest per slot, written once and rendered into every language's briefs (docs/briefs/<lang>/). The brief is the card; this page is its shared spec source. Amend here, re-render everywhere.

## f01-fixed-form-core

Spec: docs/FIXED-FORM-ALGORITHM.md form-3 core; internal/fixedvector.
- Fixed layout: fields at settled offsets in layout order through the fixed frame skeleton.
- Layout identity from the unit's lock/lineage, never from wire bytes; unheld layouts refuse.
- This slot is the base the other fixed slots NEED.

Corpus: internal/fixedvector vectors; tables/block fixed instances.

Refusals: layout identity not in lock;frame truncated one byte.

NegativeControl: Truncate a fixed frame in temp copy; refused, never zero-filled.

## f02-fixed-form-evolution

Spec: docs/FIXED-FORM-ALGORITHM.md evolution.
- Reads layouts recorded in the lineage lock, including retired ones, under writer-range rules.
- Invented layouts refuse. NEEDS: zig-f01-fixed-form-core.

Corpus: internal/fixedvector evolution vectors; retired-layout cases.

Refusals: layout absent from lock;retired layout past writer range.

NegativeControl: Present an unrecorded layout id in temp copy; refused.

## f03-block-form

Spec: docs/SPEC-TABLES.md §19 block form; docs/FIXED-FORM-ALGORITHM.md §2 framings.
- Rows in blocks; block/<name>.dump is the canonical row-dump oracle.
- Row pitch/count checks refuse before any row reads. NEEDS: zig-f01-fixed-form-core.

Corpus: tables/block; testdata/conformance/tables block/*.dump.

Refusals: row count above capacity;one byte inside a row.

NegativeControl: Change one byte inside a block row in temp copy; dump comparison goes red.

## f04-cook-form

Spec: docs/SPEC-TABLES.md §7 cook form; docs/FIXED-FORM-ALGORITHM.md §2 framings.
- Cook framing (little-endian SCHMCOOK class) and canonical node dump; cook/<case>.dump is the oracle.
- Cook-write endian files reproduced byte-exactly per order. NEEDS: zig-f01-fixed-form-core.

Corpus: conformance cook/<case>.dump, cook-write/<name>.

Refusals: dump differs by one node;endian swap must not match LE file.

NegativeControl: Swap two input bytes in temp copy; dump must differ.

## f05-reflection-descriptors

Spec: docs/SPEC-TABLES.md §8 reflection/descriptors.
- Descriptors (name, kind, offset, range) must agree with generated code exactly.
- Unknown constructs refuse by name, never skip. NEEDS: zig-f01-fixed-form-core.

Corpus: tables/cards descriptor cases; compiler descriptor goldens.

Refusals: descriptor offset vs code position;unknown construct named.

NegativeControl: Shift one descriptor offset in temp copy; comparison goes red.

## f06-cards-table

Spec: docs/FIXED-FORM-ALGORITHM.md §1–§4 fixed-form core; tables/cards.
- Cards compose the table form for Card.schema; cards testdata is the oracle.
- Order: fixed identity (f01), then the table constructs Card.schema uses. NEEDS: zig-f01-fixed-form-core, zig-t01-table-scalars, zig-t06-table-by-value-pointers, zig-t07-table-fixed-counted-arrays, zig-t15-table-packet-types.

Corpus: tables/cards, tables/cards/testdata.

Refusals: composition order wrong (bytes differ);packet-typed field violating packet refusals.

NegativeControl: Flip a byte in cards wire copy; refuse or rewrite-differ, never silently accept.

## p01-const-enum-flags

Spec: docs/SPEC.md §4.8, §4.10; PACKET-WIRE-ALGORITHM §2.2, §2.4.
- const(V,N): emit V in exactly N bits; reader refuses any value != V.
- reserved(N): emit 0; reader refuses any nonzero reserved bit.
- enum: PUT_RANGED(ordinal,0,Max) with Max = variant count (None=0, dense from 1); reader GET_RANGED so every value names a variant.
- flags: W raw bits (W = variant count or widened max); every pattern legal on read; writer asserts value < 2^W when W<64.
- Field-order items in the bit stream: no ids, no padding unless schema writes align.

Corpus: examples/Wire.schema; testdata/wire/probe_header.bin/.bits; probearray.bin (Weapon enum); shipcreate_flags.bin.

Refusals: const mismatch in probe_header;nonzero reserved bits;enum ordinal above variant count in headroom.

NegativeControl: Flip one const bit in a probe_header temp copy; the read must refuse.

## p02-int-bits

Spec: docs/SPEC.md §4.3, §4.6; PACKET-WIRE-ALGORITHM §1.1, §1.4, §2.4.
- bits(N): PUT_VALUE(value,N), N in [1,64]; wider than 32 splits low-32 first.
- bare intN/uintN: exactly N raw bits; signed casts to same-width unsigned first (sign-extension corrupts).
- bool: one bit. Exhaustion mid-field refuses (bits_read+n <= 8*num_bytes checked first).
- PUT_BITS/GET_BITS width is [1,32]; degenerate widths emit no call.

Corpus: examples/Wire.schema (bits 9/33/64); testdata/wire/probebits.bin/.bits; bench_bits.bin/.bits.

Refusals: truncated final byte;write value not fitting declared width.

NegativeControl: Truncate probebits by one byte in temp copy; reads past the end must refuse.

## p03-ranged-int

Spec: docs/SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.1, §2.4 PUT_RANGED, §3.2 GET_RANGED.
- bits_required = 0 iff min==max else bitlen(max-min), in the range's own width.
- Write offset = unsigned(value)-unsigned(min) via PUT_GROUPS32, low group first.
- Read refuses iff offset > unsigned(max)-unsigned(min); reject, never clamp.
- Unsigned domain end to end (ranges crossing zero, spans > 2^31). Degenerate range: zero bits, failed stream still refuses.

Corpus: testdata/wire/bench_ints.bin/.bits; examples/Types.schema; examples/Degenerate.schema.

Refusals: all-ones offset above the span;ranged count outside [Min,N].

NegativeControl: Set every bit of a small ranged field (offset above span) in temp copy; read must refuse.

## p04-floats-compressed

Spec: docs/SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.5 write, §3.4 read.
- float32/64: raw IEEE-754 bits; -0 and subnormals bit-exact; NaN and each infinity refused as non_finite_float on read.
- Compressed: steps=ceil(clamp((max-min)/res,1,4294967040)); wire_bits=bits_required(0,steps).
- Write: value checked finite and in [min,max] BEFORE quantizing; scaled rounds to f32 before +0.5; integer=floor(scaled+0.5) clamped to steps (quantization clamp only). No FMA.
- Read: integer>steps refuses; value=(integer/steps)*delta in f32, then +min.

Corpus: testdata/wire/compressed_probe.bin/.bits; bench_packet.bin; §6.4 float.txt/double.txt/compressed_float.txt.

Refusals: NaN bits;+Inf bits;compressed integer steps+1;off-range finite write.

NegativeControl: Write integer steps+1 into a compressed field copy; read must refuse.

## p05-int128-fixed

Spec: docs/SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.4, §3.3 int128/fixed.
- uint128 bare: two 64-bit values, low first. Bare int128 / ranged uint128 do not compile.
- int128 ranged via PUT_RANGED over 128 bits; bytes equal int64 where the range fits 64 bits.
- fixed(I,F): offset = raw-(min<<F) in bitlen(max-min)+F bits, groups from the bottom; min==max costs ZERO bits.
- Reader refuses offset above raw span; raw=(min<<F)+offset; exact round trip, never clamped.

Corpus: examples128/Ludicrous.schema; testdata/wire/ludicrous_state.bin/.bits; §6.4 fixed.txt/int128.txt/uint128.txt.

Refusals: fixed offset above raw span;truncation mid 128-bit group.

NegativeControl: Raise a fixed offset one above span in temp copy; refused.

## p06-strings-bytes

Spec: docs/SPEC.md §4.3, §5; PACKET-WIRE-ALGORITHM §1.3, §2.4, §3.3, §3.6.
- string(N)/bytes(N): PUT_RANGED(length,0,N) then PUT_BYTES with ALIGN inside the primitive; length 0 still aligns.
- Bulk [N]uint8 only at a proven byte boundary; counted arrays never bulk.
- Read: length outside [0,N] refuses; string then interior-0x00 check, then UTF-8 Table 3-7 (overlongs, surrogates, >10FFFF, 0xFE/0xFF refuse). bytes: neither check.
- Tail past used length never rewritten.

Corpus: examples/Wire.schema; testdata/wire/chat.bin/.bits; §6.4 string.txt (thirteen refusals) + bytes.txt.

Refusals: interior 0x00 in used bytes;overlong UTF-8 0xC0 0xAF;length one above N.

NegativeControl: Insert 0x00 into used string bytes in temp copy; refused as interior null.

## p07-packet-arrays

Spec: docs/SPEC.md §4.6; PACKET-WIRE-ALGORITHM §2.3, §3.3.
- [N]T: N elements back to back, no count.
- [Min..N]T/[..N]T: count as PUT_RANGED over [Min,N], then that many elements; count bounded before iteration in every build.
- Elements past used count not rewritten. Bulk [N]uint8 only at proven byte boundary, else per-byte loop.

Corpus: examples/Wire.schema counted [1..8]; testdata/wire/probearray.bin/.bits; bench_ints.bin.

Refusals: count below Min and above N;array truncated mid-element.

NegativeControl: Set a counted count to N+1 in temp copy; refuse before iterating.

## p08-packet-structs-unions

Spec: docs/SPEC.md §4.8; PACKET-WIRE-ALGORITHM §2.2 if/else, §2.6, §3.1, §3.5.
- Nested type reads/writes in place at the current bit offset.
- if/else: branch costs no bits; reader reads taken side and ZEROES the other recursively.
- Union: tag via PUT_RANGED in bits_required(0,variant_count) (None=0), then only the selected arm; void arm = tag alone; empty union zero bits.
- Read: tag above count refuses; selected arm constructed with declared defaults on EVERY selection; unselected arms not rewritten.

Corpus: examples/Wire.schema; testdata/wire/probecollider.bin; examples/ArmDefaults.schema (byte 0x51); rigidbody_at_rest/moving if present.

Refusals: union tag variant_count+1;untaken if-side must read zeroes.

NegativeControl: Set a union tag one above the count in temp copy; refused.

## t01-table-scalars

Spec: docs/SPEC-TABLES.md §3 table wire, §4 report; FORMAT.md.
- Table fields carry per-field references on the table wire (never the packet layout); follow §3 exactly.
- Read produces the §4 verdict (read/refused); reports.txt rows are the expectation.
- A refused case decodes nothing further; no partial value.

Corpus: tables/scalars; testdata/conformance/tables MANIFEST instance/report rows for scalar units.

Refusals: wire-refused instance must stay refused;accepted where report says refused.

NegativeControl: Flip one byte of a scalars wire in temp copy; verdict becomes refused, never clamped.

## t02-table-floats

Spec: docs/SPEC-TABLES.md §3 floats, §4; PORTING.md float row.
- Table float encoding with the non-finite rule: NaN, signalling NaN, each infinity refused; -0/subnormals bit-exact.
- Defaults initialize storage. Elision is per the §22.2 table: a plain float whose bit pattern equals its default is elided (-0 against a +0 default rides, bit pattern as held); a compressed float elides when its value equals the default (-0 counts as +0 there).

Corpus: tables/scalars float instances; conformance float report rows.

Refusals: NaN payload bits;infinity bits.

NegativeControl: Write NaN bits into a float field copy; refused as non-finite.

## t03-table-int128-fixed

Spec: docs/SPEC-TABLES.md §3 int128/fixed.
- Table 128-bit and scaled encodings with the never-clamp rule.
- Evolution verdict follows the §4 report class for the case.

Corpus: tables/scalars; examples128/Ludicrous.schema instances.

Refusals: fixed offset above span;truncated 128-bit field.

NegativeControl: Raise a table fixed offset above span in temp copy; refused.

## t04-table-strings-bytes

Spec: docs/SPEC-TABLES.md §3 strings/bytes.
- String: interior-null then UTF-8 over used bytes only. Bytes: neither check.
- Length outside bound refuses before payload.

Corpus: tables/stream, tables/blobs instances.

Refusals: interior 0x00;overlong UTF-8.

NegativeControl: Insert 0x00 into used string bytes; refused.

## t05-table-blobs

Spec: docs/SPEC-TABLES.md §3 blobs.
- Blob = counted byte content under the table blob encoding (not the packet BYTES primitive).
- Length above bound refuses before payload.

Corpus: tables/blobs; MANIFEST blob instances.

Refusals: length above bound;truncated payload.

NegativeControl: Truncate blob payload one byte in temp copy; refused.

## t06-table-by-value-pointers

Spec: docs/SPEC-TABLES.md §3 pointers.
- References name id-table slots, never invented byte offsets.
- Dangling or wrong-kind references refuse; target decoded at its table position.

Corpus: tables/pointers.

Refusals: reference past id table end;wrong-kind reference.

NegativeControl: Point a reference past the id table in temp copy; refused.

## t07-table-fixed-counted-arrays

Spec: docs/SPEC-TABLES.md §3 arrays.
- Fixed arrays: no count. Counted arrays: count bounded before iteration.
- Tail past used count keeps prior storage.

Corpus: tables/lists, tables/stream.

Refusals: count max+1;fixed array truncated one element.

NegativeControl: Set count to max+1 in temp copy; refused before iterating.

## t08-table-unbounded-lists

Spec: docs/SPEC-TABLES.md §3 lists.
- Count-then-elements; count bounded by declared limit before allocation.
- Hostile counts refuse, never allocate toward them.

Corpus: tables/lists, tables/widelist.

Refusals: count limit+1;count exceeding remaining bytes.

NegativeControl: Write count limit+1 in temp copy; refused without allocating.

## t09-table-pointer-lists

Spec: docs/SPEC-TABLES.md §3 pointer lists.
- List count rule first, then each reference through the id table.
- One dangling reference refuses the whole read.

Corpus: tables/pointers, tables/lists.

Refusals: second reference dangling;count above limit.

NegativeControl: Corrupt the second reference in temp copy; whole read refuses.

## t10-table-keyed-arrays

Spec: docs/SPEC-TABLES.md §3.2.
- Kind 16. N is the number of slots present. Each present slot is a triple: key reference (the variant's fnv1a64 name hash), L, then L bytes of element.
- Placed by that key. Wire order is not compared to the reader's enum ordinal. An unknown key is skipped by its L. A slot the writer did not send keeps its default.
- A repeated key refuses the load (wire_damaged). A key reference of 0 refuses the load (wire_damaged). Kind 14 read as kind 16, or the reverse, is kind_mismatch.

Corpus: tables/maps, tables/stream.

Refusals: key reference 0; repeated key; kind 14 where kind 16 is declared.

NegativeControl: Duplicate a key in temp copy where refused; read refuses.

## t11-table-maps

Spec: docs/SPEC-TABLES.md §2.8 maps (wire in §3).
- Count then key/value pairs; count bounded before iteration.
- Repeated keys are damage (duplicate retired): refuse, never last-wins.
- Success fully initializes the map; refusal leaves output unspecified.

Corpus: tables/maps; MANIFEST map instances + report rows.

Refusals: repeated map key;count above bound.

NegativeControl: Duplicate a map key in temp copy; refused.

## t12-table-optionals

Spec: docs/SPEC-TABLES.md §3 optionals.
- Presence marker, payload only when present; absent = zero form unless a default is declared.
- Present with truncated payload refuses.

Corpus: tables/pointers optional instances.

Refusals: presence set + truncated payload;invalid presence encoding.

NegativeControl: Set presence and truncate payload in temp copy; refused.

## t13-table-unions-table-arms

Spec: docs/SPEC-TABLES.md §3 unions (table arms).
- Tag, then only the selected table arm; tag above arm count refuses every build.
- Selected arm built with declared defaults on every selection.

Corpus: tables/arms; examples/ArmDefaults.schema.

Refusals: tag arm_count+1;selected arm truncated.

NegativeControl: Set tag to arm_count+1 in temp copy; refused.

## t14-table-unions-any-arm

Spec: docs/SPEC-TABLES.md §3 unions (any arm).
- Any-arm payloads decoded by their own rules at the table position.
- Unknown arms follow the case's report class (unknown retained vs refused), never a guess.

Corpus: tables/arms; conformance union report rows.

Refusals: unknown tag where report says refused;wrong arm body under kept tag.

NegativeControl: Swap another arm's body under a kept tag; must not accept as the named arm.

## t15-table-packet-types

Spec: docs/SPEC-TABLES.md §3 packet-typed fields; PACKET-WIRE-ALGORITHM inside.
- Embedded packet value is bit-packed LSB-first with packet refusals unchanged.
- Following table fields resume at the table position after the packet value, never a guessed boundary.

Corpus: tables/messages; testdata/wire goldens of the embedded type.

Refusals: NaN inside embedded packet;packet truncated mid-value.

NegativeControl: Flip a float to NaN inside the embedded packet copy; table read refuses.

## t16-table-64bit-id-vocab

Spec: docs/SPEC-TABLES.md §3 64-bit id vocabulary.
- Ids are full 64-bit vocabulary values resolved only via the id table.
- Never truncate ids to 32 bits anywhere.

Corpus: tables/vocab, tables/vocab9.

Refusals: id past vocabulary end;id colliding only in low 32 bits.

NegativeControl: Use a nonexistent id sharing a valid low half; refused.

## t17-table-defaults-renames

Spec: docs/SPEC-TABLES.md defaults/renames; packet-defaults corpus.
- Defaults initialize storage. A field is elided exactly per the §22.2 elision table (equal to its default, empty body, absent optional, null pointer, zero count, None union, as the row for its kind states); anything written rides in full, and present values win over defaults.
- Renames read under current name with the spec's lineage.

Corpus: testdata/conformance/tables packet-defaults (sample-defaults, sample-empty, sample-short, zero-count, batch-defaults).

Refusals: present field zeroed must shift later decodes (no elision);renamed field at old position.

NegativeControl: Corrupt one present field's kind byte in a temp copy; the verdict becomes a refusal and no later field decodes at a shifted offset.

## t18-table-widening-evolution

Spec: docs/SPEC-TABLES.md evolution; §4 LoadReport.
- Widening accepts older layouts and reports widened (unknown/widened/retained/retain_lost).
- Unwidenable layouts refuse with the named report class.

Corpus: conformance report-values/<case>.json + message-prior cases.

Refusals: report-refused case accepted;widened value != report-values JSON.

NegativeControl: Feed a report-refused case; any accepted decode fails.

## t19-table-retain-unknown

Spec: docs/SPEC-TABLES.md retain-unknown; conformance retain rows.
- Unknown content retained byte-exact for rewrite where the case says retain; LoadReport states retained/retain_lost honestly.
- Refused second read leaves the first value alone (before/after saves are the oracle).

Corpus: testdata/conformance/tables retain/, retain-refusal/*.before.bin/.after.bin, retain-refusal-owed.txt.

Refusals: refused second read moves retained bytes;unknown bytes dropped on rewrite.

NegativeControl: Apply retain-refusal and diff the save against .after.bin.

## t20-table-message-form

Spec: docs/SPEC-TABLES.md message form; MANIFEST message rows.
- Message form resaves under its framing; batch shape/verdict per case is the oracle.
- Connection identities follow MANIFEST connection rows.

Corpus: testdata/conformance/tables message + message-batch; tables/messages.

Refusals: refused-verdict batch case;resaved bytes differ from pinned resave.

NegativeControl: Flip one byte in message wire copy; verdict becomes refused.

## t21-table-json-read

Spec: docs/SPEC-TABLES.md §16 JSON read.
- Member names match fields; number/text rules per §16; json-hostile verdicts are law.
- Repeated members are damage where stated; unknown members per spec, never guessed.

Corpus: testdata/conformance/tables json/<instance>.json, json-hostile/<case>/ + verdicts.

Refusals: hostile case with refused verdict;repeated member where refused.

NegativeControl: Duplicate a member in temp JSON where refused; read refuses.

## t22-table-json-write

Spec: docs/SPEC-TABLES.md §16 JSON write.
- Canonical §16 text: member order, number spelling, escaping byte-exact vs pinned json/ files.
- Unrepresentable values refuse (InvalidValue), never approximate.

Corpus: testdata/conformance/tables json/<instance>.json (write byte-compare).

Refusals: one-byte text difference;non-finite float on write.

NegativeControl: Change one field and require the written text to differ (writer is live), then byte-compare a clean write.
