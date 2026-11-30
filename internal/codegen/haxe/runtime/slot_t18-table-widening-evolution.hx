// Card haxe-t18-table-widening-evolution's runtime (docs/PORT-HAXE.md, THE CARDS), emitted as
// schemahx/SlotT18TableWideningEvolution.hx and dispatched from Slots.hx. A foundation stub.
package schemahx;

import haxe.Int64;
import haxe.io.Bytes;

class SlotT18TableWideningEvolution {
	public static inline final ID = "t18-table-widening-evolution";

	// ready is null once the slot carries what it owns; until then, why not.
	public static function ready():Null<String> {
		return "unimplemented: " + ID;
	}

	// loadWidened reads field d, arrived under a narrower kind that widens
	// (Kinds.widens), and counts report.widened.
	public static function loadWidened(r:Form1Reader, d:FieldDesc, kind:Int, owner:Dynamic):Void {
		r.refuse("unimplemented", d.name, "unimplemented: " + ID);
	}
}
