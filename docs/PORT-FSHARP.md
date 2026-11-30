# The F# port: the foundation, and what the cards finish

STATUS (2026-11-30): a partial foundation. It was stopped by the owner's change of plan,
which moves foundations into nova-sprint cards. This page records what is in the tree,
the decisions the cards should keep, and what remains (REMAINING). It follows the
wave-1 recipe (`schema-port-recipe-2026-11-30.md`): 36 pre-wired slots, the same IDs in
every language.

## THE DECISIONS

- **The bit layer is serialize.cs.** F# runs on the CLR, and serialize.cs is the .NET
  member of the serialize family (format 2.0). A serialize.fs would be a second
  implementation of one wire on one runtime. F# cannot compile C#, so
  `test/fsharp/serialize/Serialize.csproj` compiles the sibling's two sources
  (`$(SerializeCs)/src/Serialize.cs`, `Int128Pair.cs`) into one assembly, exactly as
  `test/cs/schematest.csproj` does. `SERIALIZE_CS` (pin `SERIALIZE_CS_PIN`, v2.2.1)
  locates it. The packet wire is bit-packed (docs/PACKET-WIRE-ALGORITHM.md). It is not
  the table wire's LEB128.
- **The error model.** Every writer raises `InvalidValue` in every build (F# is a
  refusal-in-every-build leg in docs/rulings.json write-refusal). The packet `Reader` is
  sticky, like serialize.cs's stream, and raises nothing. The table reader raises
  `Refused`. A slot that is not carried refuses `unimplemented: <slot>`.
