package python2

func init() {
	registerSlot(Slot{
		Name: "t02-table-floats",
		Hook: func() error {
			return unimplementedSlot("t02-table-floats")
		},
	})
}
