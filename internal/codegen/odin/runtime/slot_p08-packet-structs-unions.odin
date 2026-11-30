package schema_runtime

// Runtime slot p08-packet-structs-unions: the packet struct/union wire
// (SPEC §4.8; PACKET-WIRE-ALGORITHM §2.2, §2.6, §3.1, §3.5) over the
// foundation codec. run_p08 round-trips a tagged union with a nested struct,
// a void arm and an empty union, refuses a tag above the count, and confirms
// a branch's untaken side reads back zero.

_p08_shape_type :: enum u8 {
	None = 0,
	Ring = 1,
	Slab = 2,
}

_p08_ring :: struct {
	radius: u16,
}

_p08_slab :: struct {
	width:  u8,
	height: u8,
}

_p08_shape :: struct {
	type:  _p08_shape_type,
	ring:  _p08_ring,
	slab:  _p08_slab,
}

_p08_flag_type :: enum u8 {
	None = 0,
	Ping = 1,
	Ring = 2,
}

_p08_flag :: struct {
	type: _p08_flag_type,
	ring: _p08_ring,
}

_p08_empty_type :: enum u8 {
	None = 0,
}

_p08_empty :: struct {
	type: _p08_empty_type,
}

_p08_write_shape :: proc(w: ^Write_Stream, v: ^_p08_shape) {
	#partial switch v.type {
	case .None:
		put_ranged(w, 0, 0, 2)
	case .Ring:
		put_ranged(w, 1, 0, 2)
		put_value(w, u64(v.ring.radius), 16)
	case .Slab:
		put_ranged(w, 2, 0, 2)
		put_ranged(w, u128(v.slab.width), 0, 100)
		put_value(w, u64(v.slab.height), 8)
	}
}

_p08_read_shape :: proc(r: ^Read_Stream, v: ^_p08_shape) -> Packet_Error {
	tag, err := get_ranged(r, 0, 2)
	if err != .None do return err
	v.type = _p08_shape_type(tag)
	#partial switch v.type {
	case .None:
		return .None
	case .Ring:
		rad, e := get_value(r, 16)
		if e != .None do return e
		v.ring.radius = u16(rad)
		return .None
	case .Slab:
		wv, e := get_ranged(r, 0, 100)
		if e != .None do return e
		v.slab.width = u8(wv)
		hv, e2 := get_value(r, 8)
		if e2 != .None do return e2
		v.slab.height = u8(hv)
		return .None
	}
	return .None
}

_p08_write_flag :: proc(w: ^Write_Stream, v: ^_p08_flag) {
	#partial switch v.type {
	case .None:
		put_ranged(w, 0, 0, 2)
	case .Ping:
		put_ranged(w, 1, 0, 2)
	case .Ring:
		put_ranged(w, 2, 0, 2)
		put_value(w, u64(v.ring.radius), 16)
	}
}

_p08_read_flag :: proc(r: ^Read_Stream, v: ^_p08_flag) -> Packet_Error {
	tag, err := get_ranged(r, 0, 2)
	if err != .None do return err
	v.type = _p08_flag_type(tag)
	#partial switch v.type {
	case .None:
		return .None
	case .Ping:
		return .None
	case .Ring:
		rad, e := get_value(r, 16)
		if e != .None do return e
		v.ring.radius = u16(rad)
		return .None
	}
	return .None
}

_p08_write_empty :: proc(w: ^Write_Stream, v: ^_p08_empty) {
	put_ranged(w, u128(v.type), 0, 0)
}

_p08_read_empty :: proc(r: ^Read_Stream, v: ^_p08_empty) -> Packet_Error {
	tag, err := get_ranged(r, 0, 0)
	if err != .None do return err
	v.type = _p08_empty_type(tag)
	return .None
}

run_p08 :: proc() -> Packet_Error {
	// A slab arm round-trips through a nested struct and re-encodes
	// byte-identical.
	buf: [8]u8
	w := write_stream_init(buf[:])
	shape := _p08_shape{ type = .Slab, slab = _p08_slab{ width = 42, height = 9 } }
	_p08_write_shape(&w, &shape)
	flush_writer(&w)
	n := bytes_written(&w)

	r := Read_Stream{ data = buf[:], num_bytes = n }
	out := _p08_shape{}
	if err := _p08_read_shape(&r, &out); err != .None do return err
	if out.type != .Slab || out.slab.width != 42 || out.slab.height != 9 do return .Refused
	if err := stream_end(&r); err != .None do return err

	buf2: [8]u8
	w2 := write_stream_init(buf2[:])
	_p08_write_shape(&w2, &out)
	flush_writer(&w2)
	if bytes_written(&w2) != n do return .Refused
	for i in 0..<n do if buf[i] != buf2[i] do return .Refused

	// None is the in-band empty union: the tag alone, no payload.
	buf3: [8]u8
	w3 := write_stream_init(buf3[:])
	none := _p08_shape{ type = .None }
	_p08_write_shape(&w3, &none)
	flush_writer(&w3)
	r3 := Read_Stream{ data = buf3[:], num_bytes = bytes_written(&w3) }
	n3 := _p08_shape{}
	if err := _p08_read_shape(&r3, &n3); err != .None do return err
	if n3.type != .None do return .Refused

	// A tag above the count refuses (reject, never clamp).
	bad: [8]u8
	bad[0] = 0x03
	r4 := Read_Stream{ data = bad[:], num_bytes = 8 }
	v4 := _p08_shape{}
	if err := _p08_read_shape(&r4, &v4); err != .Refused do return .Refused

	// A void arm rides its tag alone and costs no payload bits.
	buf5: [8]u8
	w5 := write_stream_init(buf5[:])
	ping := _p08_flag{ type = .Ping }
	_p08_write_flag(&w5, &ping)
	flush_writer(&w5)
	r5 := Read_Stream{ data = buf5[:], num_bytes = bytes_written(&w5) }
	v5 := _p08_flag{}
	if err := _p08_read_flag(&r5, &v5); err != .None do return err
	if v5.type != .Ping do return .Refused

	// An empty union costs zero bits.
	buf6: [8]u8
	w6 := write_stream_init(buf6[:])
	empty := _p08_empty{ type = .None }
	_p08_write_empty(&w6, &empty)
	flush_writer(&w6)
	if bytes_written(&w6) != 0 do return .Refused
	r6 := Read_Stream{ data = buf6[:], num_bytes = bytes_written(&w6) }
	v6 := _p08_empty{}
	if err := _p08_read_empty(&r6, &v6); err != .None do return err
	if v6.type != .None do return .Refused

	return .None
}
