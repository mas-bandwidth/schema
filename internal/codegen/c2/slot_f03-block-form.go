// Pre-wired emitter/carrier hook for the f03-block-form slot
// (docs/briefs/SLOT-DIGESTS.md): rows in blocks; pitch/count checks before any row read. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/f03-block-form.h.
package c2

func init() {
	registerSlot("f03-block-form", func() error {
		return unimplementedSlot("f03-block-form")
	})
}
