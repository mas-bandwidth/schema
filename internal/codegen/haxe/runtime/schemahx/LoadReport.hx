// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

// LoadReport is what a table load reports beside its value
// (docs/SPEC-TABLES.md §4, §6.5, §6.6): the events a lawful read counts —
// unknown (a field, variant or arm this build cannot name), widened (a value
// read under a narrower kind), retained and retainLost (retain-unknown,
// card t19) — and, when the load refused, why.
class LoadReport {
	public var unknown:Int = 0;
	public var widened:Int = 0;
	public var retained:Int = 0;
	public var retainLost:Int = 0;
	public var refused:Null<Refused> = null;

	public function new() {}

	public inline function ok():Bool {
		return refused == null;
	}
}
