package python2

func init() {
	registerSlot(Slot{
		Name: "f04-cook-form",
		Hook: func() error {
			return unimplementedSlot("f04-cook-form")
		},
	})
}
