// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT): the
// descriptor of one table field (internal/codegen/haxe/gen_table.go,
// fieldDesc). Every key is present, null where the shape has no such fact.
package schemahx;

import haxe.Int64;

// FieldDesc is one table field.
typedef FieldDesc = {
	name:String, // the schema name (the text key)
	member:String, // the Haxe member of the table's class
	id:Int64, // fnv1a64 of the name, or of its `was` alias (§5)
	kind:Int, // the kind the field rides under (§3; ir.TableFieldKind)
	elem:Int, // an array's element kind, else 0 (ir.TableElemKind)
	slot:Int, // the slot that owns the field: an index of Slots.IDS
	width:Int, // the type's width: intN/uintN/fixed storage, bits(N)
	signed:Bool,
	frac:Int, // fixed(I, F): F
	size:Int, // string(N) / bytes(N): N
	bound:Int, // an array's bound
	min:Int, // a counted array's minimum count
	required:Bool,
	deprecated:Bool,
	optional:Bool,
	lo:Null<Int64>, // a ranged integer's bounds
	hi:Null<Int64>,
	fmin:Null<Float>, // a compressed float's range, resolution and steps
	fmax:Null<Float>,
	res:Null<Float>,
	steps:Null<Int>,
	def:Dynamic, // the declared default as a value of the storage, null when none
	ref:Null<String>, // a named type's (or a map entry's) name
	variants:Null<Array<Int64>>, // an enum's variant ids, ordinal 1 first
	desc:Null<Void->TableDesc>, // a table-typed field's (or a map entry's) descriptor
	facts:Dynamic, // the owning slot's own facts (TableFacts), null when none
};
