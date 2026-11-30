package python2

func init() {
	registerSlot(Slot{
		Name: "t19-table-retain-unknown",
		Hook: func() error {
			return unimplementedSlot("t19-table-retain-unknown")
		},
	})
}
