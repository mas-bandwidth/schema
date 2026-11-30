// The Haxe leg's runtime (docs/PORT-HAXE.md, THE CARDS): the dispatch to
// every slot's runtime class, generated with the stubs and edited by no card.
// A slot number is an index of IDS (internal/codegen/haxe/slots.go, slotTable).
package schemahx;

import haxe.Int64;
import haxe.io.Bytes;

class Slots {
	public static final IDS:Array<String> = [
		"p01-const-enum-flags",
		"p02-int-bits",
		"p03-ranged-int",
		"p04-floats-compressed",
		"p05-int128-fixed",
		"p06-strings-bytes",
		"p07-packet-arrays",
		"p08-packet-structs-unions",
		"t01-table-scalars",
		"t02-table-floats",
		"t03-table-int128-fixed",
		"t04-table-strings-bytes",
		"t05-table-blobs",
		"t06-table-by-value-pointers",
		"t07-table-fixed-counted-arrays",
		"t08-table-unbounded-lists",
		"t09-table-pointer-lists",
		"t10-table-keyed-arrays",
		"t11-table-maps",
		"t12-table-optionals",
		"t13-table-unions-table-arms",
		"t14-table-unions-any-arm",
		"t15-table-packet-types",
		"t16-table-64bit-id-vocab",
		"t17-table-defaults-renames",
		"t18-table-widening-evolution",
		"t19-table-retain-unknown",
		"t20-table-message-form",
		"t21-table-json-read",
		"t22-table-json-write",
		"f01-fixed-form-core",
		"f02-fixed-form-evolution",
		"f03-block-form",
		"f04-cook-form",
		"f05-reflection-descriptors",
		"f06-cards-table"
	];

	public static inline final T06 = "t06-table-by-value-pointers";

	public static function ready(slot:Int):Null<String> {
		return switch (slot) {
			case 0: SlotP01ConstEnumFlags.ready();
			case 1: SlotP02IntBits.ready();
			case 2: SlotP03RangedInt.ready();
			case 3: SlotP04FloatsCompressed.ready();
			case 4: SlotP05Int128Fixed.ready();
			case 5: SlotP06StringsBytes.ready();
			case 6: SlotP07PacketArrays.ready();
			case 7: SlotP08PacketStructsUnions.ready();
			case 8: SlotT01TableScalars.ready();
			case 9: SlotT02TableFloats.ready();
			case 10: SlotT03TableInt128Fixed.ready();
			case 11: SlotT04TableStringsBytes.ready();
			case 12: SlotT05TableBlobs.ready();
			case 13: SlotT06TableByValuePointers.ready();
			case 14: SlotT07TableFixedCountedArrays.ready();
			case 15: SlotT08TableUnboundedLists.ready();
			case 16: SlotT09TablePointerLists.ready();
			case 17: SlotT10TableKeyedArrays.ready();
			case 18: SlotT11TableMaps.ready();
			case 19: SlotT12TableOptionals.ready();
			case 20: SlotT13TableUnionsTableArms.ready();
			case 21: SlotT14TableUnionsAnyArm.ready();
			case 22: SlotT15TablePacketTypes.ready();
			case 23: SlotT16Table64bitIdVocab.ready();
			case 24: SlotT17TableDefaultsRenames.ready();
			case 25: SlotT18TableWideningEvolution.ready();
			case 26: SlotT19TableRetainUnknown.ready();
			case 27: SlotT20TableMessageForm.ready();
			case 28: SlotT21TableJsonRead.ready();
			case 29: SlotT22TableJsonWrite.ready();
			case 30: SlotF01FixedFormCore.ready();
			case 31: SlotF02FixedFormEvolution.ready();
			case 32: SlotF03BlockForm.ready();
			case 33: SlotF04CookForm.ready();
			case 34: SlotF05ReflectionDescriptors.ready();
			case 35: SlotF06CardsTable.ready();
			default: "no slot " + slot;
		}
	}

