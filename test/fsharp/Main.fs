// Main.fs — runs every [<Suite>] the assembly holds and prints the verdict.
//
// usage: schemafsharp --repo <root> --serialize <serialize.cs> --generated <dir>
//          [--suites a,b] [--synth <file>] [--rows <file|a,b>] [--scaffold a,b] [--sabotage] [--verbose]
//
// Stdout: a FAIL line per failing case, one PENDING line per distinct owed construct
// with its count (every pending case with --verbose), and one line per suite:
//   SUITE <name> pass=<n> fail=<n> pending=<n>
// Exit 1 on any failure, or on a suite that saw no case (an empty corpus proves
// nothing); pending alone is exit 0 and is never printed as a pass.
module Schema.FSharp.Main

open System
open System.Reflection
open Schema.FSharp.Harness

[<EntryPoint>]
let main argv =
    let arg name =
        match Array.tryFindIndex ((=) name) argv with
        | Some i when i + 1 < argv.Length -> argv.[i + 1]
        | _ -> failwithf "missing %s (usage: schemafsharp --repo <root> --serialize <serialize.cs> --generated <dir>)" name
    let verbose = Array.contains "--verbose" argv
    let opt name =
        match Array.tryFindIndex ((=) name) argv with
        | Some i when i + 1 < argv.Length -> argv.[i + 1]
        | _ -> ""
    let set name =
        match opt name with
        | "" -> Set.empty
        | path when IO.File.Exists path -> IO.File.ReadAllLines path |> Array.filter ((<>) "") |> Set.ofArray
        | list -> list.Split(',') |> Set.ofArray
    let paths =
        { Repo = arg "--repo"; Serialize = arg "--serialize"; Generated = arg "--generated"
          Synth = opt "--synth"; Rows = set "--rows"; Sabotage = Array.contains "--sabotage" argv
          Scaffold = set "--scaffold" }
    let only = set "--suites"
    // A slot gate names the scaffold codecs it stands on (--scaffold); install
    // the selected ones into the shared Dispatch before any suite runs. A
    // scaffold is TEST-ONLY (Scaffold/*.fs): the slot that carries the construct
    // does not need it, and a gate that names none installs none.
    let scaffolds =
        Assembly.GetExecutingAssembly().GetTypes()
        |> Array.filter (fun t -> t.IsDefined(typeof<ScaffoldAttribute>, false))
        |> Array.map (fun t -> Activator.CreateInstance t :?> Scaffold)
    for s in scaffolds do
        if paths.Scaffold.Contains s.Name then s.Install(Schema.Runtime.SchemaDispatch.Table)
    let suites =
        Assembly.GetExecutingAssembly().GetTypes()
        |> Array.filter (fun t -> t.IsDefined(typeof<SuiteAttribute>, false))
        |> Array.map (fun t -> Activator.CreateInstance t :?> Suite)
        |> Array.sortBy (fun s -> s.Name)
        |> Array.filter (fun s -> only.IsEmpty || only.Contains s.Name)
    let mutable failed = false
    for s in suites do
        let results = s.Run paths
        let mutable pass, fail, pend = 0, 0, 0
        let owed = Collections.Generic.SortedDictionary<string, int>()
        for name, outcome in results do
            match outcome with
            | Pass ->
                pass <- pass + 1
                if verbose then printfn "PASS %s %s" s.Name name
            | Fail why ->
                fail <- fail + 1
                printfn "FAIL %s %s: %s" s.Name name why
            | Pending why ->
                pend <- pend + 1
                if verbose then printfn "PENDING %s %s: %s" s.Name name why
                owed.[why] <- (match owed.TryGetValue why with | true, n -> n + 1 | _ -> 1)
        if not verbose then
            for KeyValue(why, n) in owed do
                printfn "PENDING %s x%d: %s" s.Name n why
        printfn "SUITE %s pass=%d fail=%d pending=%d" s.Name pass fail pend
        if fail > 0 then failed <- true
        if results.Count = 0 && (s.Name <> "synth" || paths.Synth <> "") then
            printfn "FAIL %s: the suite saw no case (an empty corpus proves nothing)" s.Name
            failed <- true
    if failed then 1 else 0
