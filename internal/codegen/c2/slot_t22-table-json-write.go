// Pre-wired emitter/carrier hook for the t22-table-json-write slot
// (docs/briefs/SLOT-DIGESTS.md): canonical 16 text, byte-exact against pinned json/ files. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t22-table-json-write.h.
package c2

func init() {
	registerSlot("t22-table-json-write", func() error {
		return unimplementedSlot("t22-table-json-write")
	})
}
