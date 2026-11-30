// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

import haxe.Int64;

// The descriptors the generator emits (internal/codegen/haxe/gen_table.go,
// fieldDesc), the data the form-1 and form-3 frames walk. Every key is
// present in every descriptor, null where the shape has no such fact.

// TableDesc is one table.
typedef TableDesc = {
	name:String,
	id:Int64, // fnv1a64 of its wire name (§3.1, §5)
	fixed:Bool, // a `fixed table`: form 3 (§3.4)
	integrity:String, // "" or "crc32c" (§2.14)
	make:Void->Dynamic, // a fresh value, every member at its default
	fields:Array<FieldDesc>,
};
