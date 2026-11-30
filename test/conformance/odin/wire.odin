package main

// Basic wire primitives for the Odin port of mas-bandwidth/schema:
// canonical unsigned LEB128 (every length, count and index), little-endian
// fixed-width integers and floats, length-prefixed bytes, CRC-32C trailer.
// Readers refuse truncated input, non-canonical LEB128, and >64-bit overflow.

Wire_Error :: enum {
	None,
	Truncated,
	Non_Canonical_Leb128,
	Leb128_Overflow,
	Length_Overflow,
}

Reader :: struct {
	buf: []u8,
	pos: int,
}

reader_remaining :: proc(r: ^Reader) -> int {
	return len(r.buf) - r.pos
}

reader_byte :: proc(r: ^Reader) -> (u8, Wire_Error) {
	if r.pos >= len(r.buf) do return 0, .Truncated
	b := r.buf[r.pos]
	r.pos += 1
	return b, .None
}

minimal_leb_bytes :: proc(v: u64) -> int {
	n := 1
	x := v >> 7
	for x != 0 {
		n += 1
		x >>= 7
	}
	return n
}

// Canonical unsigned LEB128: minimal encoding, at most 64 bits.
reader_uleb128 :: proc(r: ^Reader) -> (u64, Wire_Error) {
	result: u64 = 0
	shift: uint = 0
	count := 0
	for {
		b, err := reader_byte(r)
		if err != .None do return 0, err
		count += 1
		if count > 10 do return 0, .Leb128_Overflow
		low := u64(b & 0x7f)
		if shift == 63 && low > 1 do return 0, .Leb128_Overflow
		result |= low << shift
		if b & 0x80 == 0 {
			if count != minimal_leb_bytes(result) do return 0, .Non_Canonical_Leb128
			return result, .None
		}
		if shift == 63 do return 0, .Leb128_Overflow
		shift += 7
		if shift > 63 do shift = 63
	}
}

reader_fixed_u32 :: proc(r: ^Reader) -> (u32, Wire_Error) {
	if reader_remaining(r) < 4 do return 0, .Truncated
	b := r.buf[r.pos:]
	r.pos += 4
	return u32(b[0]) | u32(b[1]) << 8 | u32(b[2]) << 16 | u32(b[3]) << 24, .None
}

reader_fixed_i16 :: proc(r: ^Reader) -> (i16, Wire_Error) {
	if reader_remaining(r) < 2 do return 0, .Truncated
	b := r.buf[r.pos:]
	r.pos += 2
	return i16(u16(b[0]) | u16(b[1]) << 8), .None
}

reader_fixed_f64 :: proc(r: ^Reader) -> (f64, Wire_Error) {
	if reader_remaining(r) < 8 do return 0, .Truncated
	b := r.buf[r.pos:]
	r.pos += 8
	bits := u64(b[0]) | u64(b[1]) << 8 | u64(b[2]) << 16 | u64(b[3]) << 24 |
		u64(b[4]) << 32 | u64(b[5]) << 40 | u64(b[6]) << 48 | u64(b[7]) << 56
	return transmute(f64)bits, .None
}

reader_bytes :: proc(r: ^Reader, n: int) -> ([]u8, Wire_Error) {
	if reader_remaining(r) < n do return nil, .Truncated
	s := r.buf[r.pos:r.pos + n]
	r.pos += n
	return s, .None
}

reader_length_prefixed :: proc(r: ^Reader) -> ([]u8, Wire_Error) {
	n, err := reader_uleb128(r)
	if err != .None do return nil, err
	if n > u64(max(int)) do return nil, .Length_Overflow
	return reader_bytes(r, int(n))
}

writer_uleb128 :: proc(out: ^[dynamic]u8, v: u64) {
	x := v
	for {
		b := u8(x & 0x7f)
		x >>= 7
		if x != 0 do b |= 0x80
		append(out, b)
		if x == 0 do break
	}
}

writer_fixed_u32 :: proc(out: ^[dynamic]u8, v: u32) {
	append(out, u8(v), u8(v >> 8), u8(v >> 16), u8(v >> 24))
}

writer_fixed_i16 :: proc(out: ^[dynamic]u8, v: i16) {
	u := u16(v)
	append(out, u8(u), u8(u >> 8))
}

writer_fixed_f64 :: proc(out: ^[dynamic]u8, v: f64) {
	bits := transmute(u64)v
	for i in 0..<8 do append(out, u8(bits >> uint(8 * i)))
}

writer_length_prefixed :: proc(out: ^[dynamic]u8, data: []u8) {
	writer_uleb128(out, u64(len(data)))
	append(out, ..data)
}

// CRC-32C (Castagnoli, reflected, poly 0x82F63B78).
crc32c :: proc(data: []u8) -> u32 {
	crc: u32 = 0xffff_ffff
	for b in data {
		crc ~= u32(b)
		for _ in 0..<8 {
			if crc & 1 != 0 {
				crc = (crc >> 1) ~ 0x82f6_3b78
			} else {
				crc >>= 1
			}
		}
	}
	return crc ~ 0xffff_ffff
}
