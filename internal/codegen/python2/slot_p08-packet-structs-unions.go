package python2

func init() {
	registerSlot(Slot{
		Name: "p08-packet-structs-unions",
		Hook: func() error {
			return unimplementedSlot("p08-packet-structs-unions")
		},
	})
}
