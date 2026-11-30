# The slot dispatch table (docs/PORT-GDSCRIPT.md, THE SLOTS): every slot's
# runtime, by its ID. The Form-1 frame (schema_table_load.gd) dispatches a
# table field to the slot its descriptor names, and the conformance runner
# gathers each slot's vector_ops. Foundation-owned: a card never edits it.
extends RefCounted

const SLOTS := {
	"p01-const-enum-flags": preload("slot_p01-const-enum-flags.gd"),
	"p02-int-bits": preload("slot_p02-int-bits.gd"),
	"p03-ranged-int": preload("slot_p03-ranged-int.gd"),
	"p04-floats-compressed": preload("slot_p04-floats-compressed.gd"),
	"p05-int128-fixed": preload("slot_p05-int128-fixed.gd"),
	"p06-strings-bytes": preload("slot_p06-strings-bytes.gd"),
	"p07-packet-arrays": preload("slot_p07-packet-arrays.gd"),
	"p08-packet-structs-unions": preload("slot_p08-packet-structs-unions.gd"),
	"t01-table-scalars": preload("slot_t01-table-scalars.gd"),
	"t02-table-floats": preload("slot_t02-table-floats.gd"),
	"t03-table-int128-fixed": preload("slot_t03-table-int128-fixed.gd"),
	"t04-table-strings-bytes": preload("slot_t04-table-strings-bytes.gd"),
	"t05-table-blobs": preload("slot_t05-table-blobs.gd"),
	"t06-table-by-value-pointers": preload("slot_t06-table-by-value-pointers.gd"),
	"t07-table-fixed-counted-arrays": preload("slot_t07-table-fixed-counted-arrays.gd"),
	"t08-table-unbounded-lists": preload("slot_t08-table-unbounded-lists.gd"),
	"t09-table-pointer-lists": preload("slot_t09-table-pointer-lists.gd"),
	"t10-table-keyed-arrays": preload("slot_t10-table-keyed-arrays.gd"),
	"t11-table-maps": preload("slot_t11-table-maps.gd"),
	"t12-table-optionals": preload("slot_t12-table-optionals.gd"),
	"t13-table-unions-table-arms": preload("slot_t13-table-unions-table-arms.gd"),
	"t14-table-unions-any-arm": preload("slot_t14-table-unions-any-arm.gd"),
	"t15-table-packet-types": preload("slot_t15-table-packet-types.gd"),
	"t16-table-64bit-id-vocab": preload("slot_t16-table-64bit-id-vocab.gd"),
	"t17-table-defaults-renames": preload("slot_t17-table-defaults-renames.gd"),
	"t18-table-widening-evolution": preload("slot_t18-table-widening-evolution.gd"),
	"t19-table-retain-unknown": preload("slot_t19-table-retain-unknown.gd"),
	"t20-table-message-form": preload("slot_t20-table-message-form.gd"),
	"t21-table-json-read": preload("slot_t21-table-json-read.gd"),
	"t22-table-json-write": preload("slot_t22-table-json-write.gd"),
	"f01-fixed-form-core": preload("slot_f01-fixed-form-core.gd"),
	"f02-fixed-form-evolution": preload("slot_f02-fixed-form-evolution.gd"),
	"f03-block-form": preload("slot_f03-block-form.gd"),
	"f04-cook-form": preload("slot_f04-cook-form.gd"),
	"f05-reflection-descriptors": preload("slot_f05-reflection-descriptors.gd"),
	"f06-cards-table": preload("slot_f06-cards-table.gd"),
}


static func slot(id: String) -> Variant:
	return SLOTS.get(id)
