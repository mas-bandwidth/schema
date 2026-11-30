package python2

func init() {
	registerSlot(Slot{
		Name: "p07-packet-arrays",
		Hook: func() error {
			return unimplementedSlot("p07-packet-arrays")
		},
	})
}
