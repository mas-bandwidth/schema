package python2

func init() {
	registerSlot(Slot{
		Name: "f06-cards-table",
		Hook: func() error {
			return unimplementedSlot("f06-cards-table")
		},
	})
}
