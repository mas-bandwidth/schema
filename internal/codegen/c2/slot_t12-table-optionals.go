// Pre-wired emitter/carrier hook for the t12-table-optionals slot
// (docs/briefs/SLOT-DIGESTS.md): presence marker; absent = zero form unless a default is declared. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t12-table-optionals.h.
package c2

func init() {
	registerSlot("t12-table-optionals", func() error {
		return unimplementedSlot("t12-table-optionals")
	})
}
