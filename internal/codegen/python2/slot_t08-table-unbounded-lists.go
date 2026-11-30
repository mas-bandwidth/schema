package python2

func init() {
	registerSlot(Slot{
		Name: "t08-table-unbounded-lists",
		Hook: func() error {
			return unimplementedSlot("t08-table-unbounded-lists")
		},
	})
}
