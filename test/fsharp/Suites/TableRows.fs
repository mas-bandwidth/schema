// Suites/TableRows.fs — the tables conformance corpus (testdata/conformance/tables/
// MANIFEST.txt, test/conformance/README.md). The F# table surface is every table card's
// (docs/PORT-FSHARP.md, THE CARD MAP); a card that answers a row kind adds a
// TableRowRunner for it under Suites/, and until then every row of the kind is PENDING.
// The leg's registration with the cross-language harness (test/conformance/fsharp/
// driver) is the conformance-leg card's, which drives the same runners.
module Schema.FSharp.Suites.TableRows

open System
open System.IO
open System.Reflection
open Schema.FSharp.Harness

/// One manifest row: its kind (the first word) and the rest of its words.
type Row = { Kind: string; Words: string[] }

/// A card's runner for the manifest rows of the kinds it names.
[<AbstractClass>]
type TableRowRunner() =
    abstract Kinds: string list
    abstract Run: Paths * Row -> Outcome

[<AttributeUsage(AttributeTargets.Class)>]
type TableRowsAttribute() =
    inherit Attribute()

/// Lines that declare rather than ask (a unit, a connection): not rows.
let private support = set [ "unit"; "connection"; "opt-in" ]

[<Suite>]
type TableRows() =
    inherit Suite()
    override _.Name = "table-rows"
    override _.Run(p) =
        let results = Results()
        let runners =
            Assembly.GetExecutingAssembly().GetTypes()
            |> Array.filter (fun t -> t.IsDefined(typeof<TableRowsAttribute>, false))
            |> Array.map (fun t -> Activator.CreateInstance t :?> TableRowRunner)
        let runnerFor kind = runners |> Array.tryFind (fun r -> List.contains kind r.Kinds)
        let lines = File.ReadAllLines(repoPath p "testdata/conformance/tables/MANIFEST.txt")
        let pending = Collections.Generic.SortedDictionary<string, int>()
        for line in lines do
            let w = line.Split([| ' '; '\t' |], StringSplitOptions.RemoveEmptyEntries)
            if w.Length > 1 && not (w.[0].StartsWith "#") && not (support.Contains w.[0]) then
                let row = { Kind = w.[0]; Words = w.[1..] }
                match runnerFor row.Kind with
                | Some r ->
                    let outcome =
                        try r.Run(p, row) with e -> Fail e.Message
                    results.Add(row.Kind + "/" + w.[1], outcome)
                | None ->
                    pending.[row.Kind] <- (match pending.TryGetValue row.Kind with | true, n -> n + 1 | _ -> 1)
        for KeyValue(kind, n) in pending do
            for i in 1 .. n do
                results.Add(sprintf "%s/#%d" kind i, Pending(sprintf "table rows of kind %s: no F# table surface carries them yet" kind))
        results
