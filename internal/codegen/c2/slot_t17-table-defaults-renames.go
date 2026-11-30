// Pre-wired emitter/carrier hook for the t17-table-defaults-renames slot
// (docs/briefs/SLOT-DIGESTS.md): defaults initialize, never elide; renames read under current name. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t17-table-defaults-renames.h.
package c2

func init() {
	registerSlot("t17-table-defaults-renames", func() error {
		return unimplementedSlot("t17-table-defaults-renames")
	})
}
