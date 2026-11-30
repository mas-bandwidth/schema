package python2

func init() {
	registerSlot(Slot{
		Name: "t03-table-int128-fixed",
		Hook: func() error {
			return unimplementedSlot("t03-table-int128-fixed")
		},
	})
}
