// Pre-wired emitter/carrier hook for the f06-cards-table slot
// (docs/briefs/SLOT-DIGESTS.md): the table form Card.schema uses; composition order is the oracle. At base the slot is unimplemented and
// its hook refuses by name, so an unrelated construct is never blocked. The
// runtime the slot calls lives in runtime/f06-cards-table.h.
package c2

func init() {
	registerSlot("f06-cards-table", func() error {
		return unimplementedSlot("f06-cards-table")
	})
}
