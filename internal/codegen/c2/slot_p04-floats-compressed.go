// Pre-wired emitter/carrier hook for the p04-floats-compressed slot
// (docs/briefs/SLOT-DIGESTS.md): IEEE-754 finite floats; the two-rounding compressed path. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/p04-floats-compressed.h.
package c2

func init() {
	registerSlot("p04-floats-compressed", func() error {
		return unimplementedSlot("p04-floats-compressed")
	})
}
