package python2

func init() {
	registerSlot(Slot{
		Name: "t01-table-scalars",
		Hook: func() error {
			return unimplementedSlot("t01-table-scalars")
		},
	})
}
