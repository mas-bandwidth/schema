package schema_runtime

// The schema packet wire for the Odin port, from docs/PACKET-WIRE-ALGORITHM.md.
// No form byte, no framing, no terminator, no trailer. LSB-first bit cursor;
// reads refuse everything in every build; writes assume trusted data.

import "core:math"
import "core:unicode/utf8"

Packet_Error :: enum {
	None,
	Exhausted,
	Refused,
	Non_Finite_Float,
	Invalid_Utf8,
	Interior_Null,
	Out_Of_Range,
}

bits_required :: proc(min, max: u128) -> int {
	if min == max do return 0
	n := 0
	x := max - min
	for x != 0 {
		n += 1
		x >>= 1
	}
	return n
}

Write_Stream :: struct {
	data:         []u8, // length a multiple of 8, zeroed by init
	scratch:      u64,
	scratch_bits: int,
	bits_written: int,
	word_index:   int,
}

write_stream_init :: proc(data: []u8) -> Write_Stream {
	for i in 0..<len(data) do data[i] = 0
	return Write_Stream{data = data}
}

store_qword :: proc(w: ^Write_Stream) {
	for i in 0..<8 do w.data[w.word_index * 8 + i] = u8(w.scratch >> uint(8 * i))
}

put_bits :: proc(w: ^Write_Stream, value: u32, n: int) {
	assert(n >= 1 && n <= 32)
	w.scratch |= u64(value) << uint(w.scratch_bits)
	new_bits := w.scratch_bits + n
	if new_bits >= 64 {
		store_qword(w)
		w.word_index += 1
		w.scratch = u64(value) >> uint(64 - w.scratch_bits) if w.scratch_bits != 0 else 0
		w.scratch_bits = new_bits - 64
	} else {
		w.scratch_bits = new_bits
	}
	w.bits_written += n
}

put_value :: proc(w: ^Write_Stream, value: u64, n: int) {
	if n == 0 do return
	if n <= 32 {
		put_bits(w, u32(value), n)
	} else {
		put_bits(w, u32(value), 32)
		put_bits(w, u32(value >> 32), n - 32)
	}
}

put_groups32 :: proc(w: ^Write_Stream, value: u128, n: int) {
	placed := 0
	for placed < n {
		take := min(32, n - placed)
		put_bits(w, u32(value >> uint(placed)), take)
		placed += take
	}
}

put_ranged :: proc(w: ^Write_Stream, value, min, max: u128) {
	n := bits_required(min, max)
	if n == 0 do return
	put_groups32(w, value - min, n)
}

align_write :: proc(w: ^Write_Stream) {
	rem := w.bits_written % 8
	if rem != 0 do put_bits(w, 0, 8 - rem)
}

put_bytes :: proc(w: ^Write_Stream, src: []u8) {
	align_write(w)
	if w.scratch_bits != 0 do store_qword(w)
	byte_cursor := w.bits_written / 8
	copy(w.data[byte_cursor:], src)
	w.bits_written += 8 * len(src)
	w.word_index = w.bits_written / 64
	w.scratch_bits = w.bits_written % 64
	w.scratch = 0
	if w.scratch_bits != 0 {
		word_start := (w.bits_written / 64) * 8
		partial: u64 = 0
		for i in 0..<8 do partial |= u64(w.data[word_start + i]) << uint(8 * i)
		w.scratch = partial & ((u64(1) << uint(w.scratch_bits)) - 1)
	}
}

put_string :: proc(w: ^Write_Stream, max: u128, data: []u8) -> Packet_Error {
	for b in data do if b == 0 do return .Interior_Null
	if !utf8.valid_string(string(data)) do return .Invalid_Utf8
	put_ranged(w, u128(len(data)), 0, max)
	put_bytes(w, data)
	return .None
}

put_float32 :: proc(w: ^Write_Stream, v: f32) {
	assert(!math.is_nan(v) && !math.is_inf(v))
	put_value(w, u64(transmute(u32)v), 32)
}

put_float64 :: proc(w: ^Write_Stream, v: f64) {
	assert(!math.is_nan(v) && !math.is_inf(v))
	put_value(w, transmute(u64)v, 64)
}

flush_writer :: proc(w: ^Write_Stream) {
	if w.scratch_bits != 0 {
		store_qword(w)
		w.scratch = 0
		w.scratch_bits = 0
		w.word_index += 1
	}
}

bytes_written :: proc(w: ^Write_Stream) -> int {
	return (w.bits_written + 7) / 8
}

Read_Stream :: struct {
	data:      []u8, // allocation extends at least 8 bytes past num_bytes
	num_bytes: int,
	bits_read: int,
	failed:    bool,
}

get_bits :: proc(r: ^Read_Stream, n: int) -> (u32, Packet_Error) {
	if r.failed || r.bits_read + n > 8 * r.num_bytes {
		r.failed = true
		return 0, .Exhausted
	}
	byte_pos := r.bits_read / 8
	window: u64 = 0
	for i in 0..<8 {
		if byte_pos + i < len(r.data) do window |= u64(r.data[byte_pos + i]) << uint(8 * i)
	}
	shift := uint(r.bits_read % 8)
	mask: u64 = 0xffff_ffff if n == 32 else ((u64(1) << uint(n)) - 1)
	out := u32((window >> shift) & mask)
	r.bits_read += n
	return out, .None
}

