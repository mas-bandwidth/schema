package csharp2

import "github.com/mas-bandwidth/schema/v3/ir"

func init() {
	registerSlot("t19-table-retain-unknown", func(u *ir.Unit) error {
		return unimplemented("t19-table-retain-unknown")
	})
}
