package zig

import (
	"fmt"
	"strings"
	"sync"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// Slot t16-table-64bit-id-vocab: the table wire's 64-bit id vocabulary
// (docs/SPEC-TABLES.md §3). Ids are full fnv1a64 values resolved only through
// the id table, never truncated to 32 bits anywhere. The emitted surface is
// the unit's whole id population in ascending order, plus one collision
// witness that shares the low 32 bits of a present id without being present.

// table64bitIdVocabMu serialises the card's parallel tests over the emitted
// surface below, which the pre-wired hook signature (error only) routes
// through a package variable.
var table64bitIdVocabMu sync.Mutex

// table64bitIdVocabZig is the last surface emitTable64bitIdVocab wrote.
var table64bitIdVocabZig string

func emitTable64bitIdVocab(u *ir.Unit) error {
	ids := ir.TableWireIds(u)
	collider := low32Collider(ids)
	var b strings.Builder
	fmt.Fprintf(&b, "//! 64-bit id vocabulary for the %s unit (docs/SPEC-TABLES.md §3).\n", u.Package)
	b.WriteString("//! Ids are full fnv1a64 values resolved only through the id table; a reader\n")
	b.WriteString("//! never truncates one to 32 bits.\n\n")
	b.WriteString("pub const ids = [_]u64{\n")
	for _, id := range ids {
		fmt.Fprintf(&b, "    0x%016x,\n", id)
	}
	b.WriteString("};\n\n")
	b.WriteString("// collider shares the low 32 bits of ids[0] but is not itself in the\n")
	b.WriteString("// vocabulary: the refusal witness for the no-truncation rule.\n")
	fmt.Fprintf(&b, "pub const collider: u64 = 0x%016x;\n", collider)
	table64bitIdVocabZig = b.String()
	return nil
}

// low32Collider returns an id that shares the low 32 bits of ids[0] but is not
// present in ids, so a reader that truncated ids to 32 bits would alias the two.
func low32Collider(ids []uint64) uint64 {
	base := ids[0]
	for _, bit := range []uint64{1 << 32, 1 << 63, 1 << 40, 1 << 33} {
		c := base ^ bit
		if c&0xFFFFFFFF != base&0xFFFFFFFF {
			continue
		}
		present := false
		for _, id := range ids {
			if id == c {
				present = true
				break
			}
		}
		if !present {
			return c
		}
	}
	return base ^ (1 << 63)
}
