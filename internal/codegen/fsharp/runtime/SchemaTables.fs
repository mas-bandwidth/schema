// SchemaTables.fs — the F# leg's TABLE core (docs/PORT-FSHARP.md, THE RUNTIME LAYOUT;
// docs/SPEC-TABLES.md §3). Compiled after SchemaRuntime.fs and before every slot file.
//
// What is here is the FRAME and nothing a construct owns:
//   - the byte primitives of the table wire: little-endian fixed widths, canonical
//     unsigned LEB128 (§3, "every length, count and index"), strict UTF-8 (no zero byte),
//     the IEEE-754 finite check;
//   - the descriptors the generated code hands the runtime (TableDesc, FieldDesc);
//   - LoadReport, and the two refusals (Refused on read, InvalidValue on write);
//   - THE FIRST BYTE (§3): the form byte read first, 0 and every unassigned byte refused
//     by name, form 1 framed here, forms 2 and 3 dispatched to their slots;
//   - the FORM-1 FRAME (§3): the id table read from the END (entries, then the
//     eight-byte count; at most 4096; distinct; first-use order), the root body as
//     `reference, kind, payload` to the zero reference, unknown fields skipped by kind
//     and counted, and the writer that emits the body and the id table in first-use
//     order;
//   - the FORM-3 HEADER (§3.4): the form byte, seven reserved zero bytes, the hash.
//
// Every PAYLOAD is a slot's: a kind is read and written by the KindCodec a slot's
// install puts in the Dispatch (runtime/slot_t*.fs), and a kind no slot carries refuses
// `unimplemented: <slot>` — never a silent skip of a field this build declares.
namespace Schema.Runtime

open System
open System.Collections.Generic
open System.Text

/// What a successful load reports (docs/SPEC-TABLES.md §4): diagnostics, never compared
/// across languages.
[<Sealed>]
type LoadReport() =
    member val Unknown = 0 with get, set
    member val Widened = 0 with get, set
    member val Retained = 0 with get, set
    member val RetainLost = 0 with get, set

/// The wire's kind numbers (docs/SPEC-TABLES.md §3, "The kinds are a closed set").
module Kind =
    [<Literal>]
    let Bool = 1
    [<Literal>]
    let String = 12
    [<Literal>]
    let Table = 13
    [<Literal>]
    let Array = 14
    [<Literal>]
    let Union = 15
    [<Literal>]
    let Keyed = 16
    [<Literal>]
    let Pointer = 17
    [<Literal>]
    let Enum = 30
    [<Literal>]
    let NoPayload = 32
    [<Literal>]
    let Timestamp = 36

    /// The payload width of a fixed-width kind, 0 for a framed one, -1 for no kind.
    let width (k: int) =
        match k with
        | 1 | 2 | 6 | 20 | 25 -> 1
        | 3 | 7 | 21 | 26 -> 2
        | 4 | 8 | 10 | 22 | 27 -> 4
        | 5 | 9 | 11 | 23 | 28 | 36 -> 8
        | 18 | 19 | 24 | 29 -> 16
        | 12 | 13 | 14 | 15 | 16 | 17 | 30 | 32 -> 0
        | _ -> -1

    /// The slot that carries each kind's payload (docs/PORT-FSHARP.md, THE CARD MAP).
    let slot (k: int) =
        match k with
        | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 30 | 36 -> "t01-table-scalars"
        | 10 | 11 -> "t02-table-floats"
        | 18 | 19 | 20 | 21 | 22 | 23 | 24 | 25 | 26 | 27 | 28 | 29 -> "t03-table-int128-fixed"
        | 12 -> "t04-table-strings-bytes"
        | 13 | 17 -> "t06-table-by-value-pointers"
        | 14 -> "t07-table-fixed-counted-arrays"
        | 16 -> "t10-table-keyed-arrays"
        | 15 | 32 -> "t13-table-unions-table-arms"
        | _ -> "no slot"

