// Pre-wired emitter/carrier hook for the t03-table-int128-fixed slot
// (docs/briefs/SLOT-DIGESTS.md): 128-bit and scaled encodings, never clamp. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t03-table-int128-fixed.h.
package c2

func init() {
	registerSlot("t03-table-int128-fixed", func() error {
		return unimplementedSlot("t03-table-int128-fixed")
	})
}
