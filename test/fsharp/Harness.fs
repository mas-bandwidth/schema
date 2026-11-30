// Harness.fs — the protocol every suite and every vector operation shares
// (docs/PORT-FSHARP.md, THE HARNESS). A card adds a class under Ops/ or Suites/
// carrying one of the attributes below; Main finds it by reflection, so no file
// lists another and a card edits nothing it does not own.
module Schema.FSharp.Harness

open System
open System.IO
open System.Globalization
open System.Numerics
open Schema.Runtime

/// One case's ending. Pending is a construct the leg does not carry yet, named with
/// the card that owes it: counted and printed, never a pass.
type Outcome =
    | Pass
    | Fail of string
    | Pending of string

/// Where the shared corpora are, and what this run selects, from the command line.
type Paths =
    { Repo: string // the repository root: testdata/, test/fsharp/
      Serialize: string // the serialize.cs checkout: its conformance/ is the family corpus
      Generated: string // the directory of generated units the program was built with, one per subdirectory
      Synth: string // a slot gate's synthesized packet cases (Suites/Synth.fs), "" for none
      Rows: Set<string> // the manifest rows to run, by name; empty runs every row
      Sabotage: bool // the negative control: every expected answer mutated, every case must fail
      Scaffold: Set<string> } // the scaffold codecs a slot gate stands on (Scaffold/*.fs)

/// What a suite hands back: one outcome per named case.
type Results = ResizeArray<string * Outcome>

/// A suite: one shared corpus. Run answers every case the corpus holds.
[<AbstractClass>]
type Suite() =
    abstract Name: string
    abstract Run: Paths -> Results

/// Marks a Suite subclass for Main to run.
[<AttributeUsage(AttributeTargets.Class)>]
type SuiteAttribute() =
    inherit Attribute()

/// A test-only scaffold a slot gate stands on (Scaffold/*.fs): codecs the
/// generated code needs that no slot has carried yet — the t01 scalar kinds for
/// a table slot, nothing for a packet slot (its scalars ride the core). Main
/// installs the scaffolds the --scaffold selection names into the shared
/// Dispatch before the suites run.
[<AbstractClass>]
type Scaffold() =
    abstract Name: string
    abstract Install: Dispatch -> unit

/// Marks a Scaffold subclass for Main to install.
[<AttributeUsage(AttributeTargets.Class)>]
type ScaffoldAttribute() =
    inherit Attribute()

/// One manifest row (testdata/conformance/tables/MANIFEST.txt): its kind (the
/// first word) and the rest of its words.
type Row = { Kind: string; Words: string[] }

/// A card's runner for the manifest rows of the kinds it names.
[<AbstractClass>]
type TableRowRunner() =
    abstract Kinds: string list
    abstract Run: Paths * Row -> Outcome

/// Marks a TableRowRunner subclass for the table-rows suite to run.
[<AttributeUsage(AttributeTargets.Class)>]
type TableRowsAttribute() =
    inherit Attribute()

// ---------------------------------------------------------------------------------
// THE SERIALIZE FAMILY CORPUS (STANDARD.md, "The vector format"): one operation per
// step. A step's VALUE crosses the codec as the corpus spells it — decimal integers,
// true/false, 0x bit patterns for floats, spaced hex for byte runs, `-` for a step
// with no value — so one runner drives every operation and a card adds an operation
// without touching the runner.

/// One step: the operation and its arguments as the sequence spelling gives them
/// (`int -100 100` is Op "int", Args [| "-100"; "100" |]).
type Step = { Op: string; Args: string[] }

/// The F# runtime's face for one operation: read a value and spell it, or write the
/// value a spelling names. A step with no value of its own reads as "-".
[<AbstractClass>]
type StepCodec() =
    abstract Read: Reader * Step -> string
    abstract Write: Writer * Step * string -> unit

/// Marks a StepCodec subclass as the codec of the named operations.
[<AttributeUsage(AttributeTargets.Class)>]
type VectorOpAttribute([<ParamArray>] ops: string[]) =
    inherit Attribute()
    member _.Ops = ops

/// The slot that carries each operation the core runtime does not; the runner names
/// it beside a pending vector (docs/PORT-FSHARP.md, THE CARD MAP).
let opCards =
    dict
        [ "int128", "slot p05-int128-fixed"
          "uint128", "slot p05-int128-fixed"
          "fixed", "slot p05-int128-fixed"
          "compressed_float", "slot p04-floats-compressed"
          "string", "slot p06-strings-bytes"
          "int_relative", "no slot: serialize_int_relative is no schema construct" ]

// ---------------------------------------------------------------------------------
// spellings

let invariant = CultureInfo.InvariantCulture

/// A decimal or 0x-prefixed integer, any width, signed.
let parseInteger (s: string) : BigInteger =
    let s = s.Trim()
    if s.StartsWith("0x", StringComparison.OrdinalIgnoreCase) then
        BigInteger.Parse("0" + s.Substring 2, NumberStyles.AllowHexSpecifier, invariant)
    elif s.StartsWith("-0x", StringComparison.OrdinalIgnoreCase) then
        -BigInteger.Parse("0" + s.Substring 3, NumberStyles.AllowHexSpecifier, invariant)
    else
        BigInteger.Parse(s, NumberStyles.AllowLeadingSign, invariant)

let tryInteger (s: string) =
    try Some(parseInteger s) with _ -> None

/// Spaced hexadecimal byte pairs, empty for none.
let parseHexBytes (s: string) : byte[] =
    s.Split([| ' '; '\t' |], StringSplitOptions.RemoveEmptyEntries)
    |> Array.map (fun p -> Byte.Parse(p, NumberStyles.HexNumber, invariant))

let hexSpaced (b: byte[]) =
    b |> Array.map (fun x -> x.ToString("X2", invariant)) |> String.concat " "

let hex (b: byte[]) = Convert.ToHexString(b).ToLowerInvariant()

/// Two value spellings agree: the same integer however spelled, or the same text
/// ignoring case (hex byte runs and bit patterns).
let sameValue (want: string) (got: string) =
    let want = want.Trim()
    let got = got.Trim()
    match tryInteger want, tryInteger got with
    | Some a, Some b -> a = b
    | _ -> String.Equals(want, got, StringComparison.OrdinalIgnoreCase)

/// The negative control's mutation of an expected byte string: its last byte's low
/// bit flipped, or one byte where there were none.
let sabotage (b: byte[]) =
    if b.Length = 0 then [| 1uy |]
    else
        let c = Array.copy b
        c.[c.Length - 1] <- c.[c.Length - 1] ^^^ 1uy
        c

let repoPath (p: Paths) (rel: string) =
    Path.Combine(p.Repo, rel.Replace('/', Path.DirectorySeparatorChar))
