package python2

func init() {
	registerSlot(Slot{
		Name: "t10-table-keyed-arrays",
		Hook: func() error {
			return unimplementedSlot("t10-table-keyed-arrays")
		},
	})
}
