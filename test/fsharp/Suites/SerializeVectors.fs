// Suites/SerializeVectors.fs — the serialize family corpus (format 2.0), the shared
// instrument for the bit layer, run through the F# runtime's own Reader and Writer
// rather than through serialize.cs directly: what it proves is the F# face.
//
// The corpus is the one serialize.cs vendors (<serialize>/conformance/*.txt), so the
// vectors are exactly the ones the C# leg's bit layer is held to. Per vector:
//   - accepted: every step reads, each stated value matches, the consumed bit count
//     matches, and a `writer canonical` vector re-emits the same bytes;
//   - refused: some step refuses, with the stated reason, and the stream is terminal
//     (no later step and no further read consumes a bit or succeeds);
//   - a step whose operation no Ops/ class carries: PENDING, naming the card.
// `measure_at_least` needs the measure stream, which no slot carries yet: the
// vectors that carry one are counted as a pending case of their own.
module Schema.FSharp.Suites.SerializeVectors

open System
open System.IO
open System.Reflection
open Schema.Runtime
open Schema.FSharp.Harness

[<NoComparison; NoEquality>]
type private Vector =
    { File: string
      mutable Name: string
      mutable Operation: string
      Params: ResizeArray<string * string>
      Steps: ResizeArray<string>
      mutable Bytes: byte[]
      mutable Refused: bool
      mutable Reason: string
      mutable Values: string[] option
      mutable Consumed: int64 option
      mutable Measure: bool
      mutable Canonical: bool
      mutable Unknown: string }

let private parseFile (path: string) : Vector list =
    let out = ResizeArray<Vector>()
    let mutable cur: Vector option = None
    let file = Path.GetFileName path
    for raw in File.ReadAllLines path do
        if raw.Length > 0 && raw.[0] = '#' then
            ()
        else
            let line = raw.Trim()
            if line.Length = 0 then
                cur <- None
            else
                let v =
                    match cur with
                    | Some v -> v
                    | None ->
                        let v =
                            { File = file; Name = ""; Operation = ""; Params = ResizeArray()
                              Steps = ResizeArray(); Bytes = [||]; Refused = false; Reason = ""
                              Values = None; Consumed = None; Measure = false; Canonical = false; Unknown = "" }
                        out.Add v
                        cur <- Some v
                        v
                let sp = line.IndexOf ' '
                let key = if sp < 0 then line else line.Substring(0, sp)
                let value = if sp < 0 then "" else line.Substring(sp + 1).Trim()
                let kv (s: string) =
                    let eq = s.IndexOf '='
                    if eq <= 0 then failwithf "%s: '%s' is not name = value" file s
                    s.Substring(0, eq).Trim(), s.Substring(eq + 1).Trim()
                match key with
                | "operation" -> v.Operation <- value
                | "name" -> v.Name <- value
                | "param" ->
                    let k, x = kv value
                    if k = "step" then v.Steps.Add x else v.Params.Add(k, x)
                | "bytes" -> v.Bytes <- parseHexBytes value
                | "expect" ->
                    if value = "refused" || value.StartsWith "refused " then
                        v.Refused <- true
                        v.Reason <- value.Substring("refused".Length).Trim()
                    else
                        let k, x = kv value
                        if k <> "value" && k <> "bits" then failwithf "%s: unknown expect kind '%s'" file k
                        v.Values <- Some(x.Split(" | ") |> Array.map (fun e -> e.Trim()))
                | "consumed" -> v.Consumed <- Some(Int64.Parse(value, invariant))
                | "measure_at_least" -> v.Measure <- true
                | "writer" ->
                    if value <> "canonical" then failwithf "%s: unknown writer mode '%s'" file value
                    v.Canonical <- true
                // a key this runner does not read fails the vector once its operation
                // is carried (runVector), and leaves a pending vector pending
                | other -> v.Unknown <- other
    List.ofSeq out

/// Each single-operation vector's parameters, in the order its step spelling takes
/// them (the sequence spelling of conformance/sequence.txt).
let private argOrder =
    dict
        [ "bits", [ "bits" ]
          "bool", []
          "align", []
          "float", []
          "double", []
          "uint128", []
          "end", []
          "int", [ "min"; "max" ]
          "int64", [ "min"; "max" ]
          "int128", [ "min"; "max" ]
          "int_relative", [ "previous" ]
          "compressed_float", [ "min"; "max"; "res" ]
          "bytes", [ "count" ]
          "string", [ "buffer_size" ]
          "wstring", [ "buffer_size" ]
          "fixed", [ "integer_bits"; "fraction_bits"; "min"; "max" ] ]

let private stepOf (text: string) =
    let w = text.Split([| ' '; '\t' |], StringSplitOptions.RemoveEmptyEntries)
    { Op = w.[0]; Args = w.[1..] }

let private steps (v: Vector) : Result<Step list, string> =
    if v.Operation = "sequence" then
        if v.Steps.Count = 0 then Error "a sequence with no steps" else Ok(v.Steps |> Seq.map stepOf |> List.ofSeq)
    else
        match argOrder.TryGetValue v.Operation with
        | false, _ -> Error(sprintf "operation '%s' is not in the format" v.Operation)
        | true, order ->
            let known = Set.ofList ("preceding_bits" :: order)
            match v.Params |> Seq.tryFind (fun (k, _) -> not (known.Contains k)) with
            | Some(k, _) -> Error(sprintf "parameter '%s' is not one %s takes" k v.Operation)
            | None ->
                let get k =
                    v.Params |> Seq.tryFind (fun (n, _) -> n = k) |> Option.map snd
                match order |> List.tryFind (fun k -> (get k).IsNone) with
                | Some k -> Error(sprintf "parameter '%s' is missing" k)
                | None ->
                    let main = { Op = v.Operation; Args = order |> List.map (get >> Option.get) |> Array.ofList }
                    match get "preceding_bits" |> Option.map int with
                    | Some n when n > 0 -> Ok [ { Op = "bits"; Args = [| string n |] }; main ]
                    | _ -> Ok [ main ]

