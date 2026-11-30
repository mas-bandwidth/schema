package python2

func init() {
	registerSlot(Slot{
		Name: "f05-reflection-descriptors",
		Hook: func() error {
			return unimplementedSlot("f05-reflection-descriptors")
		},
	})
}
