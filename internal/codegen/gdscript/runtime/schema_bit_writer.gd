# The GDScript port's bit writer (docs/PORT-GDSCRIPT.md, THE RUNTIME; the
# format is third_party/serialize.py/STANDARD.md, format 2.0).
#
# Bits are packed least significant first into a scratch word and flushed a
# byte at a time into a PackedByteArray; finish() answers the stream, its
# final byte's unused bits zero. A value wider than 32 bits is two groups, the
# low 32 first.
#
# Writers are trusted, but a GDScript writer still refuses in every build
# (docs/PORTING.md, "Two rules every port holds"; docs/rulings.json
# write-refusal): a value outside its declaration — off its range, wider than
# its bits, a non-finite float — is refused with false, writes nothing, and
# latches `failed` with the misuse named in `reason`. Nothing throws.
#
# This file is the foundation's. A card adds an operation in a NEW runtime file
# (schema_<op>.gd) whose static functions take this writer.
extends RefCounted

const M32 := 0xFFFFFFFF
const SIGN := -9223372036854775807 - 1

var bit_index: int = 0
var failed: bool = false
var reason: String = ""
var _buf := PackedByteArray()
var _word: int = 0
var _bits: int = 0
var _scratch := PackedByteArray()


func _init() -> void:
	_scratch.resize(8)


# misuse latches the first write refusal and answers false.
func misuse(why: String) -> bool:
	if not failed:
		failed = true
		reason = "write misuse: " + why
	return false


# _put writes the low n bits of v, 0 <= n <= 32, v already masked.
func _put(v: int, n: int) -> void:
	_word |= v << _bits
	_bits += n
	bit_index += n
	while _bits >= 8:
		_buf.append(_word & 0xFF)
		_word >>= 8
		_bits -= 8


# write_bits writes the low n bits of value, 1 <= n <= 64. Below 64 bits the
# value must fit: a negative value or one with a set bit at n or above is
# refused. At 64 bits every int is a pattern, and fits.
func write_bits(value: int, n: int) -> bool:
	if failed:
		return false
	if n < 1 or n > 64:
		return misuse("bits(%d) is outside 1..64" % n)
	if n < 64 and (value < 0 or (value >> n) != 0):
		return misuse("%d does not fit in %d bits" % [value, n])
	if n <= 32:
		_put(value, n)
	else:
		_put(value & M32, 32)
		_put((value >> 32) & ((1 << (n - 32)) - 1), n - 32)
	return true


func write_bool(value: bool) -> bool:
	return write_bits(1 if value else 0, 1)


# write_align pads with zero bits to the next byte boundary; aligned already,
# it writes nothing.
func write_align() -> bool:
	if failed:
		return false
	var pad := (8 - (bit_index & 7)) & 7
	if pad != 0:
		_put(0, pad)
	return true


# write_int is the ranged 32-bit integer: value - min in bits_required(min,
# max) bits, nothing at all for a degenerate range.
func write_int(value: int, min_value: int, max_value: int) -> bool:
	if failed:
		return false
	if value < min_value or value > max_value:
		return misuse("%d is outside [%d, %d]" % [value, min_value, max_value])
	var bits := bit_length(max_value - min_value)
	if bits == 0:
		return true
	return write_bits(value - min_value, bits)


# write_int64 is the ranged 64-bit integer, the offset formed in the unsigned
# 64-bit domain.
func write_int64(value: int, min_value: int, max_value: int) -> bool:
	if failed:
		return false
	if value < min_value or value > max_value:
		return misuse("%d is outside [%d, %d]" % [value, min_value, max_value])
	var bits := bit_length(sub64(max_value, min_value))
	if bits == 0:
		return true
	return write_bits(sub64(value, min_value), bits)


# write_float_bits writes a float32's raw bits, refusing a non-finite pattern.
func write_float_bits(b: int) -> bool:
	if failed:
		return false
	if b < 0 or b > M32:
		return misuse("float32 bits 0x%x are wider than 32 bits" % b)
	if (b & 0x7F800000) == 0x7F800000:
		return misuse("float32 bits 0x%08x are not finite" % b)
	return write_bits(b, 32)


# write_float writes value as a float32. A GDScript float is a double: the
# conversion rounds to nearest float32, which is exact for every value a
# float32 field holds. A value that rounds to an infinity is refused.
func write_float(value: float) -> bool:
	if failed:
		return false
	if not is_finite(value):
		return misuse("float32 %s is not finite" % value)
	_scratch.encode_float(0, value)
	return write_float_bits(_scratch.decode_u32(0))


# write_double_bits writes a float64's raw 64 bits, low group first.
func write_double_bits(b: int) -> bool:
	if failed:
		return false
	if ((b >> 32) & 0x7FF00000) == 0x7FF00000:
		return misuse("float64 bits are not finite")
	return write_bits(b, 64)


func write_double(value: float) -> bool:
	if failed:
		return false
	if not is_finite(value):
		return misuse("float64 %s is not finite" % value)
	_scratch.encode_double(0, value)
	return write_double_bits(_scratch.decode_s64(0))


# write_bytes aligns, then writes the first count bytes of data raw.
func write_bytes(data: PackedByteArray, count: int) -> bool:
	if failed:
		return false
	if count < 0 or data.size() < count:
		return misuse("bytes(%d) from a buffer of %d" % [count, data.size()])
	write_align()
	if count > 0:
		_buf.append_array(data.slice(0, count))
		bit_index += count * 8
	return true


# finish answers the stream: every whole byte, then the partial one with its
# unused bits zero. It does not reset the writer.
func finish() -> PackedByteArray:
	var out := _buf.duplicate()
	if _bits > 0:
		out.append(_word & 0xFF)
	return out


# ---- unsigned 64-bit arithmetic, the reader's (kept here so a writer needs
# no reader) ----

static func bit_length(x: int) -> int:
	if x < 0:
		return 64
	var n := 0
	while x != 0:
		x >>= 1
		n += 1
	return n


static func add64(a: int, b: int) -> int:
	var lo := (a & M32) + (b & M32)
	var hi := ((a >> 32) & M32) + ((b >> 32) & M32) + (lo >> 32)
	return ((hi & M32) << 32) | (lo & M32)


static func sub64(a: int, b: int) -> int:
	return add64(a, add64(~b, 1))
