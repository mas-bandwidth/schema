// Pre-wired emitter/carrier hook for the f01-fixed-form-core slot
// (docs/briefs/SLOT-DIGESTS.md): fixed layout at settled offsets; layout identity from the lock, never the wire. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/f01-fixed-form-core.h.
package c2

func init() {
	registerSlot("f01-fixed-form-core", func() error {
		return unimplementedSlot("f01-fixed-form-core")
	})
}