/// The table reader: a cursor over the caller's whole buffer, bounded by a LIMIT that
/// a nested body narrows and restores (docs/PORTING.md M1: a limit, never a sub-view).
[<Sealed; AllowNullLiteral>]
type TableReader(data: byte[], start: int, limit: int, ids: uint64[]) =
    let mutable pos = start
    let mutable lim = limit
    let mutable used = 0 // the highest reference met so far: first-use order

    member _.Data = data
    member _.Pos
        with get () = pos
        and set v = pos <- v
    member _.Limit
        with get () = lim
        and set v = lim <- v
    member _.Ids = ids
    member _.Remaining = lim - pos

    member _.Need(n: int) =
        if n < 0 || lim - pos < n then raise (Refused "wire_damaged: past the body")

    member r.U8() : byte =
        r.Need 1
        let b = data.[pos]
        pos <- pos + 1
        b

    /// n little-endian bytes as an unsigned integer, n in [1, 8].
    member r.LE(n: int) : uint64 =
        r.Need n
        let mutable v = 0UL
        for i in n - 1 .. -1 .. 0 do
            v <- (v <<< 8) ||| uint64 data.[pos + i]
        pos <- pos + n
        v

    member r.Raw(n: int) : byte[] =
        r.Need n
        let out = Array.sub data pos n
        pos <- pos + n
        out

    /// Canonical unsigned LEB128, 64 bits of capability; a non-minimal spelling, an
    /// eleventh byte or a bit past the 64th is wire_damaged (§3).
    member r.Leb() : uint64 =
        let mutable v = 0UL
        let mutable shift = 0
        let mutable fin = false
        let mutable n = 0
        while not fin do
            let b = r.U8()
            n <- n + 1
            if n > 10 || (n = 10 && b > 1uy) then raise (Refused "wire_damaged: LEB128 past 64 bits")
            v <- v ||| (uint64 (b &&& 0x7Fuy) <<< shift)
            shift <- shift + 7
            if b &&& 0x80uy = 0uy then
                fin <- true
                if b = 0uy && n > 1 then raise (Refused "wire_damaged: non-canonical LEB128")
        v

    /// A LEB128 length that must fit the rest of the body.
    member r.Length() : int =
        let l = r.Leb()
        if l > uint64 (lim - pos) then raise (Refused "wire_damaged: a length past the body")
        int l

    /// An id reference: 0 or an entry, in first-use order. Answers the id, or None for 0.
    member r.Ref() : uint64 voption =
        let k = r.Leb()
        if k = 0UL then
            ValueNone
        elif k > uint64 ids.Length then
            raise (Refused "wire_damaged: a reference above the entry count")
        else
            let k = int k
            if k > used + 1 then raise (Refused "wire_damaged: the id table is not in first-use order")
            if k > used then used <- k
            ValueSome ids.[k - 1]

    member _.Used = used

    /// Strict UTF-8 with no zero byte (§3, ill-formed text is framing-class damage).
    member r.Text(n: int) : string =
        let bytes = r.Raw n
        Utf8.decode bytes

    /// Steps over one payload of kind k by its framing alone (§3, "skipping").
    member r.Skip(k: int) =
        match k with
        | 12 | 13 | 14 | 16 -> pos <- pos + r.Length()
        | 32 ->
            if r.Length() <> 0 then raise (Refused "wire_damaged: kind 32 with a nonzero length")
        | 17 | 30 ->
            if k = 17 then r.Leb() |> ignore else r.Ref() |> ignore
        | 15 ->
            match r.Ref() with
            | ValueNone -> ()
            | ValueSome _ ->
                let ak = int (r.U8())
                if Kind.width ak < 0 then raise (Refused(sprintf "wire_damaged: arm kind %d" ak))
                pos <- pos + r.Length()
        | _ ->
            let w = Kind.width k
            if w <= 0 then raise (Refused(sprintf "wire_damaged: kind %d is not a kind this wire names" k))
            r.Need w
            pos <- pos + w

/// Strict UTF-8, shared by the packet text and the table wire.
and Utf8 =
    static member decode(bytes: byte[]) : string =
        if Array.contains 0uy bytes then raise (Refused "wire_damaged: a zero byte in text")
        try
            UTF8Encoding(false, true).GetString bytes
        with :? ArgumentException -> raise (Refused "wire_damaged: ill-formed UTF-8")

    static member encode(s: string) : byte[] =
        let bytes =
            try
                UTF8Encoding(false, true).GetBytes s
            with :? ArgumentException -> raise (InvalidValue "text: ill-formed UTF-16 (a lone surrogate)")
        if Array.contains 0uy bytes then raise (InvalidValue "text: a zero byte")
        bytes

