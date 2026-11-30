package python2

func init() {
	registerSlot(Slot{
		Name: "f01-fixed-form-core",
		Hook: func() error {
			return unimplementedSlot("f01-fixed-form-core")
		},
	})
}
