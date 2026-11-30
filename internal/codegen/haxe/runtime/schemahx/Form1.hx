// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

import haxe.Int64;
import haxe.io.Bytes;

// Form1 is the VARIABLE FORM's frame (docs/SPEC-TABLES.md §3): the form byte
// `1`, the root body, the node table when the file has one (card t06), and
// the id table, the trailer, found from the end: `count` u64 entries then the
// count itself. Every field's payload is its slot's (Slots.saveField,
// Slots.loadField); the frame owns the body loop, the terminator, the
// references and their first-use order, the skip of a field this build
// cannot name, and the report.
class Form1 {
	public static inline final FORM = 1;

	// save writes v, a value of td, as a form-1 file. A value no writer can
	// spell throws InvalidValue.
	public static function save(td:TableDesc, v:Dynamic):Bytes {
		var w = new Form1Writer();
		w.u8(FORM);
		saveBody(w, td, v);
		if (w.state.exists(Slots.T06))
			Slots.finishNodes(w);
		for (id in w.ids.entries)
			w.u64(id);
		w.u64(Int64.ofInt(w.ids.entries.length));
		var out = w.getBytes();
		if (td.integrity != "")
			out = Slots.sealTrailer(td, out);
		return out;
	}

	// saveBody writes a table body: every field its slot writes (or
	// elides), in declared order, then the zero reference.
	public static function saveBody(w:Form1Writer, td:TableDesc, v:Dynamic):Void {
		for (f in td.fields)
			Slots.saveField(f.slot, w, f, v);
		w.ref0();
	}

	// load is the strict read of a form-1 file into a fresh value of td:
	// null on a refusal, report.refused says which.
	public static function load(td:TableDesc, data:Bytes, report:LoadReport):Dynamic {
		var refuse = (reason:String, detail:String) -> {
			if (report.refused == null)
				report.refused = new Refused(reason, null, detail);
			return null;
		};
		if (data.length < 1)
			return refuse("wire_damaged", "an empty file");
		var form = data.get(0);
		if (form != FORM)
			return refuse("newer_form", "form byte " + form + " is not the variable form this read carries");
		var end = data.length;
		if (td.integrity != "") {
			end = Slots.openTrailer(td, data, report);
			if (report.refused != null)
				return null;
		}
		if (end < 9)
			return refuse("wire_damaged", "no id table");
		var count = Int64.make(data.getInt32(end - 4), data.getInt32(end - 8));
		if (count.high != 0 || count.low < 0 || count.low > Std.int((end - 9) / 8))
			return refuse("wire_damaged", "an id table of " + Int64.toStr(count) + " entries past the file");
		var n = count.low;
		var bodyEnd = end - 8 - 8 * n;
		var ids = [
			for (i in 0...n)
				Int64.make(data.getInt32(bodyEnd + 8 * i + 4), data.getInt32(bodyEnd + 8 * i))
		];
		var r = new Form1Reader(data, 1, bodyEnd, ids, report);
		var v = td.make();
		loadBody(r, td, v);
		if (r.ok() && r.pos != bodyEnd)
			Slots.loadNodes(r);
		if (r.ok() && r.pos != bodyEnd)
			r.damaged("bytes between the root's terminator and the id table");
		if (r.ok() && !r.seenAll())
			r.damaged("an id-table entry no reference names");
		return r.ok() ? v : null;
	}

	// loadBody reads a table body into v, a value of td, to its zero
	// reference: a field td declares goes to its slot under its own kind,
	// to card t18 under a kind that widens (§4), and refuses kind_mismatch
	// under any other; a field td does not declare is skipped and counted
	// unknown.
	public static function loadBody(r:Form1Reader, td:TableDesc, v:Dynamic):Void {
		var present:Null<Array<Bool>> = null;
		for (f in td.fields)
			if (f.required) {
				present = [for (_ in td.fields) false];
				break;
			}
		while (r.ok()) {
			var id = r.ref();
			if (id == null || !r.ok())
				break;
			var kind = r.u8();
			if (!r.ok())
				break;
			var i = indexOf(td, id);
			if (i < 0) {
				r.report.unknown++;
				r.skip(kind);
				continue;
			}
			var f = td.fields[i];
			if (present != null)
				present[i] = true;
			if (kind == f.kind)
				Slots.loadField(f.slot, r, f, kind, v);
			else if (Kinds.widens(kind, f.kind))
				Slots.loadWidened(r, f, kind, v);
			else if (Kinds.width(kind) == 0 && !isFramed(kind))
				r.damaged("kind " + kind + " is not a kind of this wire");
			else
				r.refuse("kind_mismatch", f.name, "kind " + kind + " where the declaration says " + f.kind);
		}
		if (r.ok() && present != null)
			Slots.checkRequired(r, td, present);
	}

	static function isFramed(kind:Int):Bool {
		return switch (kind) {
			case 12, 13, 14, 15, 16, 17, 30, 32: true;
			default: false;
		}
	}

	static function indexOf(td:TableDesc, id:Int64):Int {
		for (i in 0...td.fields.length)
			if (td.fields[i].id == id)
				return i;
		return -1;
	}
}
