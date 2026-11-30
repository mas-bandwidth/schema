package python2

func init() {
	registerSlot(Slot{
		Name: "t04-table-strings-bytes",
		Hook: func() error {
			return unimplementedSlot("t04-table-strings-bytes")
		},
	})
}
