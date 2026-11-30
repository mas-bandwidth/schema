package python2

func init() {
	registerSlot(Slot{
		Name: "t06-table-by-value-pointers",
		Hook: func() error {
			return unimplementedSlot("t06-table-by-value-pointers")
		},
	})
}
