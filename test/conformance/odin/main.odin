package main

// Conformance driver skeleton for the Odin port.
// Usage: driver <file> — reads the file as LEB128 length-prefixed frames and
// prints frames=<n> bytes=<payload> crc32c=<hex>; exit 1 on a wire error.
// Feature cards replace the frame walk with the tables driver contract.

import "core:fmt"
import "core:os"

main :: proc() {
	if len(os.args) != 2 {
		fmt.eprintln("usage: driver <file>")
		os.exit(2)
	}
	data, read_err := os.read_entire_file_from_path(os.args[1], context.allocator)
	if read_err != nil {
		fmt.eprintfln("driver: cannot read %s", os.args[1])
		os.exit(1)
	}
	r := Reader{buf = data}
	frames := 0
	payload := 0
	for reader_remaining(&r) > 0 {
		frame, err := reader_length_prefixed(&r)
		if err != .None {
			fmt.eprintfln("driver: %v at byte %d", err, r.pos)
			os.exit(1)
		}
		frames += 1
		payload += len(frame)
	}
	fmt.printfln("frames=%d bytes=%d crc32c=%08x", frames, payload, crc32c(data))
}
