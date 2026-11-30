package schema_runtime

// Runtime slot p03-ranged-int. Trusted-driver surface (proposal):
// typed decode_p03/encode_p03 called by the referee-owned driver.

Refusal :: enum { None, Wire, Range }

decode_p03 :: proc(min, max: i128, bytes: []u8) -> (integer: i128, bits: int, refusal: Refusal) {
	return 0, 0, .Wire
}

encode_p03 :: proc(min, max, value: i128, out: []u8) -> (length: int, bits: int, refusal: Refusal) {
	return 0, 0, .Range
}

run_p03 :: proc() -> Packet_Error {
	return .Refused
}
