// Ops/Core.fs — the family corpus's operations the core runtime carries
// (internal/codegen/fsharp/runtime/SchemaRuntime.fs): bits, bool, align, the ranged
// int and int64, float, double, bytes, end, and the two that carry no bytes of their
// own, object (composition) and reject (the caller's refusal). Every other operation
// is a card's: it adds Ops/<Operation>.fs and the runner stops reporting it pending.
module Schema.FSharp.Ops.Core

open System
open Schema.Runtime
open Schema.FSharp.Harness

let private arg (s: Step) i = s.Args.[i]
let private int32Arg (s: Step) i = int (parseInteger (arg s i))
let private int64Arg (s: Step) i = int64 (parseInteger (arg s i))

[<VectorOp("bits")>]
type Bits() =
    inherit StepCodec()
    override _.Read(r, s) = string (r.Bits(int32Arg s 0))
    override _.Write(w, s, v) = w.Bits(uint64 (parseInteger v), int32Arg s 0)

[<VectorOp("bool")>]
type Bool() =
    inherit StepCodec()
    override _.Read(r, _) = if r.Bool() then "true" else "false"
    override _.Write(w, _, v) = w.Bool((v = "true"))

[<VectorOp("align")>]
type Align() =
    inherit StepCodec()
    override _.Read(r, _) =
        r.Align()
        "-"
    override _.Write(w, _, _) = w.Align()

[<VectorOp("int")>]
type Int() =
    inherit StepCodec()
    override _.Read(r, s) = string (r.Int(int32Arg s 0, int32Arg s 1))
    override _.Write(w, s, v) = w.Int(int (parseInteger v), int32Arg s 0, int32Arg s 1)

[<VectorOp("int64")>]
type Int64() =
    inherit StepCodec()
    override _.Read(r, s) = string (r.Int64(int64Arg s 0, int64Arg s 1))
    override _.Write(w, s, v) = w.Int64(int64 (parseInteger v), int64Arg s 0, int64Arg s 1)

[<VectorOp("float")>]
type Float() =
    inherit StepCodec()
    override _.Read(r, _) = "0x" + (BitConverter.SingleToUInt32Bits(r.Float32())).ToString("X8", invariant)
    override _.Write(w, _, v) = w.Float32(BitConverter.UInt32BitsToSingle(uint32 (parseInteger v)))

[<VectorOp("double")>]
type Double() =
    inherit StepCodec()
    override _.Read(r, _) = "0x" + (BitConverter.DoubleToUInt64Bits(r.Float64())).ToString("X16", invariant)
    override _.Write(w, _, v) = w.Float64(BitConverter.UInt64BitsToDouble(uint64 (parseInteger v)))

[<VectorOp("bytes")>]
type Bytes() =
    inherit StepCodec()
    override _.Read(r, s) = hexSpaced (r.Bytes(int32Arg s 0))
    override _.Write(w, _, v) = w.Bytes(parseHexBytes v)

[<VectorOp("end")>]
type End() =
    inherit StepCodec()
    override _.Read(r, _) =
        r.End() |> ignore
        "-"
    override _.Write(_, _, _) = ()

/// `object <n>`: composition, no bytes of its own (STANDARD.md, "object"); the runner
/// runs the n steps after it in place, and a reject among them latches `rejected`.
[<VectorOp("object")>]
type Object() =
    inherit StepCodec()
    override _.Read(_, _) = "-"
    override _.Write(_, _, _) = ()

[<VectorOp("reject")>]
type Reject() =
    inherit StepCodec()
    override _.Read(r, _) =
        r.Reject()
        "-"
    override _.Write(_, _, _) = raise (InvalidValue "reject is a read-side step")