let private codecs () =
    let found = Collections.Generic.Dictionary<string, StepCodec>()
    for t in Assembly.GetExecutingAssembly().GetTypes() do
        for a in t.GetCustomAttributes<VectorOpAttribute>() do
            for op in a.Ops do
                if found.ContainsKey op then failwithf "operation '%s' has two codecs (%s)" op t.FullName
                found.[op] <- Activator.CreateInstance t :?> StepCodec
    found

let private runVector (codec: Collections.Generic.Dictionary<string, StepCodec>) (p: Paths) (v: Vector) : Outcome =
    match steps v with
    | Error why -> Fail why
    | Ok steps ->
        match steps |> List.tryFind (fun s -> not (codec.ContainsKey s.Op)) with
        | Some s ->
            let card =
                match opCards.TryGetValue s.Op with
                | true, c -> c
                | _ -> "no card yet"
            Pending(sprintf "operation %s (%s)" s.Op card)
        | None when v.Unknown <> "" -> Fail(sprintf "the vector carries the key '%s', which this runner does not read" v.Unknown)
        | None ->
            // The negative control (--sabotage) mutates the expected bytes, so
            // every accepted case reads a wrong value, a wrong bit count or a
            // wrong canonical rewrite, and a refused case's reason moves.
            let data = if p.Sabotage then sabotage v.Bytes else v.Bytes
            let r = Reader(data)
            let got = ResizeArray<string>()
            let mutable failedAt = -1
            let mutable bitsAtFail = 0L
            let mutable terminal = true
            steps
            |> List.iteri (fun i s ->
                let before = r.BitsRead
                let value = codec.[s.Op].Read(r, s)
                got.Add value
                if failedAt >= 0 then
                    if r.Ok || r.BitsRead <> before then terminal <- false
                elif not r.Ok then
                    failedAt <- i
                    bitsAtFail <- r.BitsRead)
            if v.Refused then
                if r.Ok then
                    Fail "accepted a vector the corpus refuses"
                elif v.Reason <> "" && r.Reason <> v.Reason then
                    Fail(sprintf "refused as %s, the corpus states %s" r.Reason v.Reason)
                else
                    let before = r.BitsRead
                    r.Bits 1 |> ignore
                    if not terminal || r.Ok || r.BitsRead <> before || before <> bitsAtFail then
                        Fail "the refusal is not terminal: a later read consumed bits or succeeded"
                    else
                        Pass
            elif not r.Ok then
                Fail(sprintf "refused (%s) at step %d" r.Reason (failedAt + 1))
            else
                let pairs =
                    match v.Values with
                    | None -> []
                    | Some vs when vs.Length = got.Count -> List.init vs.Length (fun i -> i, vs.[i])
                    | Some vs when vs.Length = 1 && v.Operation <> "sequence" -> [ got.Count - 1, vs.[0] ]
                    | Some vs -> failwithf "%d values for %d steps" vs.Length got.Count
                let mismatch =
                    pairs
                    |> List.tryFind (fun (i, w) ->
                        let g = got.[i]
                        not (g = "-" && (w = "-" || w = "0")) && not (sameValue w g))
                match mismatch with
                | Some(i, w) -> Fail(sprintf "step %d decoded %s, the corpus states %s" (i + 1) got.[i] w)
                | None ->
                    match v.Consumed with
                    | Some c when c <> r.BitsRead -> Fail(sprintf "consumed %d bits, the corpus states %d" r.BitsRead c)
                    | _ when v.Canonical ->
                        let w = Writer(data.Length + 8)
                        try
                            steps |> List.iteri (fun i s -> codec.[s.Op].Write(w, s, got.[i]))
                            let out = w.Finish()
                            if out = data then Pass
                            else Fail(sprintf "the writer emitted %s, the corpus states %s" (hexSpaced out) (hexSpaced data))
                        with InvalidValue why -> Fail("the writer refused: " + why)
                    | _ -> Pass

[<Suite>]
type SerializeVectors() =
    inherit Suite()
    override _.Name = "serialize-vectors"
    override _.Run(p) =
        let results = Results()
        let dir = Path.Combine(p.Serialize, "conformance")
        let files = if Directory.Exists dir then Directory.GetFiles(dir, "*.txt") |> Array.sort else [||]
        let codec = codecs ()
        let mutable measured = 0
        for f in files do
            for v in parseFile f do
                if v.Measure then measured <- measured + 1
                let outcome =
                    try runVector codec p v
                    with e -> Fail(e.GetType().Name + ": " + e.Message)
                results.Add(Path.GetFileNameWithoutExtension f + "/" + v.Name, outcome)
        if measured > 0 then
            results.Add(
                "measure_at_least",
                Pending(sprintf "%d vectors state a measure bound; the measure stream is not carried yet (no slot: REMAINING in docs/PORT-FSHARP.md)" measured)
            )
        results
