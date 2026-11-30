// Pre-wired emitter/carrier hook for the f02-fixed-form-evolution slot
// (docs/briefs/SLOT-DIGESTS.md): reads layouts recorded in the lineage lock, retired ones included. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/f02-fixed-form-evolution.h.
package c2

func init() {
	registerSlot("f02-fixed-form-evolution", func() error {
		return unimplementedSlot("f02-fixed-form-evolution")
	})
}
