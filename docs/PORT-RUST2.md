# PORT-RUST2 — the clean-room `rust2` target

## THE OVERVIEW

`rust2` is the second Rust backend of the schema compiler and a clean-room
port: it is written from the specification pages alone and never from another
backend's source. The STANDARD-ONLY rule is the whole discipline of this card —
read `docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and
`docs/FIXED-FORM-ALGORITHM.md`, and the shared `.schema` and binary/JSON
fixtures under `testdata/` and `examples/`; copy nothing from
`internal/codegen/*/` or `generated/`.

The target is registered behind the build tag `//go:build schema_leg_rust2`, in
package `internal/codegen/rust2`. Its generator is `compiler/target_rust2.go`
(`type rust2Target struct{}`, `Names() == []string{"rust2"}`), laid down by the
`schema new-leg rust2` skeleton and kept behind the tag until the packet surface
has claims in `compiler/*_test.go`; `go build -tags schema_leg_rust2` is
`schema generate --lang rust2`. It emits Rust 2021 sources — one `.rs` file per
schema file, deterministic to the byte (SPEC §6.1) — plus the shared Rust
runtime described under THE RUNTIME.

The `2` names a position, not a version: the tree already carries the primary
`rust` target (`test/conformance/rust/`), and `rust2` is the secondary,
spec-only leg that re-derives every algorithm from the pages named here and
proves them against the same oracle fixtures the primary port does. Nothing in
`rust2` reads or imports the `rust` leg.

The work is cut into **36 pre-wired slots** (THE SLOTS). A slot is one hyphenated
name and four files; the whole port is the sum of its slots plus the harness that
runs them (THE HARNESS).

## THE WIRE CONTRACT

`rust2` implements three forms, and each has one spec page whose rules are the
contract, never the shape:

- **The packet wire.** `docs/PACKET-WIRE-ALGORITHM.md` is the algorithm, and
  `rust2` takes its §1 stream and §6 oracle fixtures verbatim as its definition
  of correct. §1 fixes the codec: a write buffer is a multiple of 8 bytes at
  least `T.MaxBytes`, a read allocation extends at least 8 bytes past the data,
  `PUT_BITS`/`GET_BITS` carry the primitive width `[1, 32]`, `ALIGN` emits and
  verifies zero padding, `BYTES` rides length-then-align-then-payload, and every
  quantity wider than 32 bits splits low-32-first (up to four groups). §6 fixes
  what "proved" means: read a `.bin`, write it back, and require the bytes and
  the `.bits` logical count to be identical, with one negative control per named
  refusal. `testdata/wire/packet-end/README.md` is the first gate the port must
  clear — three vectors for `PacketEnd.schema`'s one `uint8 | max = 5` field:
  `exact.bin` accepted (value `03`, no other bits), `trailing.bin` refused (one
  whole byte left after the object), `padding.bin` refused (the final byte's
  five unused bits set). The field encodings `rust2` must reproduce are the table
  of `docs/SPEC.md` §4.3 — LSB-first bits, low-32-first wide quantities, ranged
  integers as `value − min` in `bits_required(min, max)` bits, `align`, length
  prefixes, finite-only floats with `-0` and subnormals bit-exact, and the
  compressed float's two-rounding law.

- **The table wire.** `docs/SPEC-TABLES.md` §3 is the neutral, byte-oriented
  encoding `rust2` implements for the table forms: the form byte read first
  (`0` and every unassigned value refused by name), the three-part saved file
  (form byte, root body, id table), the flat node table of pointers (§3.1),
  enum-keyed arrays as slots by name (§3.2), the message form as a batch of
  bitpacked bodies under an announced vocabulary (§3.3), and the fixed form as a
  hash plus a record of values under a layout (§3.4). Nothing is aligned and
  nothing is padded; a refused case decodes nothing further.

- **The fixed form.** `docs/FIXED-FORM-ALGORITHM.md` §1–§4 is the form-`3`
  algorithm `rust2` derives its fixed codec from: §1 the layout (`u32` count
  then `count` 17-byte `Entry`s, the closed kind set, the seven rules before a
  single record byte); §2 the file and the framings (form byte `3`, seven zero
  reserved bytes, the layout hash, the layout length, then records of
  `u64 hash` + root body); §3 the record and the writer (each field at its
  constant declared storage width, no reference, no length, no terminator, the
  zeroed template and the live-extent stores); §4 the reader's ONE path (a plan
  of `copy`/`count`/`text`/`ordinal`/`widen`/`const`/`present` ops, the prefill,
  the run, the scatter, and the bounds pass that refuses `count_over_bound`,
  `length_over_bound`, `out_of_range` and non-zero dead bytes as
  `wire_damaged`).

One law binds all three: **the CONTRACT must not drift; the SHAPE may.**
`rust2` implements the codec the way Rust is good at — inlined bit ops, a
`u64` scratch, honest loops and branches — and lets the oracle decide, exactly
as `PACKET-WIRE-ALGORITHM.md` §8 states it.

## NAMES

The target's slugs are fixed by the `schema new-leg` convention: the language
is `rust2`, the build tag is `schema_leg_rust2`, the extension is `.rs`, and
the line comment is `//`. The generator file is `compiler/target_rust2.go`, the
emitter `internal/codegen/rust2/rust2.go`, and the make leg `make/rust2.mk`
(`test-rust2`, `TEST_LEGS += test-rust2`).

The port's own naming rule is the **slot name**. Every slot is a hyphenated
identifier — `f01-fixed-form-core`, `p03-ranged-int`, `t11-table-maps` — and
each appears in exactly four files:

| file | package | what it is |
|---|---|---|
| `slot_<slot>.go` | `internal/codegen/rust2` | the emitter for the slot's surface, behind `//go:build schema_leg_rust2` |
| `runtime/slot_<slot>.rs` | — | the Rust runtime source for the slot's codec primitives |
| `slot_<slot>_test.go` | `internal/codegen/rust2` | the Go test that proves the slot against its corpus |
| `compiler/carries_rust2_<slot>.go` | `compiler` | the slot's carried-construct registration |

The `slot_<slot>.go` and `slot_<slot>_test.go` files live beside `rust2.go` in
`internal/codegen/rust2/`; `runtime/slot_<slot>.rs` lives in
`internal/codegen/rust2/runtime/`; `compiler/carries_rust2_<slot>.go` lives
beside `target_rust2.go`. The base registration `compiler/carries_rust2.go`
calls `registerCarries("rust2", ...)` once for the constructs the whole target
carries, and each `carries_rust2_<slot>.go` adds the slot's own constructs with
`registerCarried("rust2", <construct>)`; Go's file-name-ordered init makes the
base run before the slot files, and the construct keys are the `carry*`
constants of `compiler/carries.go`, named from `docs/SPEC-TABLES.md` §2.

## THE RUNTIME

The runtime is plain Rust 2021 with **no Cargo** and no external crates. It is
compiled directly from the emitted `.rs` sources plus the runtime sources, so
the port's dependency surface is the `rustc` standard library alone — there is
no `Cargo.toml`, no registry, no build script, and nothing that would need the
network. The runtime files are the `runtime/slot_<slot>.rs` set of THE SLOTS,
one per slot, holding exactly the primitives that slot's codec needs:

- the bit stream — `WriteStream` / `ReadStream` with a `u64` scratch, the
  low-to-high pack, and the unconditional 64-bit window over a buffer that
  extends 8 bytes past `num_bytes`;
- `put_bits` / `get_bits` (`n in 1..=32`), `put_value` / `get_value`
  (`n in 1..=64`), and the low-32-first group split up to 128 bits;
- `align_write` / `align_read`, `put_bytes` / `get_bytes`, and the
  `bits_required(min, max)` projection;
- the ranged, fixed-point, compressed-float, string/bytes and union helpers
  each slot names;

with every read-side check a **refusal in every build** (no `debug_assert` on
the read path), and the write-side checks following Rust's `assert` rule from
`docs/SPEC.md` §5.1 — a debug build traps the writer contract, and a release
build's behaviour for a broken contract is defined but unspecified.

Because the runtime is crate-free, the harness compiles it and the emitted
sources in one `rustc --edition=2021 --test` invocation and runs the resulting
test binary; nothing in the runtime may reach for a crate the bench's offline
registry would have to supply.

## THE SLOTS

Thirty-six slots, three runs, in dependency order. Each slot is the four files
of NAMES; its `_test.go` proves it against the corpus its digest names
(`docs/briefs/SLOT-DIGESTS.md` is the shared digest source), and its negative
control is the one named refusal the slot must go red on.

**The fixed run** (`f01`–`f06`), from `docs/FIXED-FORM-ALGORITHM.md`:

| slot | spec |
|---|---|
| `f01-fixed-form-core` | FIXED-FORM-ALGORITHM.md form-3 core; `internal/fixedvector`. Fields at settled offsets through the fixed frame skeleton; layout identity from the unit's lock, never from wire bytes. The base the other fixed slots need. |
| `f02-fixed-form-evolution` | FIXED-FORM-ALGORITHM.md evolution; the lineage lock, retired layouts, writer-range rules. Needs `f01-fixed-form-core`. |
| `f03-block-form` | SPEC-TABLES.md §19 block form; FIXED-FORM-ALGORITHM.md §2 framings. Rows in blocks; row pitch/count checks before any row read. Needs `f01-fixed-form-core`. |
| `f04-cook-form` | SPEC-TABLES.md §7 cook form; FIXED-FORM-ALGORITHM.md §2 framings. Cook framing (`SCHMCOOK` little-endian) and canonical node dump. Needs `f01-fixed-form-core`. |
| `f05-reflection-descriptors` | SPEC-TABLES.md §8 reflection/descriptors. Descriptors (name, kind, offset, range) agree with generated code; unknown constructs refuse by name. Needs `f01-fixed-form-core`. |
| `f06-cards-table` | FIXED-FORM-ALGORITHM.md §1–§4 fixed-form core; `tables/cards`. Cards compose the table form for `Card.schema`. Needs the fixed core and the table slots it composes. |

**The packet run** (`p01`–`p08`), from `docs/PACKET-WIRE-ALGORITHM.md` and
`docs/SPEC.md`:

| slot | spec |
|---|---|
| `p01-const-enum-flags` | SPEC.md §4.8, §4.10; PACKET-WIRE-ALGORITHM §2.2, §2.4. `const(V,N)`, `reserved(N)`, enum over `[0, Max]`, flags as `W` raw bits; no ids, no padding. |
| `p02-int-bits` | SPEC.md §4.3, §4.6; PACKET-WIRE-ALGORITHM §1.1, §1.4, §2.4. `bits(N)` (`N in 1..=64`, wide splits low-32 first), bare `intN`/`uintN`, `bool`; exhaustion mid-field refuses. |
| `p03-ranged-int` | SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.1, §2.4, §3.2. `bits_required`, offset = `value − min` low-group-first; read refuses above the span, never clamps; unsigned domain end to end. |
| `p04-floats-compressed` | SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.5, §3.4. Raw IEEE-754 bits (`-0`/subnormals bit-exact, non-finite refused `non_finite_float`); compressed: ceil of `(max−min)/res` steps, two-rounding law, no FMA. |
| `p05-int128-fixed` | SPEC.md §4.3; PACKET-WIRE-ALGORITHM §2.4, §3.3. Bare `uint128` two 64-bit halves low-first; ranged `int128`; `fixed(I,F)`/`ufixed(I,F)` as `raw − (min<<F)` in `bitlen(max−min)+F` bits, `min==max` costs zero bits. |
| `p06-strings-bytes` | SPEC.md §4.3, §5; PACKET-WIRE-ALGORITHM §1.3, §2.4, §3.3, §3.6. `string(N)`/`bytes(N)`: ranged length, align, used bytes; string then interior-0x00 then UTF-8 (overlongs, surrogates, `>10FFFF`, `0xFE`/`0xFF` refuse); bytes neither check. |
| `p07-packet-arrays` | SPEC.md §4.6; PACKET-WIRE-ALGORITHM §2.3, §3.3. `[N]T` back-to-back; `[Min..N]T`/`[..N]T` count ranged then elements, count bounded before iteration; bulk `[N]uint8` only at a proven byte boundary. |
| `p08-packet-structs-unions` | SPEC.md §4.8; PACKET-WIRE-ALGORITHM §2.2, §2.6, §3.1, §3.5. Nested types in place; `if`/`else` costs no bits and zeroes the untaken side; union tag in `bits_required(0, variant_count)` then the selected arm only. |

**The table run** (`t01`–`t22`), from `docs/SPEC-TABLES.md`:

| slot | spec |
|---|---|
| `t01-table-scalars` | SPEC-TABLES.md §3 table wire, §4 report. Per-field references on the table wire; read produces the §4 verdict; a refused case decodes nothing further. |
| `t02-table-floats` | SPEC-TABLES.md §3 floats, §4. Table float encoding with the non-finite rule; `-0`/subnormals bit-exact; defaults initialize storage. |
| `t03-table-int128-fixed` | SPEC-TABLES.md §3 int128/fixed. 128-bit and scaled encodings with the never-clamp rule. |
| `t04-table-strings-bytes` | SPEC-TABLES.md §3 strings/bytes. Interior-null then UTF-8 over used bytes; bytes neither check; length outside bound refuses before payload. |
| `t05-table-blobs` | SPEC-TABLES.md §3 blobs. Counted byte content under the table blob encoding; length above bound refuses before payload. |
| `t06-table-by-value-pointers` | SPEC-TABLES.md §3 pointers. References name id-table slots, never invented offsets; dangling or wrong-kind references refuse. |
| `t07-table-fixed-counted-arrays` | SPEC-TABLES.md §3 arrays. Fixed arrays carry no count; counted arrays bound the count before iteration. |
| `t08-table-unbounded-lists` | SPEC-TABLES.md §3 lists. Count-then-elements; hostile counts refuse, never allocate toward them. |
| `t09-table-pointer-lists` | SPEC-TABLES.md §3 pointer lists. List count rule first, then each reference through the id table; one dangling reference refuses the whole read. |
| `t10-table-keyed-arrays` | SPEC-TABLES.md §3 keyed arrays. Key + element pairs in declared order; keys are ranged values. |
| `t11-table-maps` | SPEC-TABLES.md §2.8 maps (wire in §3). Count then key/value pairs; repeated keys are damage (duplicate retired) and refuse, never last-wins. |
| `t12-table-optionals` | SPEC-TABLES.md §3 optionals. Presence marker, payload only when present; present with truncated payload refuses. |
| `t13-table-unions-table-arms` | SPEC-TABLES.md §3 unions (table arms). Tag then only the selected arm; tag above arm count refuses; selected arm built with declared defaults. |
| `t14-table-unions-any-arm` | SPEC-TABLES.md §3 unions (any arm). Any-arm payloads decoded by their own rules; unknown arms follow the case's report class, never a guess. |
| `t15-table-packet-types` | SPEC-TABLES.md §3 packet-typed fields; PACKET-WIRE-ALGORITHM inside. Embedded packet value bit-packed LSB-first with packet refusals unchanged; table fields resume at the table position. |
| `t16-table-64bit-id-vocab` | SPEC-TABLES.md §3 64-bit id vocabulary. Ids are full 64-bit vocabulary values resolved only via the id table; never truncated to 32 bits. |
| `t17-table-defaults-renames` | SPEC-TABLES.md defaults/renames; packet-defaults corpus. Defaults initialize storage and never elide wire fields; present values always win. |
| `t18-table-widening-evolution` | SPEC-TABLES.md evolution; §4 LoadReport. Widening accepts older layouts and reports; unwidenable layouts refuse with the named report class. |
| `t19-table-retain-unknown` | SPEC-TABLES.md retain-unknown. Unknown content retained byte-exact for rewrite where the case says retain; a refused second read leaves the first value alone. |
| `t20-table-message-form` | SPEC-TABLES.md message form. Message form resaves under its framing; batch shape and verdict per case is the oracle. |
| `t21-table-json-read` | SPEC-TABLES.md §16 JSON read. Member names match fields; number/text rules per §16; json-hostile verdicts are law. |
| `t22-table-json-write` | SPEC-TABLES.md §16 JSON write. Canonical §16 text: member order, number spelling, escaping byte-exact; unrepresentable values refuse. |

Each slot's `compiler/carries_rust2_<slot>.go` names the constructs the slot
carries out of the `carry*` registry; a slot that has not carried a construct is
work not yet done, and the harness counts it absent rather than passing.

## THE HARNESS

`rust2run` is the one command that proves a slot. It is a Go test helper in
`internal/codegen/rust2` (and the shared test helper every `slot_<slot>_test.go`
calls) that runs a slot's emitted Rust directly, with no Cargo and no registry
access:

1. It runs `Generate` for the slot's unit and writes the emitted `.rs` sources
   and the `runtime/slot_<slot>.rs` sources into `t.TempDir()`.
2. It compiles them with `rustc --edition=2021 --test` in that directory —
   the runtime is crate-free, so this is the whole build and there is nothing
   to download or resolve. If `$HOME/sdk/env.sh` exists, the helper sources it
   first so a pinned `rustc` is on `PATH`; otherwise it uses `rustc` from the
   process environment.
3. It executes the resulting test binary, giving the process a 60-second
   timeout, and fails the Go test on a non-zero exit, a crash, or a timeout.

The test binary is the slot's own Rust proof: it reads the slot's oracle
fixtures (the `.bin`/`.bits` pairs and the JSON/text vectors), exercises the
generated `Read`/`Write` entry points, and asserts the bytes, the bit counts,
and the refusals the slot's digest names. `rust2run` returns the pass/fail to
the Go test, so `go test ./internal/codegen/rust2 -tags schema_leg_rust2` is the
port's whole gate: every slot green means the wire contract of THE WIRE CONTRACT
is held for the surface that slot covers, and one red slot names itself and its
negative control.