/// The table writer: a growable buffer and the file's id table in first-use order.
[<Sealed; AllowNullLiteral>]
type TableWriter(ids: List<uint64>, index: Dictionary<uint64, int>) =
    let buf = List<byte>(64)

    new() = TableWriter(List<uint64>(), Dictionary<uint64, int>())

    member _.Ids = ids
    /// A writer for a nested body that shares this file's id table: its refs are
    /// numbered in the order the walk meets them, which is first-use order.
    member _.Nested() = TableWriter(ids, index)
    member _.Bytes = buf.ToArray()
    member _.Count = buf.Count
    member _.U8(b: byte) = buf.Add b
    member _.LE(v: uint64, n: int) =
        for i in 0 .. n - 1 do
            buf.Add(byte (v >>> (8 * i)))
    member _.Raw(b: byte[]) = buf.AddRange b
    member _.Leb(v: uint64) =
        let mutable v = v
        let mutable go = true
        while go do
            let b = byte (v &&& 0x7FUL)
            v <- v >>> 7
            if v = 0UL then
                buf.Add b
                go <- false
            else
                buf.Add(b ||| 0x80uy)
    /// The reference that names id, appending it on first use.
    member w.Ref(id: uint64) =
        match index.TryGetValue id with
        | true, k -> w.Leb(uint64 k)
        | _ ->
            ids.Add id
            index.[id] <- ids.Count
            w.Leb(uint64 ids.Count)
    /// A framed payload: its length, then its bytes.
    member w.Framed(body: TableWriter) =
        w.Leb(uint64 body.Count)
        buf.AddRange(body.Bytes)

/// One field as the generated code describes it to the runtime. Facts are the
/// declaration's own (a bound, a range, an element kind, an enum's variant ids), keyed
/// by the slot that reads them; Table names a nested or pointed-to table lazily.
[<Sealed; AllowNullLiteral>]
type FieldDesc
    (
        name: string,
        id: uint64,
        kind: int,
        get: obj -> obj,
        set: obj -> obj -> unit,
        birth: unit -> obj,
        facts: IReadOnlyDictionary<string, string>,
        table: unit -> TableDesc
    ) =
    member _.Name = name
    member _.Id = id
    member _.Kind = kind
    member _.Get = get
    member _.Set = set
    member _.Birth = birth
    member _.Facts = facts
    member _.Table = table
    member _.Fact(key: string) =
        match facts.TryGetValue key with
        | true, v -> v
        | _ -> raise (InvalidOperationException(sprintf "field %s carries no fact %s" name key))

/// One table as the generated code describes it.
and [<Sealed; AllowNullLiteral>] TableDesc(name: string, typeId: uint64, fixedClass: bool, create: unit -> obj, fields: FieldDesc[]) =
    let byId = Dictionary<uint64, FieldDesc>()
    do
        for f in fields do
            byId.[f.Id] <- f
    member _.Name = name
    member _.TypeId = typeId
    member _.Fixed = fixedClass
    member _.Create = create
    member _.Fields = fields
    member _.Field(id: uint64) =
        match byId.TryGetValue id with
        | true, f -> f
        | _ -> null

/// A kind's payload codec, put in the Dispatch by the slot that carries the kind.
[<NoEquality; NoComparison>]
type KindCodec =
    { /// Reads one payload of the field's kind at the reader's position.
      Read: Dispatch -> TableReader -> FieldDesc -> obj
      /// Writes one payload of the value.
      Write: Dispatch -> TableWriter -> FieldDesc -> obj -> unit
      /// Whether the value is the field's birth value, which the variable form elides.
      IsBirth: FieldDesc -> obj -> bool }

/// A form's whole-file codec (forms 2 and 3), put in the Dispatch by its slot.
and [<NoEquality; NoComparison>] FormCodec =
    { Load: Dispatch -> TableDesc -> byte[] -> LoadReport -> obj
      Save: Dispatch -> TableDesc -> obj -> byte[] }

/// The runtime's extension table: every slot's install writes its entries here
/// (runtime/SchemaDispatch.fs runs every install, once, in slot order). Hooks is the
/// named extension point for a slot whose seam is neither a kind nor a form (the node
/// table, retain-unknown, the text forms): its key and value type are the slot's own.
and [<Sealed>] Dispatch() =
    member val Kinds = Dictionary<int, KindCodec>()
    member val Forms = Dictionary<byte, FormCodec>()
    member val Hooks = Dictionary<string, obj>()
    /// The slots whose install answered unimplemented, in slot order.
    member val Unported = List<string>()
    member d.Kind(k: int) =
        match d.Kinds.TryGetValue k with
        | true, c -> c
        | _ -> raise (Refused("unimplemented: " + Kind.slot k))

