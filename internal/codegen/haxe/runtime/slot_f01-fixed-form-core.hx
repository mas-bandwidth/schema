// Card haxe-f01-fixed-form-core's runtime (docs/PORT-HAXE.md, THE CARDS), emitted as
// schemahx/SlotF01FixedFormCore.hx and dispatched from Slots.hx. A foundation stub.
package schemahx;

import haxe.Int64;
import haxe.io.Bytes;

class SlotF01FixedFormCore {
	public static inline final ID = "f01-fixed-form-core";

	// ready is null once the slot carries what it owns; until then, why not.
	public static function ready():Null<String> {
		return "unimplemented: " + ID;
	}

	public static function layoutHash(td:TableDesc):Int64 {
		throw new InvalidValue("unimplemented: " + ID);
	}

	public static function saveRecord(td:TableDesc, v:Dynamic):Bytes {
		throw new InvalidValue("unimplemented: " + ID);
	}

	public static function loadRecord(td:TableDesc, hash:Int64, data:Bytes, pos:Int, report:LoadReport):Dynamic {
		report.refused = new Refused("unimplemented", null, "unimplemented: " + ID);
		return null;
	}
}
