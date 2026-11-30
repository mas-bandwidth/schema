package python2

func init() {
	registerSlot(Slot{
		Name: "t07-table-fixed-counted-arrays",
		Hook: func() error {
			return unimplementedSlot("t07-table-fixed-counted-arrays")
		},
	})
}
