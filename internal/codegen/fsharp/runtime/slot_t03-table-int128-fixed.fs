// runtime/slot_t03-table-int128-fixed.fs — slot t03-table-int128-fixed (table), the F# runtime half:
// int128, uint128 and fixed/ufixed on the variable wire.
//
// The card that carries this slot replaces install's body: it puts the slot's codecs in
// the Dispatch (a KindCodec in d.Kinds, a FormCodec in d.Forms, a named entry in
// d.Hooks) and defines the module functions the slot's generated code calls, and
// answers Ok (). It may open Schema.Runtime (SchemaRuntime.fs, SchemaTables.fs) and
// nothing else: every slot file compiles after the core and before the dispatch, and
// no slot file sees another (docs/PORT-FSHARP.md, THE RUNTIME LAYOUT).
module Schema.Runtime.Slots.T03TableInt128Fixed

open Schema.Runtime

/// Installs this slot's runtime codecs. Base: the slot is not carried yet.
let install (d: Dispatch) : Result<unit, string> =
    ignore d
    Error "unimplemented: t03-table-int128-fixed"
