package python2

func init() {
	registerSlot(Slot{
		Name: "p02-int-bits",
		Hook: func() error {
			return unimplementedSlot("p02-int-bits")
		},
	})
}
