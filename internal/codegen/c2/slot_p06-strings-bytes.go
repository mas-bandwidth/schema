// Pre-wired emitter/carrier hook for the p06-strings-bytes slot
// (docs/briefs/SLOT-DIGESTS.md): string(N)/bytes(N) length+align+bytes; UTF-8 and interior null. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/p06-strings-bytes.h.
package c2

func init() {
	registerSlot("p06-strings-bytes", func() error {
		return unimplementedSlot("p06-strings-bytes")
	})
}