get_value :: proc(r: ^Read_Stream, n: int) -> (u64, Packet_Error) {
	if n == 0 {
		if r.failed do return 0, .Exhausted
		return 0, .None
	}
	if n <= 32 {
		v, err := get_bits(r, n)
		return u64(v), err
	}
	lo, err1 := get_bits(r, 32)
	if err1 != .None do return 0, err1
	hi, err2 := get_bits(r, n - 32)
	if err2 != .None do return 0, err2
	return (u64(hi) << 32) | u64(lo), .None
}

get_groups32 :: proc(r: ^Read_Stream, n: int) -> (u128, Packet_Error) {
	result: u128 = 0
	placed := 0
	for placed < n {
		take := min(32, n - placed)
		v, err := get_bits(r, take)
		if err != .None do return 0, err
		result |= u128(v) << uint(placed)
		placed += take
	}
	return result, .None
}

get_ranged :: proc(r: ^Read_Stream, min, max: u128) -> (u128, Packet_Error) {
	n := bits_required(min, max)
	if n == 0 {
		if r.failed do return 0, .Exhausted
		return min, .None
	}
	offset, err := get_groups32(r, n)
	if err != .None do return 0, err
	if offset > max - min do return 0, .Refused
	return min + offset, .None
}

align_read :: proc(r: ^Read_Stream) -> Packet_Error {
	rem := r.bits_read % 8
	if rem != 0 {
		v, err := get_bits(r, 8 - rem)
		if err != .None do return err
		if v != 0 do return .Refused
	}
	return .None
}

get_bytes :: proc(r: ^Read_Stream, dst: []u8) -> Packet_Error {
	if err := align_read(r); err != .None do return err
	if len(dst) > (8 * r.num_bytes - r.bits_read) / 8 do return .Exhausted
	byte_pos := r.bits_read / 8
	copy(dst, r.data[byte_pos:])
	r.bits_read += 8 * len(dst)
	return .None
}

get_string :: proc(r: ^Read_Stream, max: u128, buf: []u8) -> ([]u8, Packet_Error) {
	len128, err := get_ranged(r, 0, max)
	if err != .None do return nil, err
	n := int(len128)
	if n > len(buf) do return nil, .Refused
	out := buf[:n]
	if err2 := get_bytes(r, out); err2 != .None do return nil, err2
	for b in out do if b == 0 do return nil, .Interior_Null
	if !utf8.valid_string(string(out)) do return nil, .Invalid_Utf8
	return out, .None
}

get_float32 :: proc(r: ^Read_Stream) -> (f32, Packet_Error) {
	bits, err := get_value(r, 32)
	if err != .None do return 0, err
	v := transmute(f32)u32(bits)
	if math.is_nan(v) || math.is_inf(v) do return 0, .Non_Finite_Float
	return v, .None
}

get_float64 :: proc(r: ^Read_Stream) -> (f64, Packet_Error) {
	bits, err := get_value(r, 64)
	if err != .None do return 0, err
	v := transmute(f64)bits
	if math.is_nan(v) || math.is_inf(v) do return 0, .Non_Finite_Float
	return v, .None
}

// END: run once after the top-level object.
stream_end :: proc(r: ^Read_Stream) -> Packet_Error {
	remaining := 8 * r.num_bytes - r.bits_read
	if remaining >= 8 do return .Refused
	if remaining == 0 do return .None
	v, err := get_bits(r, remaining)
	if err != .None do return err
	if v != 0 do return .Refused
	return .None
}

Compressed_Float :: struct {
	steps:     u32,
	wire_bits: int,
	delta:     f32,
	min, max:  f32,
}

compressed_float_init :: proc(min, max, resolution: f32) -> Compressed_Float {
	delta := max - min
	values := delta / resolution
	if values < 1 do values = 1
	if values > 4_294_967_040 do values = 4_294_967_040
	steps := u32(math.ceil(values))
	return Compressed_Float{steps = steps, wire_bits = bits_required(0, u128(steps)), delta = delta, min = min, max = max}
}

compressed_write :: proc(cf: ^Compressed_Float, w: ^Write_Stream, value: f32) -> Packet_Error {
	if math.is_nan(value) || math.is_inf(value) || value < cf.min || value > cf.max do return .Out_Of_Range
	normalized := (value - cf.min) / cf.delta
	scaled := normalized * f32(cf.steps) // rounds to f32 before +0.5, never fused
	integer := u32(math.floor(scaled + 0.5))
	if integer > cf.steps do integer = cf.steps
	put_bits(w, integer, cf.wire_bits)
	return .None
}

compressed_read :: proc(cf: ^Compressed_Float, r: ^Read_Stream) -> (f32, Packet_Error) {
	integer, err := get_bits(r, cf.wire_bits)
	if err != .None do return 0, err
	if integer > cf.steps do return 0, .Refused
	normalized := f32(integer) / f32(cf.steps)
	scaled := normalized * cf.delta // rounds to f32 before +min
	return scaled + cf.min, .None
}
