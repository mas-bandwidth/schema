package csharp2

import "github.com/mas-bandwidth/schema/v3/ir"

func init() {
	registerSlot("p05-int128-fixed", func(u *ir.Unit) error {
		return unimplemented("p05-int128-fixed")
	})
}
