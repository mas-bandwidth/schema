package python2

func init() {
	registerSlot(Slot{
		Name: "t14-table-unions-any-arm",
		Hook: func() error {
			return unimplementedSlot("t14-table-unions-any-arm")
		},
	})
}
