// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

// InvalidValue is what a writer throws when its CALLER breaks a writer
// contract: a width outside its range, a value outside its declaration, a
// non-finite float, a write past the buffer, a value a table save cannot
// spell. Writers are trusted (serialize STANDARD.md, "Writers are trusted;
// readers are not"), so it is a programming error and never a wire verdict:
// a read never throws, it refuses (ReadStream's latch, Refused).
//
// Generated packet code checks its value contracts itself, in every build
// (Haxe has no debug-only assert every target honours), and returns false
// before a primitive can throw; a table save throws it (Form1.save).
class InvalidValue extends haxe.Exception {
	public function new(message:String) {
		super("schemahx: invalid value: " + message);
	}
}
