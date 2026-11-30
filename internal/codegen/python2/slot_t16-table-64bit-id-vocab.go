package python2

func init() {
	registerSlot(Slot{
		Name: "t16-table-64bit-id-vocab",
		Hook: func() error {
			return unimplementedSlot("t16-table-64bit-id-vocab")
		},
	})
}
