// Suites/PacketGoldens.fs — the C++-pinned packet (type) wire goldens, read back
// through the generated F# (test/fsharp/packet-goldens.txt names each golden and its
// type). The generated types are found by REFLECTION, by name, so this suite never
// names a construct: a golden runs the day the generator emits its type, which is the
// day the last construct its closure needs has landed, in whatever order the cards
// that carry them land. Until then it is PENDING, naming what the generator recorded
// it lacks (FSharpPending.txt, written by the partial generation the harness builds).
//
// The type contract (internal/codegen/fsharp, THE SHELL): a public parameterless
// constructor, `static member MaxBytes : int`, `static member Write : Writer * T ->
// unit` and `static member Read : Reader * T -> bool`.
module Schema.FSharp.Suites.PacketGoldens

open System
open System.IO
open System.Reflection
open Schema.Runtime
open Schema.FSharp.Harness

let private pendingReasons (generated: string) =
    Directory.GetFiles(generated, "FSharpPending.txt", SearchOption.AllDirectories)
    |> Array.collect (fun path ->
        File.ReadAllLines path
        |> Array.filter (fun l -> l.Length > 0 && l.[0] <> '#')
        |> Array.map (fun l ->
            let tab = l.IndexOf '\t'
            if tab < 0 then l, "" else l.Substring(0, tab), l.Substring(tab + 1)))
    |> Array.distinctBy fst
    |> dict

let private readInto (t: Type) (data: byte[]) (len: int) =
    let v = Activator.CreateInstance t
    let r = Reader(data, len)
    let read = t.GetMethod("Read", [| typeof<Reader>; t |])
    let ok = read.Invoke(null, [| box r; v |]) :?> bool
    v, ok && r.Ok && r.End()

let private roundTrip (t: Type) (data: byte[]) : Outcome =
    let maxBytes = t.GetProperty("MaxBytes", BindingFlags.Public ||| BindingFlags.Static)
    let write = t.GetMethod("Write", [| typeof<Writer>; t |])
    let read = t.GetMethod("Read", [| typeof<Reader>; t |])
    if isNull maxBytes || isNull write || isNull read then
        Fail(sprintf "%s does not carry the shell's MaxBytes, Write and Read" t.FullName)
    else
        let v, ok = readInto t data data.Length
        if not ok then
            Fail "the reader refused the golden"
        else
            let w = Writer(maxBytes.GetValue null :?> int)
            write.Invoke(null, [| box w; v |]) |> ignore
            let out = w.Finish()
            if out <> data then
                Fail(sprintf "read then rewrite gave %s, the golden is %s" (hex out) (hex data))
            else
                // every proper prefix is a truncation the reader must refuse
                match [ 0 .. data.Length - 1 ] |> List.tryFind (fun n -> snd (readInto t data n)) with
                | Some n -> Fail(sprintf "the reader accepted the golden cut to %d bytes" n)
                | None -> Pass

[<Suite>]
type PacketGoldens() =
    inherit Suite()
    override _.Name = "packet-goldens"
    override _.Run(p) =
        let results = Results()
        let pending = pendingReasons p.Generated
        let asm = Assembly.GetExecutingAssembly()
        for line in File.ReadAllLines(repoPath p "test/fsharp/packet-goldens.txt") do
            let line = line.Trim()
            if line.Length > 0 && line.[0] <> '#' then
                let f = line.Split([| ' '; '\t' |], StringSplitOptions.RemoveEmptyEntries)
                let golden, typeName = f.[0], f.[1]
                let outcome =
                    match asm.GetType typeName with
                    | null ->
                        let short = typeName.Substring(typeName.LastIndexOf '.' + 1)
                        match pending.TryGetValue short with
                        | true, why -> Pending why
                        | _ -> Fail(sprintf "%s was neither generated nor recorded pending" typeName)
                    | t ->
                        try roundTrip t (File.ReadAllBytes(repoPath p ("testdata/wire/" + golden + ".bin")))
                        with e -> Fail((if isNull e.InnerException then e else e.InnerException).Message)
                results.Add(golden, outcome)
        results
