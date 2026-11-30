//go:build schema_leg_cpp2

package compiler

// t19-table-retain-unknown: carrier gate reserved. The slot's card lifts the constructs it
// carries here with registerCarried (docs/PORT-CPP2.md, THE SLOTS), so the
// central construct gate answers for them without touching shared files.