/// THE HOOKS (docs/PORT-FSHARP.md, REMAINING 1(c)): the named seams a slot's
/// install registers into d.Hooks (a string key) or d.Forms (a form byte). The
/// key, the form byte and the value's exact signature are FIXED HERE, so a slot
/// whose seam is neither a kind nor a form owns only its three files: it
/// registers into a seam the frame already names, and never edits the frame.
/// The seams are the surfaces t18..t22 and f03..f05 ride:
///   - retain (t19): the form-1 node table, read and written around the root body;
///   - report (t18): the form-1 report counters, observed while a body is read;
///   - message (t20): the form-2 codec (a FormCodec under Forms[2uy]);
///   - json-read (t21) / json-write (t22): the JSON text form, one hook each;
///   - block (f03) / cook (f04): the two accelerators, one hook each.
module Hooks =
    [<Literal>]
    let AfterRoot = "form1.after-root"
    [<Literal>]
    let SaveAfterRoot = "form1.save-after-root"
    [<Literal>]
    let Report = "form1.report"
    [<Literal>]
    let JsonRead = "json.read"
    [<Literal>]
    let JsonWrite = "json.write"
    [<Literal>]
    let Block = "block.form"
    [<Literal>]
    let Cook = "cook.form"
    /// The form byte the message form (t20) registers under.
    [<Literal>]
    let MessageForm = 2uy

/// The node-table hooks' signatures (t19): the reader names the nodes after the
/// root body, the writer after it, both on the variable form.
type NodeReadHook = Dispatch -> TableReader -> TableDesc -> obj -> LoadReport -> unit
type NodeWriteHook = Dispatch -> TableWriter -> TableDesc -> obj -> unit

/// The report hook's signature (t18): a widening the frame met — declared kind
/// and wire kind — so the hook can count it on the LoadReport.
type ReportHook = Dispatch -> TableDesc -> FieldDesc -> int -> int -> LoadReport -> unit

/// The JSON text hooks' signatures (t21 read, t22 write): whole-file text forms.
type JsonReadHook = Dispatch -> TableDesc -> string -> obj
type JsonWriteHook = Dispatch -> TableDesc -> obj -> string

/// The accelerator hooks' signatures (f03 block, f04 cook): a whole-file image
/// loaded and saved at a root.
type BlockHook = Dispatch -> TableDesc -> byte[] -> obj
type CookHook = Dispatch -> TableDesc -> byte[] -> obj

