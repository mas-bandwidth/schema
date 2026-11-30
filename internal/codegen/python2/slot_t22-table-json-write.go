package python2

func init() {
	registerSlot(Slot{
		Name: "t22-table-json-write",
		Hook: func() error {
			return unimplementedSlot("t22-table-json-write")
		},
	})
}
