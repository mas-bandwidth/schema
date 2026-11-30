package python2

func init() {
	registerSlot(Slot{
		Name: "t05-table-blobs",
		Hook: func() error {
			return unimplementedSlot("t05-table-blobs")
		},
	})
}
