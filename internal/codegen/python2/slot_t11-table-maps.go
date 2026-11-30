package python2

func init() {
	registerSlot(Slot{
		Name: "t11-table-maps",
		Hook: func() error {
			return unimplementedSlot("t11-table-maps")
		},
	})
}
