# The load report (docs/SPEC-TABLES.md §4, §6.5; docs/PORT-GDSCRIPT.md, THE
# RUNTIME): what a load met that is not damage. A refusal is the result's, not
# the report's; the counters say what an accepted load stepped over.
extends RefCounted

# fields whose id this reader's table does not declare, stepped over
var unknown: int = 0
# enum references this reader's enum cannot name, read as None (slot t01)
var unknown_variant: int = 0
# a slot's own counters, by name (widening, retain-unknown, ...)
var counters := {}


func count(name: String, n: int = 1) -> void:
	counters[name] = counters.get(name, 0) + n
