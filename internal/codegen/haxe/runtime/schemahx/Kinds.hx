// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

// Kinds is the variable wire's closed kind set (docs/SPEC-TABLES.md §3;
// ir/tablekind.go), the facts every slot's codec and the frame's skip share.
class Kinds {
	public static inline final BOOL = 1;
	public static inline final I8 = 2;
	public static inline final I16 = 3;
	public static inline final I32 = 4;
	public static inline final I64 = 5;
	public static inline final U8 = 6;
	public static inline final U16 = 7;
	public static inline final U32 = 8;
	public static inline final U64 = 9;
	public static inline final F32 = 10;
	public static inline final F64 = 11;
	public static inline final STRING = 12;
	public static inline final TABLE = 13;
	public static inline final ARRAY = 14;
	public static inline final UNION = 15;
	public static inline final KEYED = 16;
	public static inline final POINTER = 17;
	public static inline final I128 = 18;
	public static inline final U128 = 19;
	public static inline final FIXED8 = 20;
	public static inline final FIXED128 = 24;
	public static inline final UFIXED8 = 25;
	public static inline final UFIXED128 = 29;
	public static inline final ENUM = 30;
	public static inline final NO_PAYLOAD = 32;
	public static inline final TIMESTAMP = 36;

	// width is a fixed-width kind's payload size in bytes, 0 for every other
	// kind (the skip rule's first row; ir.TableKindWidth).
	public static function width(kind:Int):Int {
		return switch (kind) {
			case 1, 2, 6, 20, 25: 1;
			case 3, 7, 21, 26: 2;
			case 4, 8, 10, 22, 27: 4;
			case 5, 9, 11, 23, 28, 36: 8;
			case 18, 19, 24, 29: 16;
			default: 0;
		}
	}

	// widens is ir.TableKindWidens: a value under `kind` read into a field
	// declared `declared` widens rather than mismatches (§4, THE ONE
	// WIDENING RULE). The frame hands such a field to card t18.
	public static function widens(kind:Int, declared:Int):Bool {
		return switch (declared) {
			case 3, 4, 5: kind >= I8 && kind < declared;
			case 18: kind >= I8 && kind <= I64;
			case 7, 8, 9: kind >= U8 && kind < declared;
			case 19: kind >= U8 && kind <= U64;
			case 11: kind == F32;
			default: false;
		}
	}
}
