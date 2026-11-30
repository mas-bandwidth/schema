package schema_runtime

import "core:testing"

@(test)
lsb_first_bit_packing :: proc(t: ^testing.T) {
	buf: [16]u8
	w := write_stream_init(buf[:])
	put_bits(&w, 0b101, 3)
	put_bits(&w, 0x1ff, 9)
	put_value(&w, 0xdead_beef_cafe, 48)
	flush_writer(&w)
	testing.expect(t, bytes_written(&w) == 8)
	r := Read_Stream{data = buf[:], num_bytes = 8}
	v1, _ := get_bits(&r, 3)
	testing.expect(t, v1 == 0b101)
	v2, _ := get_bits(&r, 9)
	testing.expect(t, v2 == 0x1ff)
	v3, _ := get_value(&r, 48)
	testing.expect(t, v3 == 0xdead_beef_cafe)
	testing.expect(t, stream_end(&r) == .None)
}

@(test)
ranged_degenerate_align_and_string :: proc(t: ^testing.T) {
	buf: [32]u8
	w := write_stream_init(buf[:])
	put_ranged(&w, 7, 5, 12)
	put_ranged(&w, 42, 42, 42)
	testing.expect(t, put_string(&w, 15, transmute([]u8)string("hi")) == .None)
	flush_writer(&w)
	r := Read_Stream{data = buf[:], num_bytes = bytes_written(&w)}
	v, _ := get_ranged(&r, 5, 12)
	testing.expect(t, v == 7)
	d, _ := get_ranged(&r, 42, 42)
	testing.expect(t, d == 42)
	sbuf: [16]u8
	s, _ := get_string(&r, 15, sbuf[:])
	testing.expect(t, string(s) == "hi")
	testing.expect(t, stream_end(&r) == .None)
	bad := [8]u8{0xff, 0, 0, 0, 0, 0, 0, 0}
	r2 := Read_Stream{data = bad[:], num_bytes = 8}
	_, err := get_ranged(&r2, 0, 2)
	testing.expect(t, err == .Refused)
	bad2 := [8]u8{0b1010, 0, 0, 0, 0, 0, 0, 0}
	r3 := Read_Stream{data = bad2[:], num_bytes = 8}
	_, _ = get_bits(&r3, 1)
	testing.expect(t, align_read(&r3) == .Refused)
}

@(test)
floats_and_compressed_float :: proc(t: ^testing.T) {
	buf: [16]u8
	w := write_stream_init(buf[:])
	put_float32(&w, -0.0)
	put_float64(&w, 1.5)
	flush_writer(&w)
	r := Read_Stream{data = buf[:], num_bytes = bytes_written(&w)}
	f, _ := get_float32(&r)
	testing.expect(t, transmute(u32)f == 0x8000_0000)
	d, _ := get_float64(&r)
	testing.expect(t, d == 1.5)
	nanbuf: [8]u8
	w2 := write_stream_init(nanbuf[:])
	put_value(&w2, 0x7fc0_0000, 32)
	flush_writer(&w2)
	r2 := Read_Stream{data = nanbuf[:], num_bytes = 8}
	_, err := get_float32(&r2)
	testing.expect(t, err == .Non_Finite_Float)
	cf := compressed_float_init(0.0, 1.0, 0.01)
	testing.expect(t, cf.steps == 100)
	cbuf: [8]u8
	w3 := write_stream_init(cbuf[:])
	_ = compressed_write(&cf, &w3, 0.0)
	_ = compressed_write(&cf, &w3, 1.0)
	flush_writer(&w3)
	r3 := Read_Stream{data = cbuf[:], num_bytes = bytes_written(&w3)}
	lo, _ := compressed_read(&cf, &r3)
	hi, _ := compressed_read(&cf, &r3)
	testing.expect(t, lo == 0.0 && hi == 1.0)
	testing.expect(t, compressed_write(&cf, &w3, 1.5) == .Out_Of_Range)
}
