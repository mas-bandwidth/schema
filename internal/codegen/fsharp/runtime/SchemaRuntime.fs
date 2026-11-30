// SchemaRuntime.fs — the F# leg's core runtime (docs/PORT-FSHARP.md, THE RUNTIME LAYOUT).
// Emitted beside every generated unit and compiled FIRST (CompileOrder.props).
//
// The bit layer is serialize.cs, the .NET member of the serialize family (format 2.0),
// the same library the C# leg compiles against: F# runs on the same CLR, so a second
// bitpacker would be a second implementation of one wire on one runtime. This file is
// the F# face of it: the primitives EVERY construct needs and nothing more — raw bits,
// bool, align, the ranged 32- and 64-bit integer, the two IEEE floats, a byte run, the
// end check and the caller's reject. A construct with its own wire operation (fixed
// point, 128-bit integers, compressed floats, text, the relative integer, the measure
// stream) adds its own SchemaRuntime.<Construct>.fs beside this one, and nothing here
// changes when it does.
//
// THE ERROR MODEL. A write the value's contract does not allow RAISES InvalidValue, in
// every build (docs/rulings.json write-refusal: F# is a refusal-in-every-build leg). A
// read never raises on any input: the Reader is sticky, as serialize.cs's stream is —
// the first refusal latches its reason, every later read refuses and answers the zero
// of its type, and the generated Read tests Ok before any value steers control flow
// (a branch, a count, a union tag) and once at the end.
namespace Schema.Runtime

open System
open Serialize

/// A value the write contract refuses: out of range, wider than its bits, non-finite,
/// ill-formed text, or past the writer's capacity. Raised by every writer, in every
/// build (docs/rulings.json write-refusal: F# refuses in every build).
exception InvalidValue of reason: string

/// A read the wire refuses, raised by the table reader (the packet Reader is sticky
/// and raises nothing): the reason is a diagnostic, the verdict is the contract. A
/// slot the build does not carry yet refuses as `unimplemented: <slot>`.
exception Refused of reason: string

/// Why a read refused: serialize format 2.0's refusal reasons (STANDARD.md, "Refusal
/// reasons"), spelled as the shared corpus spells them. A diagnostic: the cross-language
/// contract is the verdict, never the reason.
module Reason =
    let ofError (e: SerializeError) =
        match e with
        | SerializeError.None -> "none"
        | SerializeError.PastEnd -> "past_end"
        | SerializeError.ValueOutOfRange -> "value_out_of_range"
        | SerializeError.NonzeroPadding -> "nonzero_padding"
        | SerializeError.TrailingData -> "trailing_data"
        | SerializeError.NonFiniteFloat -> "non_finite_float"
        | SerializeError.InvalidUtf8 -> "invalid_utf8"
        | SerializeError.EmbeddedNul -> "embedded_nul"
        | SerializeError.NonCanonical -> "non_canonical"
        | SerializeError.Rejected -> "rejected"
        | other -> "unknown_" + string (int other)

