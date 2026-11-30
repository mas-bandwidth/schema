// runtime/slot_t07-table-fixed-counted-arrays.fs — slot t07-table-fixed-counted-arrays (table), the F# runtime half:
// [N]T and [Min..N]T arrays (kind 14).
//
// The card that carries this slot replaces install's body: it puts the slot's codecs in
// the Dispatch (a KindCodec in d.Kinds, a FormCodec in d.Forms, a named entry in
// d.Hooks) and defines the module functions the slot's generated code calls, and
// answers Ok (). It may open Schema.Runtime (SchemaRuntime.fs, SchemaTables.fs) and
// nothing else: every slot file compiles after the core and before the dispatch, and
// no slot file sees another (docs/PORT-FSHARP.md, THE RUNTIME LAYOUT).
module Schema.Runtime.Slots.T07TableFixedCountedArrays

open Schema.Runtime

/// Installs this slot's runtime codecs. Base: the slot is not carried yet.
let install (d: Dispatch) : Result<unit, string> =
    ignore d
    Error "unimplemented: t07-table-fixed-counted-arrays"
