# The table forms' frames (docs/SPEC-TABLES.md §3, §3.4; docs/PORT-GDSCRIPT.md,
# THE RUNTIME). The frame owns what every table load and save shares — the
# form byte, the Form-1 body loop with its zero terminator, the id table
# located from the end, the unknown-field skip, the Form-3 header — and
# DISPATCHES each field to the slot its descriptor names (schema_slots.gd).
# The foundation itself carries the `foundation` shapes: kind 1 (bool) and
# kinds 6..9 (the bare unsigned integers).
#
# A descriptor is the table as data, emitted by internal/codegen/gdscript
# (table.go): { "name", "id", "fixed", "fields": [fd...], "by_id": {id: i} },
# and each fd { "name", "member", "id", "kind", "slot", "default", "width" },
# plus whatever its slot's codec adds.
extends RefCounted

const Wire = preload("schema_table_wire.gd")
const _SchemaResult = preload("schema_result.gd")
const _Slots = preload("schema_slots.gd")
const _Report = preload("schema_load_report.gd")

const FORM_VARIABLE := 1
const FORM_MESSAGE := 2
const FORM_FIXED := 3


# slot_ready answers whether a slot has landed.
static func slot_ready(id: String) -> bool:
	return _Slots.slot(id).status().is_ok()


# load_form1 reads a variable-form file (form byte 1, the root body, the id
# table) into `into`, a fresh value of the descriptor's class.
static func load_form1(desc: Dictionary, bytes: PackedByteArray, into: Object, report: Variant = null) -> Variant:
	if report == null:
		report = _Report.new()
	if bytes.size() < 1:
		return _SchemaResult.refused(Wire.WIRE_DAMAGED)
	if bytes[0] != FORM_VARIABLE:
		return _SchemaResult.refused(Wire.FORM_UNKNOWN)
	# the form byte, the root's terminator and the entry count at the least
	if bytes.size() < 1 + 1 + 8:
		return _SchemaResult.refused(Wire.WIRE_DAMAGED)
	var r := Wire.Reader.new(bytes)
	r.pos = bytes.size() - 8
	var count := r.le(8)
	if count < 0 or count > (bytes.size() - 1 - 1 - 8) / 8:
		return _SchemaResult.refused(Wire.WIRE_DAMAGED)
	var first := bytes.size() - 8 - 8 * count
	r.pos = first
	for i in count:
		r.entries.append(r.le(8))
	r.pos = 1
	r.limit = first
	if not load_body(desc, r, into, report):
		return _SchemaResult.refused(r.reason)
	if r.pos != r.limit:
		return _SchemaResult.refused(Wire.WIRE_DAMAGED)
	if slot_ready("t16-table-64bit-id-vocab"):
		var strict = _Slots.slot("t16-table-64bit-id-vocab").surface("check_id_table", [r])
		if not strict.is_ok():
			return strict
	return _SchemaResult.ok(into)


# load_body reads one table body, fields then the zero reference, from r's
# position to its limit. False on a refusal, latched on r.
static func load_body(desc: Dictionary, r: Variant, into: Object, report: Variant) -> bool:
	var by_id: Dictionary = desc["by_id"]
	var fields: Array = desc["fields"]
	while true:
		var ref: int = r.leb()
		if r.failed:
			return false
		if ref == 0:
			# the terminator is the end of the body's payload
			if r.pos != r.limit:
				r.refuse(Wire.WIRE_DAMAGED)
				return false
			return true
		var id: int = r.id_of(ref)
		var kind: int = r.u8()
		if r.failed:
			return false
		if not by_id.has(id):
			if kind == Wire.K_HELD:
				r.refuse(Wire.WIRE_DAMAGED)
				return false
			r.skip(kind)
			if r.failed:
				return false
			report.unknown += 1
			continue
		var fd: Dictionary = fields[by_id[id]]
		if kind != fd["kind"]:
			if kind == Wire.K_HELD or not slot_ready("t18-table-widening-evolution"):
				r.refuse(Wire.KIND_MISMATCH if kind != Wire.K_HELD else Wire.WIRE_DAMAGED)
				return false
			if not _Slots.slot("t18-table-widening-evolution").load_field(r, fd, kind, into):
				return false
			continue
		var slot: String = fd["slot"]
		if slot == "foundation":
			if not _load_foundation(r, fd, kind, into):
				return false
		elif not _Slots.slot(slot).load_field(r, fd, kind, into):
			return false
	return true


