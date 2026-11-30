// Pre-wired emitter/carrier hook for the t16-table-64bit-id-vocab slot
// (docs/briefs/SLOT-DIGESTS.md): full 64-bit ids resolved only via the id table. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t16-table-64bit-id-vocab.h.
package c2

func init() {
	registerSlot("t16-table-64bit-id-vocab", func() error {
		return unimplementedSlot("t16-table-64bit-id-vocab")
	})
}
