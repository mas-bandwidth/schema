// The slot registry (docs/PORT-SWIFT.md, THE CARD MAP). A construct the Swift
// foundation does not carry yet is refused by name through ErrUnported, so a
// later layer that carries a slot stands it down without editing this file.
package swift

import "fmt"

// The slots, one per construct the foundation shell refuses.
const (
	slotEnum       = "enum"
	slotFlags      = "flags"
	slotUnion      = "union"
	slotNested     = "nested-type"
	slotString     = "string"
	slotBytes      = "bytes"
	slotFloat      = "float"
	slotFixed      = "fixed"
	slotBits       = "bits"
	slotArray      = "array"
	slotRangedInt  = "ranged-int"
	slotInt128     = "int128"
	slotTimestamp  = "timestamp"
	slotMap        = "map"
	slotPointer    = "pointer"
	slotOptional   = "optional"
	slotConstDecl  = "const-declaration"
	slotBranch     = "if-branch"
	slotTableUnion = "table-union"
)

// ErrUnported is the refusal the emitter returns for a construct whose slot
// the foundation does not carry. The slot names the construct; the caller
// adds the declaration or field that carried it.
func ErrUnported(slot string) error {
	return fmt.Errorf("swift does not carry the %s construct at the foundation layer", slot)
}
