package python2

func init() {
	registerSlot(Slot{
		Name: "t12-table-optionals",
		Hook: func() error {
			return unimplementedSlot("t12-table-optionals")
		},
	})
}
