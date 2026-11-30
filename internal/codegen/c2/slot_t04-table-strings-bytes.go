// Pre-wired emitter/carrier hook for the t04-table-strings-bytes slot
// (docs/briefs/SLOT-DIGESTS.md): string/bytes content rules over used bytes only. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/t04-table-strings-bytes.h.
package c2

func init() {
	registerSlot("t04-table-strings-bytes", func() error {
		return unimplementedSlot("t04-table-strings-bytes")
	})
}
