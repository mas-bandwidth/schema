package python2

func init() {
	registerSlot(Slot{
		Name: "f02-fixed-form-evolution",
		Hook: func() error {
			return unimplementedSlot("f02-fixed-form-evolution")
		},
	})
}
