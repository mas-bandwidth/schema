# Slot t06-table-by-value-pointers's runtime: table fields holding a table by value, and *T pointers over the flat node table
# (docs/PORT-GDSCRIPT.md, THE SLOTS; surface table).
#
# Pre-wired at the foundation and listed in runtime/schema_slots.gd: every
# hook refuses "unimplemented: t06-table-by-value-pointers" until the slot's card lands. The card
# owns this file and keeps the hook signatures below.
extends RefCounted

const _SchemaResult = preload("schema_result.gd")

const SLOT := "t06-table-by-value-pointers"


# status answers ok once the slot is implemented.
static func status() -> Variant:
	return _SchemaResult.refused("unimplemented: " + SLOT)


# vector_ops maps a serialize conformance operation this slot implements
# (third_party/serialize.py/conformance/<op>.txt) to its adapter, a
# Dictionary of Callables (test/conformance/gdscript/vectors.gd states the
# adapter contract). None at the foundation.
static func vector_ops() -> Dictionary:
	return {}


# load_field reads one table field of this slot's shape from the Form-1 reader
# r (runtime/schema_table_wire.gd) into `into`, the field described by fd
# (its descriptor entry), arriving under wire kind `kind`. False on a refusal,
# with the reason latched on r.
static func load_field(r: Variant, _fd: Dictionary, _kind: int, _into: Object) -> bool:
	r.refuse("unimplemented: " + SLOT)
	return false


# save_field writes one table field of this slot's shape (its header, kind and
# payload, or nothing when it elides) to the Form-1 writer w. False on a
# refused value, with the reason latched on w.
static func save_field(w: Variant, _fd: Dictionary, _value: Variant) -> bool:
	w.misuse("unimplemented: " + SLOT)
	return false


# surface answers a named entry point of this slot (a form's Load/Save, the
# text form, a view), by name, with its arguments.
static func surface(_name: String, _args: Array) -> Variant:
	return _SchemaResult.refused("unimplemented: " + SLOT)
