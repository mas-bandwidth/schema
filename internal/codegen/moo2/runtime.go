package moo2

import (
	"embed"
	"strings"
)

// runtimeSource is the clean-room moo2 runtime, assembled from runtime.moo
// (the packet bit writer/reader, unsigned LEB128, strict UTF-8, fnv1a64 and
// the little-endian 64-bit helpers, all from docs/PACKET-WIRE-ALGORITHM.md and
// docs/SPEC-TABLES.md §3) followed by every runtime/slot_<slot>.moo stub, in
// lexicographic filename order. Generated sources and the conformance driver
// are concatenated after it in one chunk, so it defines one top-level local,
// `Moo2`, and returns nothing.

//go:embed runtime.moo
var runtimeBase string

//go:embed runtime/*.moo
var slotRuntimeFS embed.FS

var runtimeSource = func() string {
	var b strings.Builder
	b.WriteString(runtimeBase)
	b.WriteString("\n")
	entries, err := slotRuntimeFS.ReadDir("runtime")
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := slotRuntimeFS.ReadFile("runtime/" + e.Name())
		if err != nil {
			panic(err)
		}
		b.Write(data)
		b.WriteString("\n")
	}
	return b.String()
}()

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