	public static function saveField(slot:Int, w:Form1Writer, d:FieldDesc, owner:Dynamic):Void {
		switch (slot) {
			case 8: SlotT01TableScalars.saveField(w, d, owner);
			case 9: SlotT02TableFloats.saveField(w, d, owner);
			case 10: SlotT03TableInt128Fixed.saveField(w, d, owner);
			case 11: SlotT04TableStringsBytes.saveField(w, d, owner);
			case 12: SlotT05TableBlobs.saveField(w, d, owner);
			case 13: SlotT06TableByValuePointers.saveField(w, d, owner);
			case 14: SlotT07TableFixedCountedArrays.saveField(w, d, owner);
			case 15: SlotT08TableUnboundedLists.saveField(w, d, owner);
			case 16: SlotT09TablePointerLists.saveField(w, d, owner);
			case 17: SlotT10TableKeyedArrays.saveField(w, d, owner);
			case 18: SlotT11TableMaps.saveField(w, d, owner);
			case 19: SlotT12TableOptionals.saveField(w, d, owner);
			case 20: SlotT13TableUnionsTableArms.saveField(w, d, owner);
			case 21: SlotT14TableUnionsAnyArm.saveField(w, d, owner);
			case 22: SlotT15TablePacketTypes.saveField(w, d, owner);
			case 23: SlotT16Table64bitIdVocab.saveField(w, d, owner);
			default: w.fail("slot " + slot + " owns no table field (" + d.name + ")");
		}
	}

	public static function loadField(slot:Int, r:Form1Reader, d:FieldDesc, kind:Int, owner:Dynamic):Void {
		switch (slot) {
			case 8: SlotT01TableScalars.loadField(r, d, kind, owner);
			case 9: SlotT02TableFloats.loadField(r, d, kind, owner);
			case 10: SlotT03TableInt128Fixed.loadField(r, d, kind, owner);
			case 11: SlotT04TableStringsBytes.loadField(r, d, kind, owner);
			case 12: SlotT05TableBlobs.loadField(r, d, kind, owner);
			case 13: SlotT06TableByValuePointers.loadField(r, d, kind, owner);
			case 14: SlotT07TableFixedCountedArrays.loadField(r, d, kind, owner);
			case 15: SlotT08TableUnboundedLists.loadField(r, d, kind, owner);
			case 16: SlotT09TablePointerLists.loadField(r, d, kind, owner);
			case 17: SlotT10TableKeyedArrays.loadField(r, d, kind, owner);
			case 18: SlotT11TableMaps.loadField(r, d, kind, owner);
			case 19: SlotT12TableOptionals.loadField(r, d, kind, owner);
			case 20: SlotT13TableUnionsTableArms.loadField(r, d, kind, owner);
			case 21: SlotT14TableUnionsAnyArm.loadField(r, d, kind, owner);
			case 22: SlotT15TablePacketTypes.loadField(r, d, kind, owner);
			case 23: SlotT16Table64bitIdVocab.loadField(r, d, kind, owner);
			default: r.refuse("wire_damaged", d.name, "slot " + slot + " owns no table field");
		}
	}

	public static inline function finishNodes(w:Form1Writer):Void SlotT06TableByValuePointers.finishNodes(w);

	public static inline function loadNodes(r:Form1Reader):Void SlotT06TableByValuePointers.loadNodes(r);

	public static inline function checkRequired(r:Form1Reader, td:TableDesc, present:Array<Bool>):Void
		SlotT17TableDefaultsRenames.checkRequired(r, td, present);

	public static inline function loadWidened(r:Form1Reader, d:FieldDesc, kind:Int, owner:Dynamic):Void
		SlotT18TableWideningEvolution.loadWidened(r, d, kind, owner);

	public static inline function layoutHash(td:TableDesc):Int64 return SlotF01FixedFormCore.layoutHash(td);

	public static inline function saveRecord(td:TableDesc, v:Dynamic):Bytes return SlotF01FixedFormCore.saveRecord(td, v);

	public static inline function loadRecord(td:TableDesc, hash:Int64, data:Bytes, pos:Int, report:LoadReport):Dynamic
		return SlotF01FixedFormCore.loadRecord(td, hash, data, pos, report);

	public static inline function sealTrailer(td:TableDesc, file:Bytes):Bytes return SlotF02FixedFormEvolution.sealTrailer(td, file);

	public static inline function openTrailer(td:TableDesc, data:Bytes, report:LoadReport):Int
		return SlotF02FixedFormEvolution.openTrailer(td, data, report);
}
