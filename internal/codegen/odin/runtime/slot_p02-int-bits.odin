package schema_runtime

// Runtime slot p02-int-bits: the int-bits surface over the foundation packet
// codec. put_value/get_value carry a bits(N) value, splitting wider than 32
// low-32 first; a bare integer rides its exact width, a signed value cast
// through its same-width unsigned first; a bool costs one bit; and a read past
// the last byte refuses as Exhausted rather than reading unowned memory.

run_p02 :: proc() -> Packet_Error {
	// bits(9), bits(33) and bits(64): the three width classes, the wider two
	// exercising the low-32-first split.
	{
		buf: [32]u8
		w := write_stream_init(buf[:])
		put_value(&w, 0x1ff, 9)
		put_value(&w, 0x1ffffffff, 33)
		put_value(&w, 0xfedcba9876543210, 64)
		flush_writer(&w)

		r := Read_Stream{data = buf[:], num_bytes = bytes_written(&w)}
		v, e := get_value(&r, 9)
		if e != .None {
			return e
		}
		if v != 0x1ff {
			return .Refused
		}
		v, e = get_value(&r, 33)
		if e != .None {
			return e
		}
		if v != 0x1ffffffff {
			return .Refused
		}
		v, e = get_value(&r, 64)
		if e != .None {
			return e
		}
		if v != 0xfedcba9876543210 {
			return .Refused
		}
		if stream_end(&r) != .None {
			return .Refused
		}
	}

	// bare int8 -1 and uint8 255: exactly N raw bits; the signed value casts
	// through its same-width unsigned first, so -1 rides as 0xff.
	{
		buf: [32]u8
		w := write_stream_init(buf[:])
		put_value(&w, u64(u8(i8(-1))), 8)
		put_value(&w, u64(u8(255)), 8)
		flush_writer(&w)

		r := Read_Stream{data = buf[:], num_bytes = bytes_written(&w)}
		v, e := get_value(&r, 8)
		if e != .None {
			return e
		}
		if i8(v) != -1 {
			return .Refused
		}
		v, e = get_value(&r, 8)
		if e != .None {
			return e
		}
		if v != 255 {
			return .Refused
		}
		if stream_end(&r) != .None {
			return .Refused
		}
	}

	// bool: one bit, then a nine-bit value right after the unaligned bit.
	{
		buf: [32]u8
		w := write_stream_init(buf[:])
		put_value(&w, 1, 1)
		put_value(&w, 0x1ff, 9)
		flush_writer(&w)

		r := Read_Stream{data = buf[:], num_bytes = bytes_written(&w)}
		v, e := get_value(&r, 1)
		if e != .None {
			return e
		}
		if v != 1 {
			return .Refused
		}
		v, e = get_value(&r, 9)
		if e != .None {
			return e
		}
		if v != 0x1ff {
			return .Refused
		}
		if stream_end(&r) != .None {
			return .Refused
		}
	}

	// exhaustion mid-field refuses: nine bits asked of an eight-bit stream.
	{
		buf: [32]u8
		w := write_stream_init(buf[:])
		put_value(&w, 0xff, 8)
		flush_writer(&w)

		r := Read_Stream{data = buf[:], num_bytes = bytes_written(&w)}
		_, e := get_value(&r, 9)
		if e != .Exhausted {
			return .Refused
		}
	}

	// truncated final byte refuses: the last 64-bit value straddles the final
	// byte, so a stream one byte short must refuse the read of that value.
	{
		buf: [32]u8
		w := write_stream_init(buf[:])
		put_value(&w, 0x1ff, 9)
		put_value(&w, 0x1ffffffff, 33)
		put_value(&w, 0xfedcba9876543210, 64)
		flush_writer(&w)

		n := bytes_written(&w)
		r := Read_Stream{data = buf[:], num_bytes = n - 1}
		_, e := get_value(&r, 9)
		if e != .None {
			return .Refused
		}
		_, e = get_value(&r, 33)
		if e != .None {
			return .Refused
		}
		_, e = get_value(&r, 64)
		if e != .Exhausted {
			return .Refused
		}
	}

	return .None
}
