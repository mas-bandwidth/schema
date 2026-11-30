package csharp2

import "github.com/mas-bandwidth/schema/v3/ir"

func init() {
	registerSlot("t03-table-int128-fixed", func(u *ir.Unit) error {
		return unimplemented("t03-table-int128-fixed")
	})
}
