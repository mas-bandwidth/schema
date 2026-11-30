package python2

func init() {
	registerSlot(Slot{
		Name: "t21-table-json-read",
		Hook: func() error {
			return unimplementedSlot("t21-table-json-read")
		},
	})
}
