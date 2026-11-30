package python2

func init() {
	registerSlot(Slot{
		Name: "t15-table-packet-types",
		Hook: func() error {
			return unimplementedSlot("t15-table-packet-types")
		},
	})
}
