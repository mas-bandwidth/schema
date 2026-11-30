package schema_runtime

// Odin runtime root: the packet codec plus the 36 pre-wired feature slots.
// Every slot compiles at base and returns .Refused until its card lands.

Surface :: enum { Packet, Table, Fixed }
