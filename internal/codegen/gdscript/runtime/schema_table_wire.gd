# The table wire's byte primitives (docs/SPEC-TABLES.md §3; docs/PORT-GDSCRIPT.md,
# THE RUNTIME). The table wire is NOT the packet wire: it is byte-oriented,
# little-endian, unaligned, with canonical unsigned LEB128 for every
# reference, length, count and index, and one fixed-width number, the id
# table's u64 entry count.
#
# Reader is a cursor over the caller's bytes with a LIMIT that a nested body
# narrows and restores (docs/PORTING.md M1: never a sub-view). Every refusal is
# terminal and latched like the packet reader's, its first reason kept.
# Writer appends to a PackedByteArray; a length-prefixed body is opened with
# begin() and closed with end(), which writes its LEB128 length before it.
extends RefCounted

const WIRE_DAMAGED := "wire_damaged"
const KIND_MISMATCH := "kind_mismatch"
const FORM_UNKNOWN := "form_unknown"
const RESERVED_NOT_ZERO := "reserved_not_zero"
const NON_FINITE_FLOAT := "non_finite_float"

const M32 := 0xFFFFFFFF

# the kinds (§3), by name
const K_BOOL := 1
const K_I8 := 2
const K_I16 := 3
const K_I32 := 4
const K_I64 := 5
const K_U8 := 6
const K_U16 := 7
const K_U32 := 8
const K_U64 := 9
const K_F32 := 10
const K_F64 := 11
const K_STRING := 12
const K_TABLE := 13
const K_ARRAY := 14
const K_UNION := 15
const K_KEYED := 16
const K_POINTER := 17
const K_I128 := 18
const K_U128 := 19
const K_FIXED8 := 20
const K_UFIXED128 := 29
const K_ENUM := 30
const K_HELD := 31
const K_NONE := 32
const K_TIMESTAMP := 36

const _Utf8 = preload("schema_utf8.gd")


# the fixed payload width of a kind, 0 for a kind that is not fixed-width
static func fixed_width(kind: int) -> int:
	match kind:
		K_BOOL, K_I8, K_U8, 20, 25:
			return 1
		K_I16, K_U16, 21, 26:
			return 2
		K_I32, K_U32, K_F32, 22, 27:
			return 4
		K_I64, K_U64, K_F64, 23, 28, K_TIMESTAMP:
			return 8
		K_I128, K_U128, 24, K_UFIXED128:
			return 16
	return 0


