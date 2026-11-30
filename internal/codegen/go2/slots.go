// Package go2's slot registry: the 36 hyphenated work slots of the go2
// port (docs/PORT-GO2.md "THE SLOTS"). Each slot owns one spec section,
// one corpus, one refusal list and one negative control. Pre-wiring
// registers every slot's emitter/carrier hook here; a slot is unimplemented
// until its own card lands real logic, and a hook is only ever consulted for
// its own construct, so an unimplemented slot never blocks an unrelated one.
package go2

import (
	"fmt"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// slotNames lists the 36 slots in load-bearing order (docs/PORT-GO2.md):
// fixed form, then packet, then table. f06 composes f01 with t01/t06/t07/t15.
var slotNames = []string{
	"f01-fixed-form-core",
	"f02-fixed-form-evolution",
	"f03-block-form",
	"f04-cook-form",
	"f05-reflection-descriptors",
	"f06-cards-table",
	"p01-const-enum-flags",
	"p02-int-bits",
	"p03-ranged-int",
	"p04-floats-compressed",
	"p05-int128-fixed",
	"p06-strings-bytes",
	"p07-packet-arrays",
	"p08-packet-structs-unions",
	"t01-table-scalars",
	"t02-table-floats",
	"t03-table-int128-fixed",
	"t04-table-strings-bytes",
	"t05-table-blobs",
	"t06-table-by-value-pointers",
	"t07-table-fixed-counted-arrays",
	"t08-table-unbounded-lists",
	"t09-table-pointer-lists",
	"t10-table-keyed-arrays",
	"t11-table-maps",
	"t12-table-optionals",
	"t13-table-unions-table-arms",
	"t14-table-unions-any-arm",
	"t15-table-packet-types",
	"t16-table-64bit-id-vocab",
	"t17-table-defaults-renames",
	"t18-table-widening-evolution",
	"t19-table-retain-unknown",
	"t20-table-message-form",
	"t21-table-json-read",
	"t22-table-json-write",
}

// slotHook is one slot's emitter/carrier hook. It reports whether the unit
// exercises the slot's construct: nil when the slot has nothing to do, and an
// error naming the construct when the slot is not yet implemented.
type slotHook func(*ir.Unit) error

// slotHooks is the registry every slot_<slot>.go file registers into.
var slotHooks = make(map[string]slotHook, len(slotNames))

// registerSlot installs a slot's hook. A slot has exactly one file and one
// registration; a duplicate is a programming error.
func registerSlot(name string, hook slotHook) {
	if name == "" {
		panic("go2: cannot register an empty slot")
	}
	if _, ok := slotHooks[name]; ok {
		panic("go2: slot registered twice: " + name)
	}
	slotHooks[name] = hook
}

// unimplemented is the base hook every slot starts from: it refuses a unit by
// name until the slot's card lands real logic. Because a hook is only ever
// consulted for its own construct, this blocks nothing outside the slot.
func unimplemented(name string) slotHook {
	return func(*ir.Unit) error {
		return fmt.Errorf("go2: slot %s is not implemented", name)
	}
}
