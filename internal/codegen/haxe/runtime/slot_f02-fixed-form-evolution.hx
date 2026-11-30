// Card haxe-f02-fixed-form-evolution's runtime (docs/PORT-HAXE.md, THE CARDS), emitted as
// schemahx/SlotF02FixedFormEvolution.hx and dispatched from Slots.hx. A foundation stub.
package schemahx;

import haxe.Int64;
import haxe.io.Bytes;

class SlotF02FixedFormEvolution {
	public static inline final ID = "f02-fixed-form-evolution";

	// ready is null once the slot carries what it owns; until then, why not.
	public static function ready():Null<String> {
		return "unimplemented: " + ID;
	}

	// sealTrailer appends the integrity trailer (§2.14) to a saved file.
	public static function sealTrailer(td:TableDesc, file:Bytes):Bytes {
		throw new InvalidValue("unimplemented: " + ID);
	}

	// openTrailer checks the trailer and answers the file's end without it.
	public static function openTrailer(td:TableDesc, data:Bytes, report:LoadReport):Int {
		report.refused = new Refused("unimplemented", null, "unimplemented: " + ID);
		return 0;
	}
}
