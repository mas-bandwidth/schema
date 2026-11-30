// Suites/Synth.fs — a slot gate's SYNTHESIZED packet cases (internal/codegen/fsharp,
// slotgate_test.go): one generated type per case, whose wire is a classic twin
// (docs/SPEC.md §4.3, the twin table). The bytes are either the serialize family
// corpus's own (the vector the type is the twin of), or built here from the twin's
// steps through the core runtime's operations (Ops/Core.fs), which the family corpus
// proves; so no byte in a gate is hand-written.
//
// One case per line, tab separated:
//   <case> <Namespace.Type> <accept|refuse> <hex or -> <consumed bits or -> <steps or -> <values or ->
// steps are `;`-joined step spellings (conformance/sequence.txt), values ` | `-joined.
//
// An accepted case: the generated Read accepts, consumes the stated bits, the end
// check passes, and the generated Write emits the same bytes. A refused case: the
// generated Read, or the end check, refuses. --sabotage mutates every expectation.
module Schema.FSharp.Suites.Synth

open System
open System.IO
open System.Reflection
open Schema.Runtime
open Schema.FSharp.Harness

let private twinBytes (steps: string) (values: string) : byte[] =
    let codecs = Collections.Generic.Dictionary<string, StepCodec>()
    for t in Assembly.GetExecutingAssembly().GetTypes() do
        for a in t.GetCustomAttributes<VectorOpAttribute>() do
            for op in a.Ops do
                codecs.[op] <- Activator.CreateInstance t :?> StepCodec
    let steps =
        steps.Split(';', StringSplitOptions.RemoveEmptyEntries)
        |> Array.map (fun s ->
            let w = s.Split([| ' ' |], StringSplitOptions.RemoveEmptyEntries)
            { Op = w.[0]; Args = w.[1..] })
    let values = values.Split(" | ")
    if values.Length <> steps.Length then failwithf "%d values for %d twin steps" values.Length steps.Length
    let w = Writer(4096)
    Array.iteri2 (fun (i: int) (s: Step) (v: string) -> codecs.[s.Op].Write(w, s, v.Trim())) steps values
    w.Finish()

let private run (asm: Assembly) (p: Paths) (f: string[]) : Outcome =
    let typeName, verdict = f.[1], f.[2]
    let data = if f.[3] = "-" then twinBytes f.[5] f.[6] else parseHexBytes (f.[3].Replace("_", " "))
    let consumed = if f.[4] = "-" then None else Some(Int64.Parse f.[4])
    match asm.GetType typeName with
    | null -> Pending(sprintf "%s was not generated (FSharpPending.txt names why)" typeName)
    | t ->
        let read = t.GetMethod("Read", [| typeof<Reader>; t |])
        let write = t.GetMethod("Write", [| typeof<Writer>; t |])
        let maxBytes = t.GetProperty("MaxBytes", BindingFlags.Public ||| BindingFlags.Static).GetValue null :?> int
        let v = Activator.CreateInstance t
        let r = Reader(data)
        let ok = (read.Invoke(null, [| box r; v |]) :?> bool) && r.Ok
        let bits = r.BitsRead
        let ended = ok && r.End()
        let refuse = (verdict = "refuse") <> p.Sabotage
        if refuse then
            if ended then Fail "the generated reader accepted a case its twin refuses" else Pass
        elif not ok then
            Fail(sprintf "the generated reader refused (%s)" r.Reason)
        elif consumed.IsSome && consumed.Value <> bits && not p.Sabotage then
            Fail(sprintf "consumed %d bits, the twin %d" bits consumed.Value)
        elif not ended then
            Fail(sprintf "the end check refused (%s)" r.Reason)
        else
            let w = Writer(max maxBytes 1)
            try
                write.Invoke(null, [| box w; v |]) |> ignore
                let out = w.Finish()
                let want = if p.Sabotage then sabotage data else data
                if out = want then Pass
                else Fail(sprintf "read then write gave %s, the twin is %s" (hex out) (hex want))
            with :? TargetInvocationException as e ->
                Fail("the generated writer refused: " + e.InnerException.Message)

[<Suite>]
type Synth() =
    inherit Suite()
    override _.Name = "synth"
    override _.Run(p) =
        let results = Results()
        if p.Synth <> "" then
            let asm = Assembly.GetExecutingAssembly()
            for line in File.ReadAllLines p.Synth do
                if line.Length > 0 && line.[0] <> '#' then
                    let f = line.Split('\t')
                    let outcome =
                        try run asm p f
                        with e -> Fail(e.GetType().Name + ": " + e.Message)
                    results.Add(f.[0], outcome)
        results
