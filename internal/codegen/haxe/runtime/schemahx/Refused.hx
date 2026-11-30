// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

// Refused is why a TABLE read refused: the reason by the name the reference
// engine reports (internal/tablewire: wire_damaged, kind_mismatch,
// newer_form, missing_required, non_finite_float, reserved_not_zero, ...),
// the field it refused at when there is one, and a detail for a person. A
// slot whose card has not landed refuses `unimplemented`. A refusal is
// terminal: nothing after it is decoded and the load answers null.
class Refused {
	public var reason(default, null):String;
	public var field(default, null):Null<String>;
	public var detail(default, null):String;

	public function new(reason:String, field:Null<String>, detail:String) {
		this.reason = reason;
		this.field = field;
		this.detail = detail;
	}

	public function toString():String {
		return reason + (field == null ? "" : " at " + field) + (detail == "" ? "" : ": " + detail);
	}
}
