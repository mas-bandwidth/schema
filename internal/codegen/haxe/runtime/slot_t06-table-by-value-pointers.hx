// Card haxe-t06-table-by-value-pointers's runtime (docs/PORT-HAXE.md, THE CARDS), emitted as
// schemahx/SlotT06TableByValuePointers.hx and dispatched from Slots.hx. A foundation stub.
package schemahx;

import haxe.Int64;
import haxe.io.Bytes;

class SlotT06TableByValuePointers {
	public static inline final ID = "t06-table-by-value-pointers";

	// ready is null once the slot carries what it owns; until then, why not.
	public static function ready():Null<String> {
		return "unimplemented: " + ID;
	}

	// saveField writes field d of owner: its header (w.field(d.id, d.kind)) and
	// payload, or nothing when the value elides (docs/SPEC-TABLES.md §3).
	public static function saveField(w:Form1Writer, d:FieldDesc, owner:Dynamic):Void {
		w.fail("unimplemented: " + ID);
	}

	// loadField reads the payload of field d, arrived under `kind`, into owner;
	// a refusal goes through r.refuse.
	public static function loadField(r:Form1Reader, d:FieldDesc, kind:Int, owner:Dynamic):Void {
		r.refuse("unimplemented", d.name, "unimplemented: " + ID);
	}

	// finishNodes writes the node table after the root body (§3.1), from what
	// saveField deferred under w.state[ID].
	public static function finishNodes(w:Form1Writer):Void {
		w.fail("unimplemented: " + ID);
	}

	// loadNodes reads the node table between the root's terminator and the id table.
	public static function loadNodes(r:Form1Reader):Void {
		r.refuse("unimplemented", null, "unimplemented: " + ID);
	}
}
