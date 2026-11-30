// Pre-wired emitter/carrier hook for the t05-table-blobs slot
// (docs/briefs/SLOT-DIGESTS.md): the table blob encoding (not the packet BYTES primitive). At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t05-table-blobs.h.
package c2

func init() {
	registerSlot("t05-table-blobs", func() error {
		return unimplementedSlot("t05-table-blobs")
	})
}
