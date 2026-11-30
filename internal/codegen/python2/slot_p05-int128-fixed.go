package python2

func init() {
	registerSlot(Slot{
		Name: "p05-int128-fixed",
		Hook: func() error {
			return unimplementedSlot("p05-int128-fixed")
		},
	})
}
