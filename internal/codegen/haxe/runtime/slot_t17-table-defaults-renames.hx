// Card haxe-t17-table-defaults-renames's runtime (docs/PORT-HAXE.md, THE CARDS), emitted as
// schemahx/SlotT17TableDefaultsRenames.hx and dispatched from Slots.hx. A foundation stub.
package schemahx;

import haxe.Int64;
import haxe.io.Bytes;

class SlotT17TableDefaultsRenames {
	public static inline final ID = "t17-table-defaults-renames";

	// ready is null once the slot carries what it owns; until then, why not.
	public static function ready():Null<String> {
		return "unimplemented: " + ID;
	}

	// checkRequired refuses missing_required for a required field td declares
	// and the body did not carry (present is parallel to td.fields).
	public static function checkRequired(r:Form1Reader, td:TableDesc, present:Array<Bool>):Void {
		r.refuse("unimplemented", null, "unimplemented: " + ID);
	}
}
