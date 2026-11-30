package python2

func init() {
	registerSlot(Slot{
		Name: "p04-floats-compressed",
		Hook: func() error {
			return unimplementedSlot("p04-floats-compressed")
		},
	})
}
