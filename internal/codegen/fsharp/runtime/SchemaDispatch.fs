// runtime/SchemaDispatch.fs — runs every slot's install, once, in slot order, and is
// compiled LAST: it is the one runtime file that sees every slot module. Generated
// table code loads and saves through SchemaDispatch.Table. A slot whose install answers
// Error is listed in Unported, and every kind or form it would carry refuses
// `unimplemented: <slot>` (SchemaTables.fs). Foundation-owned: no card edits it.
module Schema.Runtime.SchemaDispatch

open Schema.Runtime

/// Every slot's install, in slot order (docs/PORT-FSHARP.md, THE CARD MAP).
let installs: (string * (Dispatch -> Result<unit, string>)) list =
    [
      "p01-const-enum-flags", Slots.P01ConstEnumFlags.install
      "p02-int-bits", Slots.P02IntBits.install
      "p03-ranged-int", Slots.P03RangedInt.install
      "p04-floats-compressed", Slots.P04FloatsCompressed.install
      "p05-int128-fixed", Slots.P05Int128Fixed.install
      "p06-strings-bytes", Slots.P06StringsBytes.install
      "p07-packet-arrays", Slots.P07PacketArrays.install
      "p08-packet-structs-unions", Slots.P08PacketStructsUnions.install
      "t01-table-scalars", Slots.T01TableScalars.install
      "t02-table-floats", Slots.T02TableFloats.install
      "t03-table-int128-fixed", Slots.T03TableInt128Fixed.install
      "t04-table-strings-bytes", Slots.T04TableStringsBytes.install
      "t05-table-blobs", Slots.T05TableBlobs.install
      "t06-table-by-value-pointers", Slots.T06TableByValuePointers.install
      "t07-table-fixed-counted-arrays", Slots.T07TableFixedCountedArrays.install
      "t08-table-unbounded-lists", Slots.T08TableUnboundedLists.install
      "t09-table-pointer-lists", Slots.T09TablePointerLists.install
      "t10-table-keyed-arrays", Slots.T10TableKeyedArrays.install
      "t11-table-maps", Slots.T11TableMaps.install
      "t12-table-optionals", Slots.T12TableOptionals.install
      "t13-table-unions-table-arms", Slots.T13TableUnionsTableArms.install
      "t14-table-unions-any-arm", Slots.T14TableUnionsAnyArm.install
      "t15-table-packet-types", Slots.T15TablePacketTypes.install
      "t16-table-64bit-id-vocab", Slots.T16Table64bitIdVocab.install
      "t17-table-defaults-renames", Slots.T17TableDefaultsRenames.install
      "t18-table-widening-evolution", Slots.T18TableWideningEvolution.install
      "t19-table-retain-unknown", Slots.T19TableRetainUnknown.install
      "t20-table-message-form", Slots.T20TableMessageForm.install
      "t21-table-json-read", Slots.T21TableJsonRead.install
      "t22-table-json-write", Slots.T22TableJsonWrite.install
      "f01-fixed-form-core", Slots.F01FixedFormCore.install
      "f02-fixed-form-evolution", Slots.F02FixedFormEvolution.install
      "f03-block-form", Slots.F03BlockForm.install
      "f04-cook-form", Slots.F04CookForm.install
      "f05-reflection-descriptors", Slots.F05ReflectionDescriptors.install
      "f06-cards-table", Slots.F06CardsTable.install
    ]

/// The dispatch every slot installed into.
let Table: Dispatch =
    let d = Dispatch()
    for id, install in installs do
        match install d with
        | Ok() -> ()
        | Error _ -> d.Unported.Add id
    d