- **The names.** A field is `ir.GoExportName` (PascalCase, C#'s spelling). A type
  keeps its schema name. A package becomes a PascalCase namespace. F# quotes any
  identifier as ``` ``name`` ```, so a keyword costs backticks and never a refusal. F#'s
  row in internal/check's reserved-word table should therefore be EMPTY. A field whose
  member would be a shell member (`MaxBytes`, `Write`, `Read`, `Encode`, `Decode`,
  `Descriptor`, `Load`, `Save`) is refused by name (`CheckNames`).
- **Compile order is the contract that lets slots land in any order.** F# compiles
  files in a listed order. The runtime order is `SchemaRuntime.fs`, `SchemaTables.fs`,
  then the 36 `runtime/slot_<slot>.fs` files in slot order, then `SchemaDispatch.fs`.
  A slot file may open only the core, and only `SchemaDispatch.fs` sees every slot.
  `fsharp.RuntimeOrder`, the emitted `runtime/Runtime.props` and
  `runtime/SchemaRuntime.fsproj` are one list, held by
  `TestRuntimeOrderIsTheEmbeddedRuntime`. Schema files compile in dependency order
  (`FileOrder`, from `ir.FileDeps`). A cycle between files is refused by name. Each
  file is `namespace rec`.
- **Slot file names keep the ID's hyphens** (`slot_p03-ranged-int.go`). The underscore
  spelling would end `slot_t14_table_unions_any_arm.go` in the GOARCH suffix `_arm`,
  and Go would build that file only on ARM.
- **Partial generation.** `Options.Partial` emits every declaration whose closure is
  carried and records the rest in `FSharpPending.txt`, naming the construct and its
  slot. A normal generation refuses the first such declaration by name. The harness
  builds partial, so a golden or a corpus row is PENDING (named) until its last slot
  lands. PENDING is never a pass.

## THE RUNTIME LAYOUT

| file | what | owner |
|---|---|---|
| `internal/codegen/fsharp/fsharp.go` | the walk, the packet shell (sealed class, `MaxBytes`, `Write`, `Read`, `Encode`, `Decode`), the table shell (class plus `Descriptor`, `Load`, `Save`), the file order, and the runtime emission | foundation |
| `internal/codegen/fsharp/registry.go` | `Registry` (`Field`, `Item`, `Decl`, `TableField`, `TableAbout`), the construct classifiers and the construct-to-slot table | foundation |
| `internal/codegen/fsharp/names.go` | names, keyword quoting, `CheckNames` | foundation |
| `internal/codegen/fsharp/slots.go` | the 36 slots, `BuildRegistry`, `Installed` | foundation |
| `internal/codegen/fsharp/slot_<slot>.go` | the slot's install. At base it is `errUnported` | the slot's card |
| `internal/codegen/fsharp/runtime/slot_<slot>.fs` | the slot's runtime install into the `Dispatch` (a `KindCodec`, a `FormCodec`, a named hook) and the module functions its generated code calls. At base it is `Error "unimplemented: <slot>"` | the slot's card |
| `internal/codegen/fsharp/slot_<slot>_test.go` | `TestSlot_FSharp_<Slot>` and `...NegativeControl` | foundation (see REMAINING 1) |
| `runtime/SchemaRuntime.fs` | `Writer`/`Reader` over serialize.cs: bits, bool, align, ranged int/int64, float32/64 (finite only), bytes, end, reject. Also `InvalidValue`, `Refused` and `Wire.encode`/`decode` | foundation |
| `runtime/SchemaTables.fs` | the table frame: LE and canonical LEB128, strict UTF-8, `LoadReport`, `TableDesc`/`FieldDesc`, `Dispatch`, THE FIRST BYTE, the form-1 frame (id table from the end, ≤ 4096, distinct, first-use order; body loop; unknown fields skipped by kind; the writer) and the form-3 header | foundation |
| `runtime/SchemaDispatch.fs` | runs every slot's install, in slot order | foundation |
| `test/fsharp/Conformance.fsproj` | the leg's harness, one console program with no test framework. It imports every `$(GeneratedDir)/*/CompileOrder.props` and globs `Ops/*.fs` and `Suites/*.fs` | foundation |

## THE HARNESS

`schemafsharp --repo <root> --serialize <serialize.cs> --generated <units dir>
[--suites ..] [--synth f] [--rows f] [--scaffold ..] [--sabotage] [--verbose]` runs these
suites:

- `serialize-vectors`: the family corpus (`<serialize.cs>/conformance/*.txt`) through the
  F# `Reader`/`Writer`. It checks values, consumed bits, a canonical rewrite, the refusal
  reason and terminality.
- `packet-goldens`: the C++-pinned goldens of `test/fsharp/packet-goldens.txt`. For each,
  it reads the golden, rewrites it byte for byte, and refuses every truncation.
- `synth`: a slot gate's synthesized twin cases (see REMAINING 1).
- `table-rows`: `testdata/conformance/tables/MANIFEST.txt` rows. A `[<TableRows>]` runner
  answers a row kind. Rows with no runner are PENDING.

Each run prints a `FAIL` line per failure, one `PENDING` line per owed construct, and
`SUITE <name> pass= fail= pending=`. It exits 1 on any failure or on an empty suite.

## REMAINING (the checklist the cards take over)

1. **The slot gates' vectors.** `slotgate_test.go` checks that the slot is installed, so
   every one of the 72 gate tests fails at base. It then fails `not wired yet`, so no
   gate can pass vacuously. Still to wire:
   - (a) the packet slots: synthesize one type per serialize twin vector, following the
     SPEC §4.3 twin table: bits/bool/uintN for p02, `intN | min, max` for p03,
     float32/float64/compressed for p04, int128/uint128/fixed for p05, `string(N)` with
     buffer N+1 for p06, an enum over [0, M] and flags/const over bits for p01. For p07
     and p08, build the twin bytes from steps through the core (`Suites/Synth.fs` already
     reads both shapes). A Go-only scaffold registers p02's codecs for p07 and p08.
   - (b) the table slots: the `instance` rows whose root closure uses the slot's
     construct and only scaffold constructs besides. That needs a scaffold for
     t01-table-scalars, in Go and F#, and a foundation `[<TableRows>]` runner for
     `instance`: load, save, compare, and refuse `wire-refused`.
   - (c) hook-based runners for the json-read/json-write, message, retain, report, block
     and cook surfaces. Each hook's name and signature must be fixed in `SchemaTables.fs`.
   - (d) `fsharprun`: a runner that copies `test/fsharp` into `t.TempDir()`, builds it
     with the pinned dotnet against `-p:GeneratedDir`, `-p:SerializeCs`, and runs it with
     a 60 s bound.
2. **The compiler backend.** Still to add:
   - `compiler/newleg.go` gets an fsharp recipe (`fs`, `//`). `schema new-leg fsharp`
     then writes `compiler/target_fsharp.go` (`//go:build schema_leg_fsharp`; it calls
     `fsharp.Generate` and lifts `refuseTables` once a table slot is installed) and
     `compiler/carries_fsharp.go`.
   - The F# row in `internal/check`'s reserved table (empty words).
   - Because tagged languages are listed, the row moves `internal/languages`' owner list
     (`ownerList`, the counts: 19 targets, 18 languages). It also moves every page
     `TestSummaryOnEveryListPage` reads. All nine wave-1 ports edit these same lines, so
     one change should add all nine rows.
   - `tools/agentsmap/catalog.go` and `make map`.
3. **The build.** Still to add: `make/fsharp.mk` (`TOOLCHAIN_LEGS += fsharp`, `DOTNET`,
   `test-fsharp`: generate the corpus units partial into `build/fsharp/units`, then build
   and run the harness), and a CLI or `go run` generator for those units. A
   `test/conformance/fsharp/harness-driver` (not `driver`, until parity) and `ci.json`
   come with it.
4. **The register.** The `fsharp` column of docs/PORTING.md waits for the
   `test/conformance/fsharp/driver` rename. The gate holds the columns to the discovered
   drivers, so a column without a driver turns `go test ./compiler` red.
5. **The measure stream** (`measure_at_least`, 12 vectors) has no slot.

## THE CARD MAP

The 36 slots of `slots.go` are p01–p08 (packet), t01–t22 (table) and f01–f06 (fixed).
Each card owns exactly its three slot files. Every table slot rides the form-1 frame in
`SchemaTables.fs`. A table slot's corpus rows also need t01's scalar kinds unless the
gate stands on the scaffold of REMAINING 1(b).
