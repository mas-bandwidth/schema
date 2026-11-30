// Suites/TableInstance.fs — the foundation [<TableRows>] runner for the
// manifest's `instance` rows (testdata/conformance/tables/MANIFEST.txt,
// docs/PORT-FSHARP.md, REMAINING 1(b)): load the table wire, save it back, and
// require the two to agree, byte for byte. It finds the generated root type by
// REFLECTION — its static Load and Save — so the runner never names a construct:
// a root runs the day the generator emits it (the day the last construct its
// closure needs has landed, in whatever order the cards land), and until then it
// is PENDING, naming what the generator recorded it lacks.
//
// The wire form is the foundation's; the JSON text form (the same instance
// under §16) is the t21-table-json-read / t22-table-json-write pair's, added
// through their SchemaTables.fs hooks when they land.
module Schema.FSharp.Suites.TableInstance

open System
open System.IO
open System.Reflection
open Schema.Runtime
open Schema.FSharp.Harness

[<TableRows>]
type TableInstance() =
    inherit TableRowRunner()
    override _.Kinds = [ "instance" ]
    override _.Run(p, row) =
        // instance <name> <unit> <root> <wire file>
        let name, root, wire = row.Words.[0], row.Words.[2], row.Words.[3]
        let asm = Assembly.GetExecutingAssembly()
        match asm.GetTypes() |> Array.tryFind (fun t -> t.Name = root && not (isNull (t.GetMethod("Load", BindingFlags.Public ||| BindingFlags.Static)))) with
        | None -> Pending(sprintf "%s was not generated (FSharpPending.txt names why)" root)
        | Some t ->
            try
                let data = File.ReadAllBytes(repoPath p wire)
                let load = t.GetMethod("Load", [| typeof<byte[]>; typeof<LoadReport> |])
                let save = t.GetMethod("Save", [| t |])
                if isNull load || isNull save then
                    Fail(sprintf "%s does not carry the shell's Load and Save" t.FullName)
                else
                    let report = LoadReport()
                    let value = load.Invoke(null, [| box data; box report |])
                    let back = save.Invoke(null, [| value |]) :?> byte[]
                    if back = data then Pass
                    else Fail(sprintf "%s saved %s, the wire is %s" name (hex back) (hex data))
            with e ->
                let rec innermost (x: exn) =
                    if isNull x.InnerException then x else innermost x.InnerException
                match innermost e with
                | :? Refused as r -> Fail(sprintf "%s refused the wire: %s" name r.reason)
                | x -> Fail(x.GetType().Name + ": " + x.Message)