/// THE FORM-1 FRAME and THE FIRST BYTE.
module Tables =
    /// The id table's maximum entry count (§3, kTableProbeBound).
    [<Literal>]
    let MaxEntries = 4096

    /// Reads one body — fields to the zero reference — into a fresh value of desc.
    let rec readBody (d: Dispatch) (r: TableReader) (desc: TableDesc) (report: LoadReport) : obj =
        let value = desc.Create()
        let seen = HashSet<uint64>()
        let mutable fin = false
        while not fin do
            match r.Ref() with
            | ValueNone -> fin <- true
            | ValueSome id ->
                let k = int (r.U8())
                if Kind.width k < 0 then raise (Refused(sprintf "wire_damaged: kind %d" k))
                if not (seen.Add id) then raise (Refused "wire_damaged: a field twice in one body")
                match desc.Field id with
                | null ->
                    report.Unknown <- report.Unknown + 1
                    r.Skip k
                | f when f.Kind <> k ->
                    raise (Refused(sprintf "kind_mismatch: %s.%s is kind %d, the wire carries %d" desc.Name f.Name f.Kind k))
                | f -> f.Set value ((d.Kind k).Read d r f)
        value

    /// Writes one body of value: every field that is not at its birth value, in
    /// declaration order, then the zero reference.
    let writeBody (d: Dispatch) (w: TableWriter) (desc: TableDesc) (value: obj) =
        for f in desc.Fields do
            let v = f.Get value
            let c = d.Kind f.Kind
            if not (c.IsBirth f v) then
                w.Ref f.Id
                w.U8(byte f.Kind)
                c.Write d w f v
        w.U8 0uy

    /// A form-1 file: the form byte, the root body, the id table, the count.
    let loadVariable (d: Dispatch) (desc: TableDesc) (data: byte[]) (report: LoadReport) : obj =
        if data.Length < 9 then raise (Refused "wire_damaged: shorter than the form byte and the count")
        let countAt = data.Length - 8
        let count =
            let mutable v = 0UL
            for i in 7 .. -1 .. 0 do
                v <- (v <<< 8) ||| uint64 data.[countAt + i]
            v
        if count > uint64 MaxEntries then raise (Refused "wire_damaged: the id table holds more than 4096 entries")
        let entriesAt = countAt - 8 * int count
        if entriesAt < 1 then raise (Refused "wire_damaged: the id table runs past the front of the file")
        let ids =
            Array.init (int count) (fun i ->
                let mutable v = 0UL
                for b in 7 .. -1 .. 0 do
                    v <- (v <<< 8) ||| uint64 data.[entriesAt + 8 * i + b]
                v)
        if (HashSet<uint64>(ids)).Count <> ids.Length then raise (Refused "wire_damaged: an id twice in the table")
        let r = TableReader(data, 1, entriesAt, ids)
        let root = readBody d r desc report
        match d.Hooks.TryGetValue Hooks.AfterRoot with
        | true, (:? NodeReadHook as nodes) -> nodes d r desc root report
        | _ -> ()
        if r.Pos <> entriesAt then raise (Refused "wire_damaged: bytes between the body and the id table")
        if r.Used <> ids.Length then raise (Refused "wire_damaged: an id-table entry no reference names")
        root

    let saveVariable (d: Dispatch) (desc: TableDesc) (value: obj) : byte[] =
        let w = TableWriter()
        w.U8 1uy
        writeBody d w desc value
        match d.Hooks.TryGetValue Hooks.SaveAfterRoot with
        | true, (:? NodeWriteHook as nodes) -> nodes d w desc value
        | _ -> ()
        for id in List.ofSeq w.Ids do
            w.LE(id, 8)
        w.LE(uint64 w.Ids.Count, 8)
        w.Bytes

    /// THE FORM-3 HEADER (§3, THE FIRST BYTE): form byte, seven reserved zero bytes,
    /// the eight-byte hash. Answers the hash; the body starts at 16.
    let readHeader (data: byte[]) (form: byte) : uint64 =
        if data.Length < 16 then raise (Refused "wire_damaged: shorter than the 16-byte header")
        if data.[0] <> form then raise (Refused(sprintf "wire_damaged: form byte %d, not %d" data.[0] form))
        for i in 1..7 do
            if data.[i] <> 0uy then raise (Refused "wire_damaged: reserved_not_zero")
        let mutable h = 0UL
        for i in 15 .. -1 .. 8 do
            h <- (h <<< 8) ||| uint64 data.[i]
        h

    let writeHeader (w: TableWriter) (form: byte) (hash: uint64) =
        w.U8 form
        for _ in 1..7 do
            w.U8 0uy
        w.LE(hash, 8)

    let private form (d: Dispatch) (b: byte) (slot: string) =
        match d.Forms.TryGetValue b with
        | true, c -> c
        | _ -> raise (Refused("unimplemented: " + slot))

    /// Loads one file at desc's root: THE FIRST BYTE first (§3), then the form.
    let load (d: Dispatch) (desc: TableDesc) (data: byte[]) (report: LoadReport) : obj =
        if data.Length = 0 then raise (Refused "wire_damaged: no form byte")
        match data.[0] with
        | 1uy when not desc.Fixed -> loadVariable d desc data report
        | 1uy -> raise (Refused "previous_form: a form-1 file at a fixed root")
        | 2uy -> raise (Refused "message_form_as_file")
        | 3uy when desc.Fixed -> (form d 3uy "f01-fixed-form-core").Load d desc data report
        | 3uy -> raise (Refused "wrong_form: a form-3 file at a variable root")
        | b -> raise (Refused(sprintf "newer_form: form byte %d is not one this build carries" b))

    /// Saves value in its root's own form: form 3 for a fixed table, else form 1.
    let save (d: Dispatch) (desc: TableDesc) (value: obj) : byte[] =
        if desc.Fixed then (form d 3uy "f01-fixed-form-core").Save d desc value
        else saveVariable d desc value
