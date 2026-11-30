//go:build schema_leg_c2

// Empty carrier stub for the p08-packet-structs-unions slot (docs/briefs/SLOT-DIGESTS.md). When
// the slot lands, this file registers the constructs it lifts via
// registerCarried("c2", ...), after carries_c2.go's registerCarries has run
// (the file names sort after it). At base it claims nothing.
package compiler
