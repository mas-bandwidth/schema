package python2

func init() {
	registerSlot(Slot{
		Name: "f03-block-form",
		Hook: func() error {
			return unimplementedSlot("f03-block-form")
		},
	})
}
