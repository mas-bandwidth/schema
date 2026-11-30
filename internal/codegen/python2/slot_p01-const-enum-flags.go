package python2

func init() {
	registerSlot(Slot{
		Name: "p01-const-enum-flags",
		Hook: func() error {
			return unimplementedSlot("p01-const-enum-flags")
		},
	})
}
