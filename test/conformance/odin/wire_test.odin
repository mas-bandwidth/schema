package main

import "core:testing"

@(test)
uleb128_round_trip_and_canonical_refusal :: proc(t: ^testing.T) {
	for v in ([?]u64{0, 1, 63, 64, 127, 128, 300, 16384, 1 << 32, max(u64)}) {
		out: [dynamic]u8
		defer delete(out)
		writer_uleb128(&out, v)
		r := Reader{buf = out[:]}
		got, err := reader_uleb128(&r)
		testing.expect(t, err == .None && got == v)
	}
	r := Reader{buf = []u8{0x81, 0x00}}
	_, err := reader_uleb128(&r)
	testing.expect(t, err == .Non_Canonical_Leb128)
	r2 := Reader{buf = []u8{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}}
	_, err2 := reader_uleb128(&r2)
	testing.expect(t, err2 == .Leb128_Overflow)
	r3 := Reader{buf = []u8{0x80}}
	_, err3 := reader_uleb128(&r3)
	testing.expect(t, err3 == .Truncated)
}

@(test)
fixed_and_length_prefixed_round_trip :: proc(t: ^testing.T) {
	out: [dynamic]u8
	defer delete(out)
	writer_fixed_u32(&out, 0xdead_beef)
	writer_fixed_i16(&out, -1234)
	writer_fixed_f64(&out, 1.5)
	writer_length_prefixed(&out, transmute([]u8)string("schema"))
	r := Reader{buf = out[:]}
	u, _ := reader_fixed_u32(&r)
	testing.expect(t, u == 0xdead_beef)
	i, _ := reader_fixed_i16(&r)
	testing.expect(t, i == -1234)
	f, _ := reader_fixed_f64(&r)
	testing.expect(t, f == 1.5)
	s, _ := reader_length_prefixed(&r)
	testing.expect(t, string(s) == "schema")
}

@(test)
crc32c_known_vector :: proc(t: ^testing.T) {
	testing.expect(t, crc32c(transmute([]u8)string("123456789")) == 0xe306_9283)
	testing.expect(t, crc32c(nil) == 0)
}
