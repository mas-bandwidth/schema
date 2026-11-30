// Scaffold/T01.fs — the test-only t01-table-scalars stand-in
// (docs/PORT-FSHARP.md, REMAINING 1(b)): a KindCodec per scalar kind, installed
// into the shared Dispatch when a slot gate selects `--scaffold t01`. A table
// slot's gate generates a unit whose closure uses the slot's construct and only
// these scalar kinds besides, so the gate runs without waiting on t01's card.
//
// The kinds are the t01 ones (ir/tablekind.go, docs/SPEC-TABLES.md §3): bool
// (1), the signed and unsigned integers 8..64 (2..9), and timestamp (36), which
// rides as the int64's payload under its own kind. An enum (30) and the wide
// kinds (18..29) are the slots that carry them; this scaffold does not.
module Schema.FSharp.Scaffold.T01

open Schema.Runtime
open Schema.FSharp.Harness

let private codec (read: TableReader -> obj) (write: TableWriter -> obj -> unit) (isBirth: obj -> bool) =
    { Read = fun _ r _ -> read r
      Write = fun _ w _ v -> write w v
      IsBirth = fun _ v -> isBirth v }

let private boolCodec =
    codec (fun r -> box (r.U8() <> 0uy)) (fun w v -> w.U8(if unbox<bool> v then 1uy else 0uy)) (fun v -> not (unbox<bool> v))

let private i8Codec =
    codec (fun r -> box (sbyte (r.U8()))) (fun w v -> w.U8(byte (unbox<sbyte> v))) (fun v -> unbox<sbyte> v = 0y)

let private i16Codec =
    codec (fun r -> box (int16 (r.LE(2)))) (fun w v -> w.LE(uint64 (uint16 (unbox<int16> v)), 2)) (fun v -> unbox<int16> v = 0s)

let private i32Codec =
    codec (fun r -> box (int (r.LE(4)))) (fun w v -> w.LE(uint64 (uint32 (unbox<int> v)), 4)) (fun v -> unbox<int> v = 0)

let private i64Codec =
    codec (fun r -> box (int64 (r.LE(8)))) (fun w v -> w.LE(uint64 (unbox<int64> v), 8)) (fun v -> unbox<int64> v = 0L)

let private u8Codec =
    codec (fun r -> box (r.U8())) (fun w v -> w.U8(unbox<byte> v)) (fun v -> unbox<byte> v = 0uy)

let private u16Codec =
    codec (fun r -> box (uint16 (r.LE(2)))) (fun w v -> w.LE(uint64 (unbox<uint16> v), 2)) (fun v -> unbox<uint16> v = 0us)

let private u32Codec =
    codec (fun r -> box (uint32 (r.LE(4)))) (fun w v -> w.LE(uint64 (unbox<uint32> v), 4)) (fun v -> unbox<uint32> v = 0u)

let private u64Codec =
    codec (fun r -> box (r.LE(8))) (fun w v -> w.LE(unbox<uint64> v, 8)) (fun v -> unbox<uint64> v = 0UL)

[<Scaffold>]
type T01() =
    inherit Scaffold()
    override _.Name = "t01"
    override _.Install(d: Dispatch) =
        d.Kinds.[1] <- boolCodec
        d.Kinds.[2] <- i8Codec
        d.Kinds.[3] <- i16Codec
        d.Kinds.[4] <- i32Codec
        d.Kinds.[5] <- i64Codec
        d.Kinds.[6] <- u8Codec
        d.Kinds.[7] <- u16Codec
        d.Kinds.[8] <- u32Codec
        d.Kinds.[9] <- u64Codec
        d.Kinds.[36] <- i64Codec