static func _load_foundation(r: Variant, fd: Dictionary, kind: int, into: Object) -> bool:
	if kind == Wire.K_BOOL:
		var b: int = r.u8()
		if r.failed:
			return false
		if b > 1:
			r.refuse(Wire.WIRE_DAMAGED)
			return false
		into.set(fd["member"], b == 1)
		return true
	var v: int = r.le(Wire.fixed_width(kind))
	if r.failed:
		return false
	into.set(fd["member"], v)
	return true


# save_form1 writes value as a variable-form file and answers its bytes.
static func save_form1(desc: Dictionary, value: Object) -> Variant:
	if value == null:
		return _SchemaResult.invalid("%s is null" % desc["name"])
	var w := Wire.Writer.new()
	if not save_body(desc, w, value):
		return _SchemaResult.invalid(w.reason)
	var out := PackedByteArray([FORM_VARIABLE])
	out.append_array(w.out)
	var tail := Wire.Writer.new()
	for id in w.entries:
		tail.le(id, 8)
	tail.le(w.entries.size(), 8)
	out.append_array(tail.out)
	return _SchemaResult.ok(out)


# save_body writes one table body: each field in declared order (a field at
# its default elides), then the zero reference.
static func save_body(desc: Dictionary, w: Variant, value: Object) -> bool:
	for fd in desc["fields"]:
		var v: Variant = value.get(fd["member"])
		var slot: String = fd["slot"]
		if slot == "foundation":
			if not _save_foundation(w, fd, v):
				return false
		elif not _Slots.slot(slot).save_field(w, fd, v):
			return false
	w.u8(0)
	return not w.failed


static func _save_foundation(w: Variant, fd: Dictionary, v: Variant) -> bool:
	var kind: int = fd["kind"]
	if kind == Wire.K_BOOL:
		if typeof(v) != TYPE_BOOL:
			return w.misuse("%s is not a bool" % fd["name"])
		if v == fd["default"]:
			return true
		w.header(fd["id"], kind)
		w.u8(1 if v else 0)
		return true
	if typeof(v) != TYPE_INT:
		return w.misuse("%s is not an int" % fd["name"])
	var width: int = Wire.fixed_width(kind)
	if width < 8 and (v < 0 or (v >> (8 * width)) != 0):
		return w.misuse("%s = %d does not fit uint%d" % [fd["name"], v, 8 * width])
	if v == fd["default"]:
		return true
	w.header(fd["id"], kind)
	w.le(v, width)
	return true


# open_form3 reads the fixed form's header (§3, THE FIRST BYTE): the form
# byte 3, seven reserved bytes that must be zero, the eight-byte layout hash,
# the body at offset 16. It answers { "hash", "body" }.
static func open_form3(bytes: PackedByteArray) -> Variant:
	if bytes.size() < 16:
		return _SchemaResult.refused(Wire.WIRE_DAMAGED)
	if bytes[0] != FORM_FIXED:
		return _SchemaResult.refused(Wire.FORM_UNKNOWN)
	for i in range(1, 8):
		if bytes[i] != 0:
			return _SchemaResult.refused(Wire.RESERVED_NOT_ZERO)
	var r := Wire.Reader.new(bytes)
	r.pos = 8
	return _SchemaResult.ok({"hash": r.le(8), "body": 16})


# header_form3 is the sixteen header bytes a fixed-form writer puts first.
static func header_form3(hash: int) -> PackedByteArray:
	var w := Wire.Writer.new()
	w.u8(FORM_FIXED)
	w.le(0, 7)
	w.le(hash, 8)
	return w.out


# load_form3 opens the header and hands the body to slot f01.
static func load_form3(desc: Dictionary, bytes: PackedByteArray, into: Object) -> Variant:
	var h = open_form3(bytes)
	if not h.is_ok():
		return h
	return _Slots.slot("f01-fixed-form-core").surface("load", [desc, bytes, h.value, into])


static func save_form3(desc: Dictionary, value: Object) -> Variant:
	return _Slots.slot("f01-fixed-form-core").surface("save", [desc, value])