class Reader:
	extends RefCounted

	var data: PackedByteArray
	var pos: int = 0
	var limit: int = 0
	var failed: bool = false
	var reason: String = ""
	# the id table, resolved once at open: entries[ref - 1] is ref's id
	var entries := PackedInt64Array()
	# the highest reference met so far (first-use order is slot t16's check)
	var max_ref: int = 0

	func _init(bytes: PackedByteArray) -> void:
		data = bytes
		limit = bytes.size()

	func refuse(why: String) -> void:
		if not failed:
			failed = true
			reason = why

	func remaining() -> int:
		return limit - pos

	# narrow bounds the reader to the next n bytes and answers the limit to
	# restore; a length past the body carrying it is damage.
	func narrow(n: int) -> int:
		var old := limit
		if n < 0 or n > limit - pos:
			refuse(WIRE_DAMAGED)
			return old
		limit = pos + n
		return old

	func restore(old: int) -> void:
		limit = old

	func u8() -> int:
		if failed:
			return 0
		if pos >= limit:
			refuse(WIRE_DAMAGED)
			return 0
		pos += 1
		return data[pos - 1]

	# le reads an n-byte little-endian unsigned value, n <= 8 (8 answers the
	# 64-bit pattern).
	func le(n: int) -> int:
		if failed:
			return 0
		if n > limit - pos:
			refuse(WIRE_DAMAGED)
			return 0
		var v := 0
		for i in n:
			v |= data[pos + i] << (8 * i)
		pos += n
		return v

	func bytes(n: int) -> PackedByteArray:
		if failed:
			return PackedByteArray()
		if n < 0 or n > limit - pos:
			refuse(WIRE_DAMAGED)
			return PackedByteArray()
		pos += n
		return data.slice(pos - n, pos)

	# leb reads a canonical unsigned LEB128 (the 64-bit pattern): at most ten
	# bytes, a tenth byte above 1 and a non-minimal spelling are damage.
	func leb() -> int:
		var v := 0
		var shift := 0
		var count := 0
		while true:
			var b := u8()
			if failed:
				return 0
			count += 1
			if count == 10 and b > 1:
				refuse(WIRE_DAMAGED)
				return 0
			v |= (b & 0x7F) << shift
			if (b & 0x80) == 0:
				if count > 1 and b == 0:
					refuse(WIRE_DAMAGED)
					return 0
				return v
			shift += 7
			if count == 10:
				refuse(WIRE_DAMAGED)
				return 0
		return v

	# id_of resolves a reference (1-based) to its id; above the entry count is
	# damage.
	func id_of(ref: int) -> int:
		if ref < 1 or ref > entries.size():
			refuse(WIRE_DAMAGED)
			return 0
		if ref > max_ref:
			max_ref = ref
		return entries[ref - 1]

	# text reads n bytes of kind-12 text: ill-formed UTF-8 or a zero byte is
	# damage (§3, ILL-FORMED TEXT).
	func text(n: int) -> PackedByteArray:
		var b := bytes(n)
		if failed:
			return b
		if _Utf8.check(b) != "":
			refuse(WIRE_DAMAGED)
		return b

	# skip steps over one payload of kind `kind` (§3, the skip row): fixed
	# widths by their width, the length-prefixed kinds by their L, a union by
	# its arm header. A kind no declaration produces is damage.
	static func _fixed_width(kind: int) -> int:
		match kind:
			K_BOOL, K_I8, K_U8, 20, 25: return 1
			K_I16, K_U16, 21, 26: return 2
			K_I32, K_U32, K_F32, 22, 27: return 4
			K_I64, K_U64, K_F64, 23, 28, K_TIMESTAMP: return 8
			K_I128, K_U128, 24, K_UFIXED128: return 16
		return 0

	func skip(kind: int) -> void:
		var w: int = _fixed_width(kind)
		if w > 0:
			if w <= 8:
				le(w)
			else:
				bytes(w)
			return
		match kind:
			K_POINTER, K_ENUM:
				leb()
			K_STRING:
				text(leb())
			K_TABLE, K_ARRAY, K_KEYED:
				bytes(leb())
			K_NONE:
				if leb() != 0:
					refuse(WIRE_DAMAGED)
			K_UNION:
				var ref := leb()
				if ref != 0:
					id_of(ref)
					var k := u8()
					var n := leb()
					var old := narrow(n)
					skip(k)
					if not failed and pos != limit:
						refuse(WIRE_DAMAGED)
					restore(old)
			_:
				refuse(WIRE_DAMAGED)


class Writer:
	extends RefCounted

	var out := PackedByteArray()
	var failed: bool = false
	var reason: String = ""
	# the id table in first-use order, and each id's reference
	var entries := PackedInt64Array()
	var _refs := {}
	var _stack: Array[PackedByteArray] = []

	func misuse(why: String) -> bool:
		if not failed:
			failed = true
			reason = "write misuse: " + why
		return false

	# ref answers id's reference, appending the id at its first use.
	func ref(id: int) -> int:
		if not _refs.has(id):
			entries.append(id)
			_refs[id] = entries.size()
		return _refs[id]

	func u8(v: int) -> void:
		out.append(v & 0xFF)

	func le(v: int, n: int) -> void:
		for i in n:
			out.append((v >> (8 * i)) & 0xFF)

	func leb(v: int) -> void:
		# v is a 64-bit pattern: shift it as unsigned
		while true:
			var b := v & 0x7F
			v = (v >> 7) & 0x01FFFFFFFFFFFFFF
			if v == 0:
				out.append(b)
				return
			out.append(b | 0x80)

	func raw(b: PackedByteArray) -> void:
		out.append_array(b)

	# header writes a field header: the id's reference and the kind byte.
	func header(id: int, kind: int) -> void:
		leb(ref(id))
		u8(kind)

	# begin opens a length-prefixed body; end closes it, writing L first.
	func begin() -> void:
		_stack.push_back(out)
		out = PackedByteArray()

	func end() -> void:
		var body := out
		out = _stack.pop_back()
		leb(body.size())
		out.append_array(body)
