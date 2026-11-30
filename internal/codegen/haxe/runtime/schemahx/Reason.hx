// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT). Emitted
// verbatim beside the generated modules as schemahx/Reason.hx.
package schemahx;

// Reason is why a read refused: the closed list of serialize format 2.0/2.1
// ("Refusal reasons", serialize STANDARD.md), spelled on the wire of the
// conformance corpus by name(). A stream latches the FIRST reason and keeps
// it: a refusal is terminal (docs/PACKET-WIRE-ALGORITHM.md §3).
enum abstract Reason(Int) from Int to Int {
	var None = 0;
	var PastEnd = 1;
	var ValueOutOfRange = 2;
	var NonzeroPadding = 3;
	var TrailingData = 4;
	var NonFiniteFloat = 5;
	var EmbeddedNul = 6;
	var InvalidUtf8 = 7;
	var NonCanonical = 8;
	var Rejected = 9;

	// name is the reason as the conformance vectors spell it.
	public function name():String {
		return switch (cast this : Reason) {
			case None: "none";
			case PastEnd: "past_end";
			case ValueOutOfRange: "value_out_of_range";
			case NonzeroPadding: "nonzero_padding";
			case TrailingData: "trailing_data";
			case NonFiniteFloat: "non_finite_float";
			case EmbeddedNul: "embedded_nul";
			case InvalidUtf8: "invalid_utf8";
			case NonCanonical: "non_canonical";
			case Rejected: "rejected";
			default: "unknown";
		}
	}
}
