package schema_runtime

// Runtime slot p05-int128-fixed: the 128-bit integer family and fixed point
// (docs/PACKET-WIRE-ALGORITHM.md §2.4, §3.3; SPEC.md §4.3).
//
// uint128 (bare) is 128 raw bits, low 64-bit half first. int128 is ranged: the
// offset value - min is computed in the UNSIGNED 128-bit domain, written in
// 32-bit groups from the bottom, and read back with a reject-above-span check
// — the foundation's put_ranged/get_ranged already carry the shape, so this
// slot only adds the signed<->unsigned lane. fixed(I,F)/ufixed(I,F) is the raw
// scaled integer: offset = raw - (min << F) in bitlen(max - min) + F bits
// (ZERO bits when min == max), groups from the bottom, reject above the raw
// span, never clamp.

// put_uint128 writes the bare 128-bit field: low 64-bit half, then high.
put_uint128 :: proc(w: ^Write_Stream, value: u128) {
	put_value(w, u64(value), 64)
	put_value(w, u64(value >> 64), 64)
}

// get_uint128 reads the bare 128-bit field: low half, then high.
get_uint128 :: proc(r: ^Read_Stream) -> (u128, Packet_Error) {
	lo, err1 := get_value(r, 64)
	if err1 != .None {
		return 0, err1
	}
	hi, err2 := get_value(r, 64)
	if err2 != .None {
		return 0, err2
	}
	return (u128(hi) << 64) | u128(lo), .None
}

// put_int128 writes a ranged int128: the value and bounds are converted to the
// unsigned 128-bit domain, and put_ranged writes the offset in bitlen(min,max)
// bits. Where the range fits 64 bits the bytes are identical to int64.
put_int128 :: proc(w: ^Write_Stream, value: i128, min: i128, max: i128) {
	put_ranged(w, transmute(u128)value, transmute(u128)min, transmute(u128)max)
}

// get_int128 reads a ranged int128; reject an offset above the span, never
// clamp, and hand the recovered value back in the signed domain.
get_int128 :: proc(r: ^Read_Stream, min: i128, max: i128) -> (i128, Packet_Error) {
	v, err := get_ranged(r, transmute(u128)min, transmute(u128)max)
	if err != .None {
		return 0, err
	}
	return transmute(i128)v, .None
}

// fixed_bits is the wire width of a fixed(I,F)/ufixed(I,F) field: bitlen of
// the whole-unit span plus the fraction bits, or ZERO when min == max.
fixed_bits :: proc(min, max: u128, frac_bits: int) -> int {
	n := bits_required(min, max)
	if n == 0 {
		return 0
	}
	return n + frac_bits
}

// put_fixed writes a signed fixed(I,F) field. raw is the scaled integer; the
// offset raw - (min << F) is written in fixed_bits bits. A degenerate range
// writes nothing and asserts raw == min << F.
put_fixed :: proc(w: ^Write_Stream, raw: i128, min: i128, max: i128, frac_bits: int) {
	n := bits_required(transmute(u128)min, transmute(u128)max)
	if n == 0 {
		assert(raw == min << uint(frac_bits))
		return
	}
	offset := transmute(u128)raw - transmute(u128)(min << uint(frac_bits))
	put_groups32(w, offset, n + frac_bits)
}

// get_fixed reads a signed fixed(I,F) field: read the offset, reject above the
// raw span, then raw = (min << F) + offset, computed in the unsigned domain so
// a wide raw value is exact and never sign-extended.
get_fixed :: proc(r: ^Read_Stream, min: i128, max: i128, frac_bits: int) -> (i128, Packet_Error) {
	n := bits_required(transmute(u128)min, transmute(u128)max)
	if n == 0 {
		if r.failed {
			return 0, .Exhausted
		}
		return min << uint(frac_bits), .None
	}
	offset, err := get_groups32(r, n + frac_bits)
	if err != .None {
		return 0, err
	}
	span := (transmute(u128)max - transmute(u128)min) << uint(frac_bits)
	if offset > span {
		return 0, .Refused
	}
	return transmute(i128)(transmute(u128)(min << uint(frac_bits)) + offset), .None
}

// put_ufixed writes an unsigned ufixed(I,F) field; the same wire law as fixed
// over an unsigned raw domain.
put_ufixed :: proc(w: ^Write_Stream, raw: u128, min: u128, max: u128, frac_bits: int) {
	n := bits_required(min, max)
	if n == 0 {
		assert(raw == min << uint(frac_bits))
		return
	}
	offset := raw - (min << uint(frac_bits))
	put_groups32(w, offset, n + frac_bits)
}

// get_ufixed reads an unsigned ufixed(I,F) field; reject above the raw span,
// never clamp.
get_ufixed :: proc(r: ^Read_Stream, min: u128, max: u128, frac_bits: int) -> (u128, Packet_Error) {
	n := bits_required(min, max)
	if n == 0 {
		if r.failed {
			return 0, .Exhausted
		}
		return min << uint(frac_bits), .None
	}
	offset, err := get_groups32(r, n + frac_bits)
	if err != .None {
		return 0, err
	}
	span := (max - min) << uint(frac_bits)
	if offset > span {
		return 0, .Refused
	}
	return (min << uint(frac_bits)) + offset, .None
}

