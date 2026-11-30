package python2

func init() {
	registerSlot(Slot{
		Name: "t20-table-message-form",
		Hook: func() error {
			return unimplementedSlot("t20-table-message-form")
		},
	})
}