/// The bit writer every generated Write takes. Capacity is fixed at construction
/// (a generated type's MaxBytes), rounded up to the 8-byte granule serialize.cs's
/// qword stores need; a write past it refuses rather than growing.
[<Sealed>]
type Writer(capacityBytes: int) =
    let size = ((max capacityBytes 1) + 7) / 8 * 8
    let buffer: byte[] = Array.zeroCreate size
    let stream = WriteStream(buffer)
    let capacityBits = int64 capacityBytes * 8L

    let room (bits: int) (what: string) =
        if stream.BitsProcessed + int64 bits > capacityBits then
            raise (InvalidValue(sprintf "%s: %d bits past the writer's %d-byte capacity" what bits capacityBytes))

    /// The serialize.cs stream, for a construct whose runtime file wraps an operation
    /// this file does not (fixed point, 128-bit, compressed float, text).
    member _.Stream = stream
    member _.CapacityBytes = capacityBytes
    member _.BitsWritten = stream.BitsProcessed
    member _.Room(bits: int, what: string) = room bits what

    /// The low `bits` bits of value, bits in [1, 64]; a wider value refuses.
    member _.Bits(value: uint64, bits: int) =
        if bits < 1 || bits > 64 then
            raise (InvalidValue(sprintf "bits(%d): the width is outside [1, 64]" bits))
        if bits < 64 && (value >>> bits) <> 0UL then
            raise (InvalidValue(sprintf "bits(%d): %d does not fit" bits value))
        room bits "bits"
        let mutable v = value
        stream.SerializeBits64(&v, bits) |> ignore

    member _.Bool(value: bool) =
        room 1 "bool"
        let mutable v = value
        stream.SerializeBool(&v) |> ignore

    /// Zero padding to the next byte boundary.
    member _.Align() =
        let pad = int ((8L - stream.BitsProcessed % 8L) % 8L)
        room pad "align"
        stream.SerializeAlign() |> ignore

    /// value in [min, max], written as value - min in bits_required(min, max) bits.
    member _.Int(value: int, min: int, max: int) =
        if min > max then
            raise (InvalidValue(sprintf "int [%d, %d]: min is above max" min max))
        if value < min || value > max then
            raise (InvalidValue(sprintf "int %d is outside [%d, %d]" value min max))
        room 32 "int"
        let mutable v = value
        stream.SerializeInt(&v, min, max) |> ignore

    member _.Int64(value: int64, min: int64, max: int64) =
        if min > max then
            raise (InvalidValue(sprintf "int64 [%d, %d]: min is above max" min max))
        if value < min || value > max then
            raise (InvalidValue(sprintf "int64 %d is outside [%d, %d]" value min max))
        room 64 "int64"
        let mutable v = value
        stream.SerializeInt64(&v, min, max) |> ignore

    /// An IEEE binary32, bit exact; finite only (SPEC §4.3).
    member _.Float32(value: float32) =
        if not (Single.IsFinite value) then
            raise (InvalidValue "float32: a non-finite value cannot ride")
        room 32 "float32"
        let mutable v = value
        stream.SerializeFloat(&v) |> ignore

    /// An IEEE binary64, bit exact; finite only (SPEC §4.3).
    member _.Float64(value: float) =
        if not (Double.IsFinite value) then
            raise (InvalidValue "float64: a non-finite value cannot ride")
        room 64 "float64"
        let mutable v = value
        stream.SerializeDouble(&v) |> ignore

    /// An aligned run of exactly data.Length bytes (the align is the operation's own).
    member this.Bytes(data: byte[]) =
        this.Align()
        room (data.Length * 8) "bytes"
        stream.SerializeBytes(Span<byte>(data)) |> ignore

    /// The written bytes: the stream flushed, its final byte's unused bits zero.
    member _.Finish() : byte[] =
        stream.Flush()
        Array.sub buffer 0 (int stream.BytesProcessed)

/// The sticky bit reader every generated Read takes. No read raises on any input.
[<Sealed>]
type Reader(data: byte[], length: int) =
    let stream = ReadStream(data, length)

    new(data: byte[]) = Reader(data, data.Length)

    member _.Stream = stream
    member _.Ok = stream.Ok
    member _.Reason = Reason.ofError stream.Error
    member _.BitsRead = stream.BitsProcessed

    member _.Bits(bits: int) : uint64 =
        let mutable v = 0UL
        if stream.SerializeBits64(&v, bits) then v else 0UL

    member _.Bool() : bool =
        let mutable v = false
        if stream.SerializeBool(&v) then v else false

    member _.Align() = stream.SerializeAlign() |> ignore

    member _.Int(min: int, max: int) : int =
        let mutable v = 0
        if stream.SerializeInt(&v, min, max) then v else 0

    member _.Int64(min: int64, max: int64) : int64 =
        let mutable v = 0L
        if stream.SerializeInt64(&v, min, max) then v else 0L

    member _.Float32() : float32 =
        let mutable v = 0.0f
        if stream.SerializeFloat(&v) then v else 0.0f

    member _.Float64() : float =
        let mutable v = 0.0
        if stream.SerializeDouble(&v) then v else 0.0

    /// count bytes after the operation's own align, into a fresh array; on a refusal
    /// the array's contents are unspecified (STANDARD.md leaves a caller buffer so).
    member _.Bytes(count: int) : byte[] =
        let out: byte[] = Array.zeroCreate count
        stream.SerializeBytes(Span<byte>(out)) |> ignore
        out

    /// The object ended: the rest of its final byte is zero and no byte follows.
    member _.End() : bool = stream.SerializeEnd()

    /// The caller refuses a value whose bytes were well formed (a const that differs,
    /// a reserved run that is not zero): latches `rejected` unless a refusal already
    /// latched, and every later read refuses.
    member _.Reject() = stream.Reject() |> ignore

/// The two whole-value entry points a generated type's Encode and Decode stand on.
module Wire =
    /// Writes one value through write into a fresh writer of capacityBytes and answers
    /// the bytes; raises InvalidValue when the value's contract refuses it.
    let encode (capacityBytes: int) (write: Writer -> unit) : byte[] =
        let w = Writer(capacityBytes)
        write w
        w.Finish()

    /// Reads one whole value: read, then the end check. Answers the reason on a refusal.
    let decode (data: byte[]) (read: Reader -> bool) : Result<unit, string> =
        let r = Reader(data)
        let ok = read r && r.Ok && r.End()
        if ok then Ok() else Error(if r.Ok then "rejected" else r.Reason)