// run_p05 is the slot's entry point: it exercises the 128-bit integer family
// and fixed point against the shared corpus shapes (SPEC §6.4 fixed.txt,
// int128.txt, uint128.txt) and returns .None when every case holds.
run_p05 :: proc() -> Packet_Error {
	// uint128 — the discriminating half-order pair (low half first).
	{
		buf: [16]u8
		w := write_stream_init(buf[:])
		put_uint128(&w, 1)
		flush_writer(&w)
		r := Read_Stream{data = buf[:], num_bytes = bytes_written(&w)}
		v, err := get_uint128(&r)
		if err != .None || v != 1 || stream_end(&r) != .None {
			return .Refused
		}
		if buf[0] != 1 || buf[8] != 0 {
			return .Refused
		}

		w2 := write_stream_init(buf[:])
		put_uint128(&w2, u128(1) << 64)
		flush_writer(&w2)
		r2 := Read_Stream{data = buf[:], num_bytes = bytes_written(&w2)}
		v2, err2 := get_uint128(&r2)
		if err2 != .None || v2 != u128(1) << 64 {
			return .Refused
		}
		if buf[0] != 0 || buf[8] != 1 {
			return .Refused
		}
	}

	// uint128 distinct halves: 0x0123456789ABCDEFFEDCBA9876543210, low first.
	{
		buf: [16]u8
		w := write_stream_init(buf[:])
		put_uint128(&w, (u128(0x0123456789abcdef) << 64) | u128(0xfedcba9876543210))
		flush_writer(&w)
		want := [16]u8{0x10, 0x32, 0x54, 0x76, 0x98, 0xba, 0xdc, 0xfe, 0xef, 0xcd, 0xab, 0x89, 0x67, 0x45, 0x23, 0x01}
		for i in 0..<16 {
			if buf[i] != want[i] {
				return .Refused
			}
		}
		r := Read_Stream{data = buf[:], num_bytes = 16}
		v, err := get_uint128(&r)
		if err != .None || v != (u128(0x0123456789abcdef) << 64) | u128(0xfedcba9876543210) {
			return .Refused
		}
	}

	// int128 narrow range matches int64: [0,7] -> 3 bits, value 5 -> 0x05.
	{
		buf: [8]u8
		w := write_stream_init(buf[:])
		put_int128(&w, 5, 0, 7)
		flush_writer(&w)
		if buf[0] != 5 {
			return .Refused
		}
		r := Read_Stream{data = buf[:], num_bytes = 1}
		v, err := get_int128(&r, 0, 7)
		if err != .None || v != 5 {
			return .Refused
		}
	}

	// int128 72-bit span, three groups (32+32+8): value -0x0123456789ABCDEF.
	{
		amin := -(i128(1) << 70)
		amax := i128(1) << 70
		buf: [16]u8
		w := write_stream_init(buf[:])
		put_int128(&w, -0x0123456789ABCDEF, amin, amax)
		flush_writer(&w)
		want := [16]u8{0x11, 0x32, 0x54, 0x76, 0x98, 0xba, 0xdc, 0xfe, 0x3f, 0, 0, 0, 0, 0, 0, 0}
		for i in 0..<9 {
			if buf[i] != want[i] {
				return .Refused
			}
		}
		r := Read_Stream{data = buf[:], num_bytes = 9}
		v, err := get_int128(&r, amin, amax)
		if err != .None || v != -0x0123456789ABCDEF {
			return .Refused
		}
		// offset one past the span must refuse
		bad := [16]u8{0x01, 0, 0, 0, 0, 0, 0, 0, 0x80, 0, 0, 0, 0, 0, 0, 0}
		r2 := Read_Stream{data = bad[:], num_bytes = 9}
		_, err2 := get_int128(&r2, amin, amax)
		if err2 != .Refused {
			return .Refused
		}
	}

	// fixed Q8.8 worked example: min=-100, max=100, F=8, raw=-832 -> C0 60.
	{
		buf: [8]u8
		w := write_stream_init(buf[:])
		put_fixed(&w, -832, -100, 100, 8)
		flush_writer(&w)
		if buf[0] != 0xc0 || buf[1] != 0x60 {
			return .Refused
		}
		r := Read_Stream{data = buf[:], num_bytes = 2}
		v, err := get_fixed(&r, -100, 100, 8)
		if err != .None || v != -832 {
			return .Refused
		}
		// offset one past the raw span must refuse: 0x01 C8.
		bad := [8]u8{0x01, 0xc8, 0, 0, 0, 0, 0, 0}
		r2 := Read_Stream{data = bad[:], num_bytes = 2}
		_, err2 := get_fixed(&r2, -100, 100, 8)
		if err2 != .Refused {
			return .Refused
		}
	}

	// fixed degenerate range costs ZERO bits: min == max == 7, F=16.
	{
		buf: [8]u8
		w := write_stream_init(buf[:])
		put_fixed(&w, 458752, 7, 7, 16)
		flush_writer(&w)
		if bytes_written(&w) != 0 {
			return .Refused
		}
		r := Read_Stream{data = buf[:], num_bytes = 0}
		v, err := get_fixed(&r, 7, 7, 16)
		if err != .None || v != 458752 {
			return .Refused
		}
	}

	// ufixed wide raw value fills uint64's high half (SPEC §4.3): min=0,
	// max=281474976710655, F=16, raw=(2^48-1)<<16 = 0xffffffffffff0000.
	{
		buf: [16]u8
		w := write_stream_init(buf[:])
		put_ufixed(&w, u128(281474976710655) << 16, 0, 281474976710655, 16)
		flush_writer(&w)
		r := Read_Stream{data = buf[:], num_bytes = bytes_written(&w)}
		v, err := get_ufixed(&r, 0, 281474976710655, 16)
		if err != .None || v != u128(281474976710655) << 16 {
			return .Refused
		}
	}

	// truncation mid-group must refuse (past end).
	{
		buf: [16]u8
		w := write_stream_init(buf[:])
		put_uint128(&w, 1)
		flush_writer(&w)
		r := Read_Stream{data = buf[:], num_bytes = 15}
		_, err := get_uint128(&r)
		if err == .None {
			return .Refused
		}
	}

	return .None
}
