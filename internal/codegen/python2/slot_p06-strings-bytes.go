package python2

func init() {
	registerSlot(Slot{
		Name: "p06-strings-bytes",
		Hook: func() error {
			return unimplementedSlot("p06-strings-bytes")
		},
	})
}
