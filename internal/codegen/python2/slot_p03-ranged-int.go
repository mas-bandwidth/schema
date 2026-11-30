package python2

func init() {
	registerSlot(Slot{
		Name: "p03-ranged-int",
		Hook: func() error {
			return unimplementedSlot("p03-ranged-int")
		},
	})
}
