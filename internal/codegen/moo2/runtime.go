package moo2

import _ "embed"

// runtimeSource is the clean-room moo2 runtime (runtime.moo): the packet bit
// writer/reader, unsigned LEB128, strict UTF-8, fnv1a64 and the little-endian
// 64-bit helpers, all from docs/PACKET-WIRE-ALGORITHM.md and docs/SPEC-TABLES.md
// §3. Generated sources and the conformance driver are concatenated after it
// in one chunk, so it defines one top-level local, `Moo2`, and returns nothing.
//
//go:embed runtime.moo
var runtimeSource string

// fnv1a64 is docs/SPEC-TABLES.md §5's id hash, computed here so the table
// emitter can fold a field's id to two 32-bit constants.
func fnv1a64(s string) uint64 {
	h := uint64(0xcbf29ce484222325)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 0x100000001b3
	}
	return h
}
