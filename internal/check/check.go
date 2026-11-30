// Package check resolves and validates a compilation unit and lowers it to IR
// (SPEC §7.1): name resolution across the unit's files, constant folding
// (arbitrary precision with per-use fit checks, §4.2), the shape checks of
// §4.6, the dominance rule of §4.5, and the §3.1 protocol id.
package check

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"math"
	"math/big"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mas-bandwidth/schema/v3/internal/ast"
	"github.com/mas-bandwidth/schema/v3/internal/codegen/ccommon"
	"github.com/mas-bandwidth/schema/v3/internal/goname"
	"github.com/mas-bandwidth/schema/v3/internal/tablenames"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// wstringRefusalMsg is the one diagnostic every spelling of wstring takes.
// Text in schema is string, which is UTF-8 on both wires (SPEC §4.12).
const wstringRefusalMsg = "wstring is not a schema type: text is string, which is UTF-8 — declare %s and convert wide text to UTF-8 at the application's boundary (SPEC §4.12)"

// SourceFile is one *.schema file of the unit.
type SourceFile struct {
	Path  string // as given
	Name  string // basename with extension — the unit's sort key, unique per unit
	Base  string // basename without extension
	Bytes []byte
	AST   *ast.File
}

type checker struct {
	// noEmitterRules skips the registered emitter name rules
	// (UnitWithoutEmitterRules).
	noEmitterRules bool

	files []SourceFile
	unit  *ir.Unit
	errs  []error

	astDecls map[string]ast.Decl // flat namespace
	declFile map[string]string   // name -> file base
	constant map[string]*constEntry
	enums    map[string]*ir.Enum
	flagsD   map[string]*ir.Flags
	structs  map[string]*ir.Struct
	unions   map[string]*ir.Union
	tables   map[string]*ir.Struct // `table` declarations (docs/SPEC-TABLES.md)

	// unboundedText is set while a text-list ELEMENT or a map KEY resolves
	// (docs/SPEC-TABLES.md §2.13.1): the two places a bare `string` stands.
	// mapValue is set while a map VALUE resolves, so a bare `string` there is
	// refused naming the value.
	unboundedText, mapValue bool

	// the GENERATED entry tables of the `map` fields resolved so far, in
	// synthesis order — innermost first, so a header emitting them in list
	// order declares an inner entry before the outer one that holds it
	// (docs/SPEC-TABLES.md §2.8). mapEntries collects one table declaration's
	// entries; mapEntriesFor banks them under that table's name for assemble.
	mapEntries    []*ir.Struct
	mapEntriesFor map[string][]*ir.Struct

	// the UPPERCASE macros the generated C defines for this unit, computed
	// once by cReservedMacros (SPEC §6.1's C column)
	cReserved map[string]bool

	// the table closure — tables plus every struct one reaches — computed by
	// checkTables and consumed by checkClaimedNames (closure members grow
	// generated Table* symbols)
	tableClosure map[string]bool

	// the arm being resolved as a field line, as "union U: arm a", else ""
	// (docs/SPEC-TABLES.md §2.6). One diagnostic reads it: an arm takes no
	// specified default, so the fix a FIELD is offered for a range that
	// excludes zero is not a fix an arm has.
	arm string

	// enums currently being resolved — the cycle guard for | max = E.Max
	// chains (resolveEnum memoizes only on completion, so recursion needs
	// its own in-progress set, exactly as constants have one)
	resolvingEnum map[string]bool

	// enums whose | max = ... failed to resolve — their Max fell back to the
	// variant count, which is NOT what the author wrote, so .Max references
	// to them must fail rather than propagate a fabricated bound
	failedEnum map[string]bool

	// union name -> the declarations whose BODY named it in a field, arms
	// excluded. Recorded when the field's type resolves, so a field refused
	// afterwards still counts: checkTableArmsReached asks whether a table
	// closure reaches the union, and a refused field is still the author
	// holding it where they held it (docs/SPEC-TABLES.md §2.6).
	unionNamedBy map[string][]string
}

type constEntry struct {
	decl  *ast.ConstDecl
	state int // 0 unresolved, 1 resolving, 2 ok, 3 failed
	out   *ir.Const
}

func (c *checker) errf(pos ast.Pos, format string, args ...any) {
	c.errs = append(c.errs, fmt.Errorf("%s: %s", pos, fmt.Sprintf(format, args...)))
}

// oneHeaderPath reports whether v is exactly one header path: non-empty and
// holding no control byte, double quote or backslash, so the generated
// `#include "<v>"` is one directive (SPEC §4.2 Native type mapping).
func oneHeaderPath(v string) bool {
	if v == "" {
		return false
	}
	for i := 0; i < len(v); i++ {
		if b := v[i]; b < 0x20 || b == 0x7F || b == '"' || b == '\\' {
			return false
		}
	}
	return true
}

// Unit checks the files against every supported language's reserved words
// (SPEC §4.6: whatever target is generated) and lowers them to IR. Files may
// arrive in any order; the unit is processed in sorted-basename order, so
// everything derived from it is deterministic.
func Unit(files []SourceFile) (*ir.Unit, []error) {
	return unit(files, false)
}

// UnitWithoutEmitterRules is Unit without the registered emitter name rules
// (SPEC §4.6): for the tests that prove an emitter refuses a name itself at
// generate, which a unit built in memory meets, and for the compiler's
// control units.
func UnitWithoutEmitterRules(files []SourceFile) (*ir.Unit, []error) {
	return unit(files, true)
}

func unit(files []SourceFile, noEmitterRules bool) (*ir.Unit, []error) {
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })

	c := &checker{
		noEmitterRules: noEmitterRules,
		files:          files,
		astDecls:       map[string]ast.Decl{},
		declFile:       map[string]string{},
		constant:       map[string]*constEntry{},
		enums:          map[string]*ir.Enum{},
		flagsD:         map[string]*ir.Flags{},
		structs:        map[string]*ir.Struct{},
		unions:         map[string]*ir.Union{},
		tables:         map[string]*ir.Struct{},
		mapEntriesFor:  map[string][]*ir.Struct{},
		unit: &ir.Unit{
			DeclFile: map[string]string{},
			Consts:   map[string]*ir.Const{},
			Enums:    map[string]*ir.Enum{},
			Flags:    map[string]*ir.Flags{},
			Structs:  map[string]*ir.Struct{},
			Unions:   map[string]*ir.Union{},
			Tables:   map[string]*ir.Struct{},

			TableUnions: map[string]*ir.Union{},
		},
	}

	c.collectPackage()
	c.collectDecls()
	c.resolveEnumsAndFlags()
	c.resolveAllConsts()
	c.resolveBodies()
	c.checkCycles()
	c.checkTables()
	c.checkTableFileDag()
	c.checkClaimedNames()
	c.checkNativeMapping()
	c.checkTargetNames()
	c.checkPlatformNames()
	c.assemble()
	if len(c.errs) == 0 {
		c.checkZeroBitPacketArrays()
	}
	c.checkSizes()
	if len(c.errs) > 0 {
		return nil, c.errs
	}
	c.checkRetiredNames()
	if len(c.errs) > 0 {
		return nil, c.errs
	}
	c.checkEmitterNames()
	if len(c.errs) > 0 {
		return nil, c.errs
	}

	// The id comes LAST, from the assembled unit: the projection describes the
	// resolved wire, so it cannot be computed until every bound, every default
	// and every branch has been resolved. Computing it over a unit that failed
	// checking would be meaningless, so it sits after the error gate.
	c.unit.ProtocolId = protocolIdFromProjection(c.unit)

	return c.unit, nil
}

func (c *checker) collectPackage() {
	for _, f := range c.files {
		if f.AST.Package == "" {
			continue // parser already reported it
		}
		if c.unit.Package == "" {
			c.unit.Package = f.AST.Package
			c.checkPackageName(f.AST.Package, f.AST.PkgPos)
		} else if f.AST.Package != c.unit.Package {
			c.errf(f.AST.PkgPos, "package %q does not match the unit's package %q (exactly one package per unit — SPEC §3.2)",
				f.AST.Package, c.unit.Package)
		}
	}
	c.checkViewFileName()
	c.checkCHeaderFileName()
	c.checkFileNames()
	c.checkDerivedFileNames()
}

// checkCHeaderFileName refuses a unit base name that spells a C standard
// header (#521 G-20). The C++ and C emitters both name a unit's packet header
// `<Base>.h`, so `Math.schema` emits `Math.h`, and that file answers
// `#include <math.h>`: on a case-insensitive filesystem always, and on any
// filesystem for the exact spelling, whenever the generated directory is on
// the include path (a `-I` the build has to pass for the generated code to
// compile at all). Measured with clang 21 over a generated `Math.h`:
//
//	shadow.c:1:10: warning: non-portable path to file '<Math.h>'; specified
//	path differs in case from file name on disk
//	shadow.c:2:26: error: call to undeclared library function 'sqrt'
//
// The whole libm surface disappears, and the diagnostic the consumer gets
// never names the schema. The set is the C standard's own and finite, matched
// case-insensitively over `<base>.h` and whole: a name that merely contains
// one keeps it.
//
// The C++ standard headers' bare spellings (`cmath`, `vector`) are NOT in
// scope, because no emitter writes an extensionless file: every generated
// name carries `.h`, `.cpp` or another target's extension, so `Cmath.schema`
// emits `Cmath.h` and answers no `#include <cmath>`. The other generated C++
// and C names all take a suffix before the extension (`<Base>Wire.h`,
// `<Base>Table.h`, `<Base>Block.h`), which no C header spelling reaches.
func (c *checker) checkCHeaderFileName() {
	for _, f := range c.files {
		if !cStandardHeaders[strings.ToLower(f.Base)+".h"] {
			continue
		}
		c.errf(f.AST.PkgPos, "schema file %s generates %s.h, which spells the C standard header <%s.h> and shadows it in the #include search (case-insensitively, so the collision does not need the exact spelling); rename the file (SPEC §4.6)",
			f.Name, f.Base, strings.ToLower(f.Base))
	}
}

// cStandardHeaders is the C standard library's header set, C11 plus C99's
// `stdnoreturn.h` and `iso646.h`, as a generated `<Base>.h` could spell it.
// It is a closed list rather than a pattern: the standard names them all and
// adds one a decade, and a pattern here would take names from every schema
// for free.
var cStandardHeaders = map[string]bool{
	"assert.h": true, "complex.h": true, "ctype.h": true, "errno.h": true,
	"fenv.h": true, "float.h": true, "inttypes.h": true, "iso646.h": true,
	"limits.h": true, "locale.h": true, "math.h": true, "setjmp.h": true,
	"signal.h": true, "stdalign.h": true, "stdarg.h": true, "stdatomic.h": true,
	"stdbool.h": true, "stddef.h": true, "stdint.h": true, "stdio.h": true,
	"stdlib.h": true, "stdnoreturn.h": true, "string.h": true, "tgmath.h": true,
	"threads.h": true, "time.h": true, "uchar.h": true, "wchar.h": true,
	"wctype.h": true,
}

// checkViewFileName refuses a schema file whose generated name would be the
// VIEW FILE's (docs/SPEC-TABLES.md §8.5, §11). The view is one generated pair
// per unit, named capitalize(package) followed by View, and it is the one
// generated name that is not derived from a schema file's own — so a file
// named TabledemoView.schema in package tabledemo would emit TabledemoView.h
// from two sources at once. It is a file-name collision rather than a
// declaration collision, so it is refused naming the FILE. The match ignores
// case: Lobster names the view <package>View (package probe, probeView), and
// a case-insensitive file system holds one file for two spellings (SPEC §4.6,
// File-name safety).
func (c *checker) checkViewFileName() {
	if c.unit.Package == "" {
		return
	}
	view := strings.ToUpper(c.unit.Package[:1]) + c.unit.Package[1:] + "View"
	for _, f := range c.files {
		if strings.EqualFold(f.Base, view) {
			c.errf(f.AST.PkgPos, "schema file %s.schema generates the same name as the unit's view file %s.h "+
				"(the registry is one pair per unit, named for the package — docs/SPEC-TABLES.md §8.5; Lobster spells it %sView.lobster, and the match ignores case) — rename the file",
				f.Base, view, c.unit.Package)
		}
	}
}

// checkNativeMapping refuses a `cpp_native` mapping that can never ride
// (schema#451). The C++ backend takes the mapping at a reference from ANOTHER
// file of the unit only: the hand type derives from the generated basis
// struct and so includes the header the basis is in, and a mapped reference
// inside that same header would be circular (SPEC §4.2, docs/USAGE.md's
// per-language C++ notes). A unit of ONE FILE therefore has nowhere for the
// mapping to apply, and what an author gets today is generated C++ with no
// trace of the attribute and nothing saying so. It is the first thing most
// people try, and a silent no-op is the worst answer available.
//
// A sibling in the declaring file that keeps the basis type stays legal: the
// mapping is off at that one reference and rides at every other, which the
// page states as the rule. What is refused here is the attribute that rides
// NOWHERE, and the file is named because the unit's file count is the fact
// the author has to change.
func (c *checker) checkNativeMapping() {
	if len(c.files) != 1 {
		return
	}
	f := c.files[0]
	for _, d := range f.AST.Decls {
		td, ok := d.(*ast.TypeDecl)
		if !ok {
			continue
		}
		if st := c.structs[td.Name]; st == nil || st.CppNative == "" {
			continue
		}
		for _, a := range td.Attrs {
			if a.Key != "cpp_native" {
				continue
			}
			c.errf(a.Pos, "cpp_native on type %s can never ride: generated C++ takes the mapping at a reference from ANOTHER file of the unit only (the mapped header derives from the generated basis, so a mapped reference inside the basis's own header would be circular), and %s is the unit's only file; move the declarations that reference %s into a second file, or drop the attribute (SPEC §4.2 Native type mapping)",
				td.Name, f.Name, td.Name)
		}
	}
}

// checkPackageName refuses package names that generate uncompilable code —
// the colliding names get a clear diagnostic. The package ident maps to the
// target's namespace/module/package concept verbatim (SPEC §6.1), which exposes
// it to three collision classes no declaration or field name can hit.
func (c *checker) checkPackageName(name string, pos ast.Pos) {
	if langs := c.reservedTargetLangs(name); len(langs) > 0 {
		c.errf(pos, "package name %q is a reserved word in %s (the package ident becomes the target's namespace/module/package name verbatim) — rename the package; no escaping machinery (SPEC §4.6)",
			name, listReservedLangs(langs))
		return
	}
	if cppNamespaceCollisions[name] {
		c.errf(pos, "package name %q collides with a C system header identifier visible at C++ namespace scope (the generated `namespace %s` cannot be declared beside sys/select.h or sys/types.h's %s) — rename the package (SPEC §4.6)",
			name, name, name)
		return
	}
	if libcNamespaceScope[name] {
		c.errf(pos, "package name %q collides with a C standard library identifier visible at C++ namespace scope (the generated `namespace %s` cannot be declared beside libc's %s) — rename the package (SPEC §4.6)",
			name, name, name)
		return
	}
	if name == "main" {
		c.errf(pos, "package name \"main\" makes the generated Go a program package that cannot be imported (\"function main is undeclared in the main package\") — rename the package (SPEC §4.6)")
	}
}

// cppNamespaceCollisions are identifiers the generated C++ cannot use as a
// package name — declaring `namespace <name>` beside sys/select.h or
// sys/types.h collides with the header's own declaration of the same name
// (g++ rejects it) — even though none is a C++ keyword. They are refused only
// at namespace scope, whatever target is generated (SPEC §4.6).
var cppNamespaceCollisions = map[string]bool{
	"select": true,
	"ulong":  true,
	"ushort": true,
}

func (c *checker) collectDecls() {
	for _, f := range c.files {
		for _, d := range f.AST.Decls {
			name := d.DeclName()
			if prev, ok := c.astDecls[name]; ok {
				c.errf(d.DeclPos(), "duplicate declaration %q (first declared at %s; all declaration kinds share one unit-level namespace — SPEC §4.6)",
					name, prev.DeclPos())
				continue
			}
			c.astDecls[name] = d
			c.declFile[name] = f.Base
			if cd, ok := d.(*ast.ConstDecl); ok {
				c.constant[name] = &constEntry{decl: cd}
			}
		}
	}
}

// ---- constant folding (SPEC §4.2: arbitrary precision, fit checks at use) ----

func (c *checker) resolveAllConsts() {
	names := make([]string, 0, len(c.constant))
	for n := range c.constant {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c.resolveConst(n)
	}
}

func (c *checker) resolveConst(name string) *ir.Const {
	e := c.constant[name]
	if e == nil {
		return nil
	}
	switch e.state {
	case 1:
		c.errf(e.decl.Pos, "constant %s is part of a reference cycle (SPEC §4.2: reference cycles are a compile error)", name)
		e.state = 3
		return nil
	case 2:
		return e.out
	case 3:
		return nil
	}
	e.state = 1
	out := &ir.Const{Name: name, Expr: e.decl.Expr, Doc: e.decl.Doc}
	out.Tags, _ = c.qualification("const "+name, "a constant", e.decl.Attrs, nil)

	isFloatType := e.decl.Type == "float32" || e.decl.Type == "float64"
	kind := c.exprKind(e.decl.Expr)
	// A DIAGNOSTIC ABOUT THE VALUE POINTS AT THE VALUE. The three below say
	// something about the expression rather than about the name, and they
	// carried the declaration's own position, so the caret landed on column 1
	// while a range refusal on the same line points at the offending value
	// (#447 F-05). A missing expression keeps the declaration's position:
	// there is nothing else to point at.
	valuePos := e.decl.Pos
	if e.decl.Expr != nil {
		valuePos = e.decl.Expr.ExprPos()
	}

	if kind == kindFloat || isFloatType {
		v, ok := c.evalFloat(e.decl.Expr)
		if !ok {
			e.state = 3
			return nil
		}
		if math.IsInf(v, 0) || math.IsNaN(v) {
			c.errf(valuePos, "constant %s is not a finite float", name)
			e.state = 3
			return nil
		}
		out.IsFloat = true
		out.Float = v
		out.Storage = e.decl.Type
		out.Explicit = e.decl.Type != ""
		if out.Storage == "" {
			out.Storage = "float64"
		}
		if e.decl.Type == "float32" && math.Abs(v) > math.MaxFloat32 {
			c.errf(valuePos, "constant %s value %g does not fit its declared type float32", name, v)
			e.state = 3
			return nil
		}
		if e.decl.Type != "" && !isFloatType {
			// integer-typed constant with a float expression
			c.errf(valuePos, "constant %s has integer type %s but a float expression", name, e.decl.Type)
			e.state = 3
			return nil
		}
	} else {
		v, ok := c.evalInt(e.decl.Expr)
		if !ok {
			e.state = 3
			return nil
		}
		out.Int = v
		out.Storage = e.decl.Type
		out.Explicit = e.decl.Type != ""
		if out.Storage == "" {
			out.Storage = "int64"
		}
		// a float-typed constant always takes the branch above (an integer
		// expression evaluates as a float there), so only integer storage is
		// judged here
		switch {
		case e.decl.Type != "":
			if !fitsStorage(v, e.decl.Type) {
				c.errf(e.decl.Pos, "constant %s value %s does not fit its declared type %s", name, v, e.decl.Type)
				e.state = 3
				return nil
			}
		case !fitsStorage(v, out.Storage):
			// an implicitly-typed constant defaults to int64 storage and was
			// never held to it: a value past the int64 range reached every
			// backend as an int64 constant it cannot represent — an
			// unrepresentable (or constexpr-narrowing) literal in C, C++ and
			// C# (found by FuzzGeneratedCompiles)
			c.errf(e.decl.Pos, "constant %s value %s does not fit int64, the default constant storage — declare an explicit type (const %s uint64 = ...) if a wider range is intended", name, v, name)
			e.state = 3
			return nil
		}
	}
	e.state = 2
	e.out = out
	return out
}

const (
	kindInt = iota
	kindFloat
)

// exprKind infers a constant expression's kind, Go's untyped-constant style:
// float if any float literal or float constant appears in it. The visiting set
// makes it terminate on constant reference cycles (returning int), so the
// resolver's own cycle guard gets to emit the §4.2 diagnostic instead of the
// compiler recursing to a stack overflow.
func (c *checker) exprKind(e ast.Expr) int {
	return c.exprKindV(e, map[string]bool{})
}

func (c *checker) exprKindV(e ast.Expr, visiting map[string]bool) int {
	if e == nil {
		return kindInt // see evalInt — the evaluators reject it with a position
	}
	switch e := e.(type) {
	case *ast.FloatLit:
		return kindFloat
	case *ast.IntLit, *ast.MaxExpr:
		return kindInt
	case *ast.IdentExpr:
		if ce := c.constant[e.Name]; ce != nil && !visiting[e.Name] {
			visiting[e.Name] = true
			// An explicitly float-typed constant is float in EVERY resolution
			// state — the declared type is right there in the AST. Reading it
			// first is what keeps classification order-free (SPEC §4.2: a
			// const "may reference any other const in the unit, order-free
			// across files"). Without it the resolved path honoured the
			// declared type while the shell path re-walked only the
			// expression, so `const Mid float64 = 3` classified as float or
			// int purely by which name sorted first — and a bare referrer
			// then took the integer path and was spuriously REJECTED.
			if ce.decl.Type == "float32" || ce.decl.Type == "float64" {
				return kindFloat
			}
			if ce.state == 2 && ce.out.IsFloat {
				return kindFloat
			}
			if ce.state == 0 {
				if c.exprKindV(ce.decl.Expr, visiting) == kindFloat {
					return kindFloat
				}
			}
		}
		return kindInt
	case *ast.UnaryExpr:
		return c.exprKindV(e.X, visiting)
	case *ast.BinaryExpr:
		if c.exprKindV(e.X, visiting) == kindFloat || c.exprKindV(e.Y, visiting) == kindFloat {
			return kindFloat
		}
		return kindInt
	case *ast.ParenExpr:
		return c.exprKindV(e.X, visiting)
	}
	return kindInt
}

func (c *checker) evalInt(e ast.Expr) (*big.Int, bool) {
	// Defense in depth. Callers are expected to reject a missing expression
	// with a positioned diagnostic before reaching here (see valuedAttr), but
	// a nil that slips through must fail the evaluation, not dereference —
	// the fallthrough below calls e.ExprPos(), which panics on a nil Expr.
	if e == nil {
		return nil, false
	}
	switch e := e.(type) {
	case *ast.IntLit:
		return new(big.Int).Set(e.Value), true
	case *ast.FloatLit:
		c.errf(e.Pos, "float literal in integer context")
		return nil, false
	case *ast.IdentExpr:
		if _, isConst := c.constant[e.Name]; !isConst {
			if _, isDecl := c.astDecls[e.Name]; isDecl {
				c.errf(e.Pos, "%s is not a constant", e.Name)
			} else {
				c.errf(e.Pos, "undefined constant %s", e.Name)
			}
			return nil, false
		}
		out := c.resolveConst(e.Name)
		if out == nil {
			return nil, false
		}
		if out.IsFloat {
			c.errf(e.Pos, "float constant %s in integer context", e.Name)
			return nil, false
		}
		return new(big.Int).Set(out.Int), true
	case *ast.MaxExpr:
		return c.enumMax(e)
	case *ast.UnaryExpr:
		x, ok := c.evalInt(e.X)
		if !ok {
			return nil, false
		}
		return x.Neg(x), true
	case *ast.BinaryExpr:
		x, ok := c.evalInt(e.X)
		if !ok {
			return nil, false
		}
		y, ok := c.evalInt(e.Y)
		if !ok {
			return nil, false
		}
		switch e.Op {
		case "+":
			return x.Add(x, y), true
		case "-":
			return x.Sub(x, y), true
		case "*":
			return x.Mul(x, y), true
		case "/":
			if y.Sign() == 0 {
				c.errf(e.Pos, "division by zero")
				return nil, false
			}
			return x.Quo(x, y), true // truncates toward zero, Go's rule (SPEC §4.2)
		case "%":
			if y.Sign() == 0 {
				c.errf(e.Pos, "division by zero")
				return nil, false
			}
			return x.Rem(x, y), true
		}
	case *ast.ParenExpr:
		return c.evalInt(e.X)
	}
	c.errf(e.ExprPos(), "invalid integer expression")
	return nil, false
}

func (c *checker) evalFloat(e ast.Expr) (float64, bool) {
	if e == nil {
		return 0, false // see evalInt — a nil expression fails, never panics
	}
	switch e := e.(type) {
	case *ast.FloatLit:
		return e.Value, true
	case *ast.IntLit:
		return c.bigIntFloat(e.Value, e.Pos)
	case *ast.IdentExpr:
		if _, isConst := c.constant[e.Name]; !isConst {
			c.errf(e.Pos, "undefined constant %s", e.Name)
			return 0, false
		}
		out := c.resolveConst(e.Name)
		if out == nil {
			return 0, false
		}
		if out.IsFloat {
			return out.Float, true
		}
		return c.bigIntFloat(out.Int, e.Pos) // integer constants convert in float positions (SPEC §4.2)
	case *ast.MaxExpr:
		v, ok := c.enumMax(e)
		if !ok {
			return 0, false
		}
		f, _ := new(big.Float).SetInt(v).Float64()
		return f, true
	case *ast.UnaryExpr:
		x, ok := c.evalFloat(e.X)
		return -x, ok
	case *ast.BinaryExpr:
		x, ok := c.evalFloat(e.X)
		if !ok {
			return 0, false
		}
		y, ok := c.evalFloat(e.Y)
		if !ok {
			return 0, false
		}
		var r float64
		switch e.Op {
		case "+":
			r = x + y
		case "-":
			r = x - y
		case "*":
			r = x * y
		case "/":
			if y == 0 {
				c.errf(e.Pos, "division by zero")
				return 0, false
			}
			r = x / y
		case "%":
			c.errf(e.Pos, "%% is not defined for float expressions (SPEC §4.2)")
			return 0, false
		default:
			c.errf(e.Pos, "invalid float operator %q", e.Op)
			return 0, false
		}
		if math.IsInf(r, 0) || math.IsNaN(r) {
			c.errf(e.Pos, "float constant expression overflows float64")
			return 0, false
		}
		return r, true
	case *ast.ParenExpr:
		return c.evalFloat(e.X)
	}
	c.errf(e.ExprPos(), "invalid float expression")
	return 0, false
}

// bigIntFloat converts an integer constant appearing in a float position
// (SPEC §4.2). The conversion must stay finite: big.Float.Float64 silently
// returns ±Inf for magnitudes beyond the double's range, and a non-finite
// value must never impersonate a constant — the compressed-float triple is
// where one would reach the wire (SPEC §4.6, the non-finite rule).
func (c *checker) bigIntFloat(v *big.Int, pos ast.Pos) (float64, bool) {
	f, _ := new(big.Float).SetInt(v).Float64()
	if math.IsInf(f, 0) {
		c.errf(pos, "integer constant %s does not fit float64", v.String())
		return 0, false
	}
	return f, true
}

// valuedKeys is the UNION of every valued key the language has, on every line
// kind (SPEC §4.2). A bare spelling of any of them is refused by name at every
// line kind rather than taken as a tag, so `| min` on a string(N) field, where
// min was never legal, draws "requires a value" instead of becoming a tag: the
// open namespace must not be able to swallow a typo in the closed one. Adding
// a valued attribute means adding it here, or a bare spelling of it becomes a
// tag.
var valuedKeys = map[string]bool{
	"min":         true,
	"max":         true,
	"resolution":  true,
	"was":         true,
	"json":        true,
	"forms":       true,
	"integrity":   true,
	"cpp_native":  true,
	"cpp_include": true,
}

// fieldKeys is the valued vocabulary a FIELD line takes (SPEC §4.2). Which of
// them a given field may carry is resolveAttrs's business.
var fieldKeys = map[string]bool{"min": true, "max": true, "resolution": true, "was": true, "json": true}

// deprecatedTag is the one TAG the compiler reads (docs/SPEC-TABLES.md
// §2.10). The valueless namespace is open by design (SPEC §4.2) and this does
// not close it: a schema may still spell any tag it likes, and this one
// spelling additionally sets a flag the schema lock and the new-use refusals
// read.
const deprecatedTag = "deprecated"

// requiredTag is the `| required` marker (docs/SPEC-TABLES.md §2.3), read
// the same way deprecatedTag is: a valueless tag a TABLE field reads. It is
// refused, by name, on a packet `type` field and on an optional `?T`
// (resolveField), and every other target refuses the whole construct at
// generation (compiler/generate.go).
const requiredTag = "required"

// qualification reads one line's | section (SPEC §4.2). The VALUELESS entries
// are the line's TAGS, returned in declared order. The VALUED entries are
// returned for the caller, whose own switch decides what each means. takes
// names the valued keys this line PARSES and is what an unknown key's
// diagnostic advertises, so a key the line reads only to refuse it by name is
// passed in refuses instead and stays out of the advertised vocabulary.
// kind names the line for a diagnostic ("a field", "a table declaration").
// Refused here, once for every line kind: a bare spelling of any valued key
// the language has, `doc` in either form (documentation is the /// comment
// above the item, SPEC §4.11), `round` in either form (§4.11), a valued key
// this line does not read at all, a repeated tag, and a repeated valued key.
func (c *checker) qualification(where, kind string, attrs []ast.Attr, takes map[string]bool, refuses ...string) (tags []string, valued []*ast.Attr) {
	reads := takes
	if len(refuses) > 0 {
		reads = map[string]bool{}
		for k := range takes {
			reads[k] = true
		}
		for _, k := range refuses {
			reads[k] = true
		}
	}
	seenTag := map[string]bool{}
	seenKey := map[string]bool{}
	for i := range attrs {
		a := &attrs[i]
		if a.Value == nil {
			switch {
			case a.Key == "doc":
				c.errf(a.Pos, "%s: doc is not a tag. Documentation is the /// comment above the item, and one text has one spelling (SPEC §4.1, §4.11)", where)
			case a.Key == "round":
				c.errf(a.Pos, "%s: round is not part of the language. Rounding is the one fixed-point rule, half away from zero, everywhere (SPEC §4.3, §4.11)", where)
			case valuedKeys[a.Key]:
				c.errf(a.Pos, "%s: attribute %s requires a value, spelled %s = value. A bare identifier right of | is a tag, and %s is a valued key, so it is refused by name rather than taken as one (SPEC §4.2, §4.6)", where, a.Key, a.Key, a.Key)
			case seenTag[a.Key]:
				c.errf(a.Pos, "%s: tag %s repeated. A tag is written once on a line (SPEC §4.2)", where, a.Key)
			default:
				seenTag[a.Key] = true
				tags = append(tags, a.Key)
			}
			continue
		}
		switch {
		case a.Key == "doc":
			c.errf(a.Pos, "%s: doc is not an attribute. Documentation is the /// comment above the item, and one text has one spelling (SPEC §4.1, §4.11)", where)
		case a.Key == "round":
			c.errf(a.Pos, "%s: round is not part of the language. Rounding is the one fixed-point rule, half away from zero, everywhere (SPEC §4.3, §4.11)", where)
		case !reads[a.Key]:
			c.errf(a.Pos, "%s: unknown attribute %q. It is not an attribute %s takes, the valued vocabulary is typed and closed per compiler version, %s, and a tag is a bare identifier (SPEC §4.2)", where, a.Key, kind, vocabulary(takes))
		case seenKey[a.Key]:
			c.errf(a.Pos, "%s: attribute %s repeated (SPEC §4.6)", where, a.Key)
		default:
			seenKey[a.Key] = true
			valued = append(valued, a)
		}
	}
	return tags, valued
}

// tableForms reads a `forms = "wire,json"` declaration (docs/SPEC-TABLES.md
// §2.12): a comma-separated quoted string of form names from the closed
// vocabulary. A form outside it is refused by name; a spelling that is not a
// quoted string is refused too. The table carries exactly the named forms —
// the Go backend honours them, every other backend refuses the whole construct
// by name (compiler/generate.go).
func (c *checker) tableForms(d *ast.TableDecl, st *ir.Struct, a *ast.Attr) {
	lit, ok := a.Value.(*ast.StringLit)
	if !ok || lit.Value == "" {
		c.errf(a.Pos, `forms takes a comma-separated quoted list of form names, e.g. forms = "wire,json" (docs/SPEC-TABLES.md §2.12)`)
		return
	}
	seen := map[string]bool{}
	bad := false
	for raw := range strings.SplitSeq(lit.Value, ",") {
		name := strings.TrimSpace(raw)
		if name == "" {
			c.errf(a.Pos, "table %s: forms = %q contains an empty form name — write a comma-separated list of wire, json, block, cook (docs/SPEC-TABLES.md §2.12)", d.Name, lit.Value)
			bad = true
			continue
		}
		if !ir.IsTableForm(name) {
			c.errf(a.Pos, "table %s: forms = %q names no form — the forms are wire, json, block and cook (docs/SPEC-TABLES.md §2.12)", d.Name, name)
			bad = true
			continue
		}
		if seen[name] {
			c.errf(a.Pos, "table %s: forms = %q repeats form %q — each form may be named at most once (docs/SPEC-TABLES.md §2.12)", d.Name, lit.Value, name)
			bad = true
			continue
		}
		seen[name] = true
		st.Forms = append(st.Forms, name)
	}
	if !bad && !seen["wire"] {
		c.errf(a.Pos, "table %s: forms = %q must include wire — the wire form is always carried (docs/SPEC-TABLES.md §2.12)", d.Name, lit.Value)
	}
}

// tableIntegrity reads an `integrity = "crc32c"` declaration
// (docs/SPEC-TABLES.md §2.14): one quoted check name from the closed
// vocabulary [ir.IsTableIntegrityCheck] reads. A `fixed table` takes it too:
// its form-3 file carries the trailer once per file (§2.14, §3.4), and its
// message-form batch carries it once per batch (§2.14, §3.3).
func (c *checker) tableIntegrity(d *ast.TableDecl, st *ir.Struct, a *ast.Attr) {
	lit, ok := a.Value.(*ast.StringLit)
	if !ok || lit.Value == "" {
		c.errf(a.Pos, `integrity takes one quoted check name, e.g. integrity = "crc32c" (docs/SPEC-TABLES.md §2.14)`)
		return
	}
	if !ir.IsTableIntegrityCheck(lit.Value) {
		c.errf(a.Pos, "table %s: integrity = %q names no check — the checks are crc32c (docs/SPEC-TABLES.md §2.14)", d.Name, lit.Value)
		return
	}
	st.Integrity = lit.Value
}

// vocabulary spells a line kind's valued keys for a diagnostic.
func vocabulary(takes map[string]bool) string {
	if len(takes) == 0 {
		return "and this line takes no valued key at all"
	}
	keys := sortedKeys(takes)
	if len(keys) == 1 {
		return "and here it is " + keys[0] + " alone"
	}
	return "and here it is " + strings.Join(keys[:len(keys)-1], ", ") + " and " + keys[len(keys)-1]
}

func (c *checker) enumMax(e *ast.MaxExpr) (*big.Int, bool) {
	if e.Sel == "Count" {
		return c.declaredCount(e)
	}
	d, ok := c.astDecls[e.Enum]
	if !ok {
		// the generated tag set works in constant expressions too (SPEC §4.2,
		// §4.8): <Union>Type.Max derives from the declared variant count
		// alone, so it resolves during const folding, before any body
		// resolves.
		if max, isGen := c.generatedSetMax(e.Enum); isGen {
			return big.NewInt(max), true
		}
		c.errf(e.Pos, "undefined enum %s in %s.Max", e.Enum, e.Enum)
		return nil, false
	}
	if _, isFlags := d.(*ast.FlagsDecl); isFlags {
		// max-of-what is the exact confusion a flags .Max would invite: the
		// variants are independent bits, not an ordered range with a top
		c.errf(e.Pos, "flags %s has no .Max — a flags declaration is a set of independent bits, not a range with a top; %s.Count names the declared variant count (SPEC §4.2)", e.Enum, e.Enum)
		return nil, false
	}
	ed, ok := d.(*ast.EnumDecl)
	if !ok {
		c.errf(e.Pos, "%s is not an enum — .Max names an enum's max (SPEC §4.2)", e.Enum)
		return nil, false
	}
	en := c.resolveEnum(ed)
	if en == nil {
		return nil, false
	}
	if c.failedEnum[e.Enum] {
		// its own bound never resolved, so en.Max is the fallback variant
		// count, not the declared max — propagating it would fabricate a
		// bound and produce a cascade diagnostic about a value nobody wrote
		return nil, false
	}
	return big.NewInt(en.Max), true
}

// declaredCount resolves F.Count (SPEC §4.2): the DECLARED variant count of a
// flags declaration. An enum has no Count — its variant count is its Max, so
// one number gets one name; E.Count is refused naming the enum.
func (c *checker) declaredCount(e *ast.MaxExpr) (*big.Int, bool) {
	d, ok := c.astDecls[e.Enum]
	if !ok {
		c.errf(e.Pos, "undefined enum or flags %s in %s.Count", e.Enum, e.Enum)
		return nil, false
	}
	switch d := d.(type) {
	case *ast.FlagsDecl:
		fl := c.resolveFlags(d)
		if fl == nil {
			return nil, false
		}
		return big.NewInt(int64(len(fl.Variants))), true
	case *ast.EnumDecl:
		c.errf(e.Pos, "enum %s has no Count — an enum's variant count is its Max, and one number gets one name; write %s.Max (SPEC §4.2)", e.Enum, e.Enum)
		return nil, false
	}
	c.errf(e.Pos, "%s is neither an enum nor a flags declaration — .Count names a declared variant count (SPEC §4.2)", e.Enum)
	return nil, false
}

// generatedSetMax resolves E.Max over the GENERATED tag set (SPEC §4.2,
// §4.8): <Union>Type for a declared union. The max is the member count —
// dense from 1, None = 0.
func (c *checker) generatedSetMax(name string) (int64, bool) {
	if base, ok := strings.CutSuffix(name, "Type"); ok {
		if ud, isUnion := c.astDecls[base].(*ast.UnionDecl); isUnion {
			return int64(len(ud.Variants)), true
		}
	}
	return 0, false
}

// ---- enums and flags ----

func (c *checker) resolveEnumsAndFlags() {
	for _, f := range c.files {
		for _, d := range f.AST.Decls {
			switch d := d.(type) {
			case *ast.EnumDecl:
				c.resolveEnum(d)
			case *ast.FlagsDecl:
				c.resolveFlags(d)
			}
		}
	}
}

func (c *checker) resolveEnum(d *ast.EnumDecl) *ir.Enum {
	if en, ok := c.enums[d.Name]; ok {
		return en
	}
	// In-progress guard, the twin of resolveConst's state machine. An
	// enum's | max = Other.Max resolves Other, which can lead back here —
	// and the memo below is only written at the END, so without this the
	// recursion never terminates. It reached the Go runtime as a raw
	// "fatal error: stack overflow" with no diagnostic and no source
	// position: the compiler dying rather than rejecting bad input.
	if c.resolvingEnum[d.Name] {
		c.errf(d.Pos, "enum %s is part of a reference cycle (SPEC §4.2: reference cycles are a compile error)", d.Name)
		return nil
	}
	if c.resolvingEnum == nil {
		c.resolvingEnum = map[string]bool{}
	}
	c.resolvingEnum[d.Name] = true
	defer delete(c.resolvingEnum, d.Name)

	seen := map[string]bool{}
	var variants, was, docs []string
	var vtags [][]string
	var deprecated []bool
	for _, v := range d.Variants {
		// the three names below are reservedEnumVariant's set, and
		// checkClaimedNames reads the same predicate: a variant that IS the
		// reserved word draws the refusal here and no per-target collision
		// restatement, so one mistake draws one diagnostic.
		if v.Text == "None" {
			c.errf(v.Pos, "variant None is a compile error — every enum has None = 0 implicitly (SPEC §4.2)")
			continue
		}
		if v.Text == "Max" {
			c.errf(v.Pos, "variant Max is a compile error — every generated enum carries its extent as the member Max, the same number E.Max names (SPEC §4.2)")
			continue
		}
		if seen[v.Text] {
			c.errf(v.Pos, "duplicate variant %s", v.Text)
			continue
		}
		seen[v.Text] = true
		variants = append(variants, v.Text)
		docs = append(docs, v.Doc)
		vw, vt := c.variantQualification("enum", d.Name, v, map[string]bool{"was": true})
		was = append(was, vw)
		vtags = append(vtags, vt)
		deprecated = append(deprecated, contains(vt, deprecatedTag))
	}
	// An enum with no variants is LEGAL: it holds only the implicit None = 0,
	// so its wire range is the degenerate [0, 0] and it costs zero bits. That
	// is the same rule a | min = K, max = K field follows, and every runtime
	// supports it — a degenerate range is defined by STANDARD.md and the five
	// serialize ports agree on it.
	//
	// It is useful rather than a curiosity: an enum declared before its
	// variants are known keeps compiling and spends nothing on the wire, and a
	// field typed by it round-trips as None without the schema having to
	// invent a placeholder variant to satisfy the compiler.
	// An enum takes no | max (SPEC §4.2): its wire range is [0, variant
	// count] and nothing widens it. The key is read only so the refusal can
	// name the declaration and the wire rule, rather than falling through to
	// the generic unknown-attribute diagnostic.
	max := int64(len(variants))
	tags, valued := c.qualification("enum "+d.Name, "an enum declaration", d.Attrs, nil, "max")
	for _, a := range valued {
		c.errf(a.Pos, "enum %s takes no | max — an enum's wire range is [0, variant count] and nothing widens it (SPEC §4.2)", d.Name)
	}
	en := &ir.Enum{Name: d.Name, Variants: variants, Was: was, Max: max, StorageBits: ir.StorageBitsFor(max),
		Doc: d.Doc, Tags: tags, VariantDocs: docs, VariantTags: vtags, VariantDeprecated: deprecated}
	c.enums[d.Name] = en
	return en
}

func (c *checker) resolveFlags(d *ast.FlagsDecl) *ir.Flags {
	if fl, ok := c.flagsD[d.Name]; ok {
		return fl
	}
	seen := map[string]bool{}
	var variants, docs []string
	var vtags [][]string
	for _, v := range d.Variants {
		if seen[v.Text] {
			c.errf(v.Pos, "duplicate variant %s", v.Text)
			continue
		}
		seen[v.Text] = true
		variants = append(variants, v.Text)
		docs = append(docs, v.Doc)
		_, vt := c.variantQualification("flags", d.Name, v, nil)
		vtags = append(vtags, vt)
	}
	if len(variants) == 0 {
		c.errf(d.Pos, "flags %s has no variants", d.Name)
	}
	if len(variants) > 64 {
		c.errf(d.Pos, "flags %s has %d variants — one bit per variant, up to 64 (SPEC §4.2)", d.Name, len(variants))
	}
	bits := len(variants)
	tags, valued := c.qualification("flags "+d.Name, "a flags declaration", d.Attrs, map[string]bool{"max": true})
	for _, a := range valued {
		v, ok := c.evalInt(a.Value)
		if !ok {
			continue
		}
		if !v.IsInt64() || v.Int64() < int64(bits) || v.Int64() > 64 {
			c.errf(a.Pos, "flags %s | max = %s must be in [%d, 64]", d.Name, v, bits)
			continue
		}
		bits = int(v.Int64())
	}
	fl := &ir.Flags{Name: d.Name, Variants: variants, WireBits: bits,
		Doc: d.Doc, Tags: tags, VariantDocs: docs, VariantTags: vtags}
	c.flagsD[d.Name] = fl
	return fl
}

// ---- type bodies ----

func (c *checker) resolveBodies() {
	// shells first so composition can reference in any order
	for _, f := range c.files {
		for _, d := range f.AST.Decls {
			switch d := d.(type) {
			case *ast.TypeDecl:
				st := &ir.Struct{Name: d.Name, Doc: d.Doc}
				var valued []*ast.Attr
				st.Tags, valued = c.qualification("type "+d.Name, "a type declaration", d.Attrs, map[string]bool{"cpp_native": true, "cpp_include": true}, "was")
				for _, a := range valued {
					switch a.Key {
					case "cpp_native":
						// C++ native type mapping (SPEC §4.2): generated C++
						// refers to this type by the mapped GLOBAL name, so a
						// hand math type deriving from the generated basis can
						// live in storage directly. The mapping is C++-only;
						// every other target ignores it.
						id, ok := a.Value.(*ast.IdentExpr)
						if !ok {
							c.errf(a.Pos, "cpp_native takes an identifier: the global C++ type name (SPEC §4.2 Native type mapping)")
							continue
						}
						st.CppNative = id.Name
					case "cpp_include":
						lit, ok := a.Value.(*ast.StringLit)
						if !ok {
							c.errf(a.Pos, `cpp_include takes a quoted header path, e.g. cpp_include = "core_vector.h" (SPEC §4.2 Native type mapping)`)
							continue
						}
						if !oneHeaderPath(lit.Value) {
							c.errf(a.Pos, `cpp_include takes one non-empty header path, holding no control byte, double quote or backslash, so the generated #include "<value>" is exactly one directive (SPEC §4.2 Native type mapping)`)
							continue
						}
						st.CppInclude = lit.Value
					case "was":
						// a `type` has no node type id on the table wire: it
						// is held by value, so a rename orphans no stored
						// record and there is no identity for `was` to keep
						// (docs/SPEC-TABLES.md §5)
						c.errf(a.Pos, "type %s: was on a type declaration is refused — a type rides by value and has no node type id on the table wire, so a rename there orphans no stored record; was on a declaration is a table's (docs/SPEC-TABLES.md §5)", d.Name)
					}
				}
				if (st.CppNative == "") != (st.CppInclude == "") {
					c.errf(d.Pos, "cpp_native and cpp_include go together: the mapped name needs the header that declares it (SPEC §4.2 Native type mapping)")
				}
				c.structs[d.Name] = st
			case *ast.TableDecl:
				// tables share the struct shape but live beside the packet
				// decls, never among them (docs/SPEC-TABLES.md): the packet wire,
				// the projection and the protocol id do not know they exist
				// THE CLASS IS DECLARED, never inferred (docs/SPEC-TABLES.md
				// §2.2): `fixed table` is the fixed wire and a variable table
				// is the variable one, and checkFixedTableClosures below
				// refuses a fixed table whose closure cannot hold the class.
				st := &ir.Struct{Name: d.Name, IsTable: true, FixedDeclared: d.Fixed, Doc: d.Doc}
				var tvalued []*ast.Attr
				st.Tags, tvalued = c.qualification("table "+d.Name, "a table declaration", d.Attrs, map[string]bool{"was": true, "forms": true, "json": true, "integrity": true})
				for _, a := range tvalued {
					if a.Key == "json" {
						// the ARRAY ROOT (docs/SPEC-TABLES.md §16.10): a text
						// form fact, kept out of the rename switch below so
						// it never touches the wire identity
						c.tableJsonRoot(d, st, a)
						continue
					}
					if a.Key == "integrity" {
						// the file's CHECKSUM TRAILER (docs/SPEC-TABLES.md
						// §2.14): framing, kept out of the rename switch
						// below so it never touches the wire identity
						c.tableIntegrity(d, st, a)
						continue
					}
					if a.Key == "forms" {
						// the table's FORM declaration (docs/SPEC-TABLES.md
						// §2.12). A `forms` is not a `was`: dispatching by key
						// here keeps it out of the rename switch below, so a
						// declared form never touches WasName and can never
						// move the wire identity (docs/SPEC-TABLES.md §3.1,
						// §5).
						c.tableForms(d, st, a)
						continue
					}
					// the table's RENAME (docs/SPEC-TABLES.md §5): its node
					// type id stays the hash of the OLD name, so every
					// stored record of that name still reads as this table
					lit, ok := a.Value.(*ast.StringLit)
					switch {
					case !ok:
						c.errf(a.Pos, `was takes the table's old name as a quoted string, e.g. was = "Vessel" (docs/SPEC-TABLES.md §5)`)
					case lit.Value == "":
						c.errf(a.Pos, "was = \"\" names nothing — was records the table's old name after a rename (docs/SPEC-TABLES.md §5)")
					case lit.Value == d.Name:
						c.errf(a.Pos, "table %s: was = %q names the table's own current name — was records the OLD name after a rename; drop the attribute until one happens (docs/SPEC-TABLES.md §5)", d.Name, lit.Value)
					default:
						st.WasName = lit.Value
					}
				}
				c.tables[d.Name] = st
			case *ast.UnionDecl:
				// the shell first, so fields can reference the union in any
				// order; variants resolve in the second pass below. Max and
				// storage come from the declared count alone — zero variants
				// is legal, the empty-enum rule (SPEC §4.8): tag range [0, 0],
				// zero bits.
				un := &ir.Union{
					Name:        d.Name,
					Max:         int64(len(d.Variants)),
					StorageBits: ir.StorageBitsFor(int64(len(d.Variants))),
					Doc:         d.Doc,
				}
				un.Tags, _ = c.qualification("union "+d.Name, "a union declaration", d.Attrs, nil)
				c.unions[d.Name] = un
			}
		}
	}
	for _, f := range c.files {
		for _, d := range f.AST.Decls {
			switch d := d.(type) {
			case *ast.TypeDecl:
				c.structs[d.Name].Fields, c.structs[d.Name].Items = c.resolveBody(d.Name, d.Body, false)
			case *ast.TableDecl:
				c.mapEntries = nil
				c.tables[d.Name].Fields, c.tables[d.Name].Items = c.resolveBody(d.Name, d.Body, true)
				if c.tables[d.Name].JsonArray {
					c.checkArrayRoot(d, c.tables[d.Name])
				}
				if len(c.mapEntries) > 0 {
					for _, entry := range c.mapEntries {
						entry.Forms = append([]string(nil), c.tables[d.Name].Forms...)
					}
					c.mapEntriesFor[d.Name] = c.mapEntries
					c.mapEntries = nil
				}
			case *ast.UnionDecl:
				c.resolveUnion(d)
			}
		}
	}
	// an array-root table no pointer may target (docs/SPEC-TABLES.md §16.10)
	c.checkArrayRootTargets()
}

// resolveUnion fills a union shell's variants (SPEC §4.8): names checked over
// the EXPORTED spelling (None/Max reserved post-mapping, uniqueness
// post-mapping — box_a and boxA both export BoxA), payloads restricted to
// declared types. Count is an ordinary arm name: a tag enum carries no Count.
func (c *checker) resolveUnion(d *ast.UnionDecl) {
	un := c.unions[d.Name]
	seen := map[string]ast.Pos{}
	for _, v := range d.Variants {
		exported := ir.GoExportName(v.Name)
		switch exported {
		case "None":
			c.errf(v.Pos, "variant %s is a compile error — every union has None = 0 implicitly, checked over the exported spelling (SPEC §4.8)", v.Name)
			continue
		case "Max":
			c.errf(v.Pos, "variant %s is a compile error — every generated union tag enum carries its extent as the member Max, checked over the exported spelling (SPEC §4.8, §4.2)", v.Name)
			continue
		case "Type":
			c.errf(v.Pos, "variant %s is a compile error — its exported spelling is Type, the tag member's own name in the Go and C# representations; rename at the source (SPEC §4.8)", v.Name)
			continue
		case d.Name:
			// C# refuses a member named after its enclosing class (CS0542)
			c.errf(v.Pos, "variant %s is a compile error — its exported spelling equals the union's own name, which C# refuses (CS0542); rename at the source (SPEC §4.6)", v.Name)
			continue
		}
		if langs := c.reservedTargetLangsGoEscaped(v.Name); len(langs) > 0 {
			c.errf(v.Pos, "variant %s is a reserved word in %s — rename at the source, no escaping machinery (SPEC §4.6)", v.Name, listReservedLangs(langs))
			continue
		}
		c.checkJavaScriptObjectMember(v.Name, v.Pos, "union arm", "a union arm")
		if prev, dup := seen[exported]; dup {
			c.errf(v.Pos, "duplicate variant %s in union %s (first at %s; names are unique AFTER export mapping — both become %s) (SPEC §4.8)",
				v.Name, d.Name, prev, exported)
			continue
		}
		// the Go target's struct member spells the arm with Go's
		// initialisms (internal/goname), so two arms the shared mapping
		// keeps apart (id, i_d) may still be one Go member
		goSpelled := "\x00go:" + goname.Member(v.Name)
		if prev, dup := seen[goSpelled]; dup {
			c.errf(v.Pos, "duplicate variant %s in union %s (first at %s; names are unique AFTER export mapping — both become %s in the generated Go) (SPEC §4.8)",
				v.Name, d.Name, prev, goname.Member(v.Name))
			continue
		}
		seen[exported] = v.Pos
		seen[goSpelled] = v.Pos

		arm := c.resolveArm(d.Name, v)
		if arm == nil && v.Arm != nil {
			continue // the arm was diagnosed above
		}
		// Ref names the DECLARATION an arm's payload is, when it is one: a
		// `type` or, inside a table closure, a `table` (docs/SPEC-TABLES.md
		// §2.6). Every other arm carries its field line and nothing else.
		out := ir.UnionVariant{Name: v.Name, F: arm, Doc: v.Doc}
		// THE ARM'S RENAME (docs/SPEC-TABLES.md §5) and its TAGS (§8.1): on an
		// arm with a payload the field line carries both, since an arm IS a
		// field line, and on a payload-free arm the name's own section does
		if arm != nil {
			out.WasName, out.Tags = arm.WasName, arm.Tags
		} else {
			out.WasName, out.Tags = c.variantQualification("union", d.Name, ast.Name{Text: v.Name, Pos: v.Pos, Attrs: v.Attrs}, map[string]bool{"was": true})
		}
		if arm != nil && arm.Type.Kind == ir.TNamed {
			if st, isStruct := arm.Type.Ref.(*ir.Struct); isStruct {
				out.Type, out.Ref = arm.Type.Name, st
			}
		}
		un.Variants = append(un.Variants, out)
	}
	// dropped variants (duplicates, bad payloads) already errored; Max and
	// storage stay the DECLARED count so cascade diagnostics do not invent a
	// second wire shape — the unit is refused either way.
}

// resolveArm resolves one arm as a FIELD LINE (SPEC §4.8,
// docs/SPEC-TABLES.md §2.6) and refuses at the arm what an arm may not carry.
// The field production admits every spelling, so each refusal here names the
// arm and the reason, the way §2.3's `?` refusals do.
//
// `inTable` is true for every arm: a `table` arm and a POINTER arm are legal
// spellings, and the two refusals that keep them inside a table closure — a
// `type` body holding such a union, and one no table reaches — belong to the
// field and the closure, not to the arm.
func (c *checker) resolveArm(union string, v ast.UnionVariant) *ir.Field {
	if v.Arm == nil {
		return nil // a PAYLOAD-FREE arm: the name and its section are the whole of it (SPEC §4.8)
	}
	where := fmt.Sprintf("union %s: arm %s", union, v.Name)
	if v.Arm.Default != nil {
		c.errf(v.Arm.Pos, "%s takes no specified default — an arm ZERO-ESTABLISHES at selection, which is the one rule (SPEC §5, §4.8); a default at selection is a named follow-on (docs/SPEC-TABLES.md §15)", where)
		return nil
	}
	if v.Arm.Type.Optional {
		c.errf(v.Arm.Pos, "%s: ? on an arm is refused — SELECTION IS THE ARM'S PRESENCE, and the union's None is the absence one level up; drop the ? (docs/SPEC-TABLES.md §2.6, §15)", where)
		return nil
	}

	c.arm = where
	f := c.resolveField(union, v.Arm, true)
	c.arm = ""
	if f == nil {
		return nil
	}
	switch {
	case f.JsonKey != "":
		c.errf(v.Arm.Pos, "%s: json on an arm is a named follow-on — an arm's own name is its key in the text form (docs/SPEC-TABLES.md §2.6, §16.2, §15)", where)
		return nil
	case f.KeyEnum != "":
		c.errf(v.Arm.Pos, "%s: an enum-keyed array is not an arm — a keyed body elides slots by name, and its None slot wants its rule stated before it is wire; declare [..N]T or [N]T (docs/SPEC-TABLES.md §2.6, §3.2, §15)", where)
		return nil
	case f.Array != ir.ArrayNone && !f.Type.Pointer && armNamesTable(f):
		// `[..N]T` and `[N]T` over a table T: the walks descend a table arm
		// as ONE body, the extent asks Body(), which an array arm is not,
		// and the tool's edge walk skips the shape, so it is refused until
		// it is ruled (schema#579)
		c.errf(v.Arm.Pos, "%s: an array of tables is not an arm — a union arm is one table, not an array of tables (docs/SPEC-TABLES.md §2.6); declare a table holding the array and make that table the arm (§15)", where)
		return nil
	}
	return f
}

// armNamesTable reports an arm whose element type is a declared `table`.
func armNamesTable(f *ir.Field) bool {
	st, ok := f.Type.Ref.(*ir.Struct)
	return ok && st.IsTable
}

type scopeFrame struct {
	fields map[string]*ir.Field
}

// condFrame is one enclosing branch as the block under it sees it: the
// condition field's name, the value the branch fixes that field to, the way a
// diagnostic spells the guard, and where it is. A branch under an enclosing
// guard on the SAME name and the OTHER value is unreachable (schema#268), and
// this is what the walk carries down to see that.
type condFrame struct {
	name string
	want bool
	desc string
	pos  ast.Pos
}

func (c *checker) resolveBody(owner string, body *ast.Block, inTable bool) ([]*ir.Field, []ir.Item) {
	var out []*ir.Field
	names := map[string]ast.Pos{}
	var walk func(b *ast.Block, guard string, scopes []*scopeFrame, conds []condFrame) []ir.Item
	walk = func(b *ast.Block, guard string, scopes []*scopeFrame, conds []condFrame) []ir.Item {
		var items []ir.Item
		frame := scopes[len(scopes)-1]
		for _, item := range b.Items {
			switch item := item.(type) {
			case *ast.Field:
				if prev, dup := names[item.Name]; dup {
					c.errf(item.Pos, "duplicate field %s in %s (first at %s) — one name, one field, including across branch sides (SPEC §4.6)",
						item.Name, owner, prev)
					continue
				}
				names[item.Name] = item.Pos
				f := c.resolveField(owner, item, inTable)
				if f == nil {
					continue
				}
				f.Guard = guard
				out = append(out, f)
				frame.fields[item.Name] = f
				items = append(items, &ir.FieldItem{F: f})
			case *ast.IfItem:
				cond := c.lookupScope(scopes, item.Cond.Text)
				switch {
				case cond == nil:
					c.errf(item.Cond.Pos, "if condition %s must be a bool field declared earlier in the same or an enclosing block (the dominance rule, SPEC §4.5)", item.Cond.Text)
				case cond.Type.Kind != ir.TBool || cond.Array != ir.ArrayNone:
					c.errf(item.Cond.Pos, "if condition %s must be a bool field (SPEC §4.6)", item.Cond.Text)
				case cond.Deprecated:
					// A NEW USE OF A DEPRECATED FIELD (docs/SPEC-TABLES.md
					// §2.10). A guard is the one construct in the language
					// that reads another field's VALUE, and a deprecated
					// field's value is whatever a writer that no longer knows
					// about it left there — so a branch taken on one decides
					// the shape of a body by accident.
					c.errf(item.Cond.Pos, "if condition %s names a field marked `| deprecated` — a deprecated field is retired in place: its slot stays, nothing new may name it, and a guard is a NEW USE (docs/SPEC-TABLES.md §2.10); guard on a live field, or drop the marker", item.Cond.Text)
				}
				// the branch condition, spelled the way the reflection
				// descriptors spell it: at_rest, !at_rest, active &&
				// has_target. One spelling for the guard a reader meets in a
				// storage comment and the guard a table-JSON walker parses at
				// runtime (SPEC §4.5).
				and := func(outer, inner string) string {
					if outer == "" {
						return inner
					}
					return outer + " && " + inner
				}
				pos, negated := item.Cond.Text, "!"+item.Cond.Text
				if item.Neg {
					pos, negated = negated, pos
				}
				// A BRANCH THAT CONTRADICTS AN ENCLOSING GUARD IS REFUSED
				// (schema#268). Nested guards conjoin, so the then side of
				// `if !on` under `if on` emits `value.on && !value.on`, which
				// clang refuses in the generated header under -Werror
				// (-Wtautological-negation-compare) and which no target ever
				// takes. The check enters each side separately, so the legal
				// half of a nested if/else stays legal.
				thenConds := c.enterCond(conds, item.Cond, "if "+pos, !item.Neg)
				br := &ir.Branch{Neg: item.Neg, Cond: item.Cond.Text}
				br.Then = walk(item.Then, and(guard, pos), append(scopes, &scopeFrame{fields: map[string]*ir.Field{}}), thenConds)
				if item.Else != nil {
					elseConds := c.enterCond(conds, item.Cond, "the else of if "+pos, item.Neg)
					br.Else = walk(item.Else, and(guard, negated), append(scopes, &scopeFrame{fields: map[string]*ir.Field{}}), elseConds)
				}
				items = append(items, br)
			case *ast.ConstField:
				if inTable {
					c.errf(item.Pos, "const(value, bits) is a packet-wire construct — a table's wire is `id reference, kind, payload` against the id table, with no bit positions; remove it from table %s (docs/SPEC-TABLES.md §3)", owner)
					continue
				}
				bits, ok := c.evalWidth(item.Bits, "const width")
				if !ok {
					continue
				}
				v, ok := c.evalInt(item.Value)
				if !ok {
					continue
				}
				if v.Sign() < 0 || v.BitLen() > int(bits) {
					c.errf(item.Pos, "const value %s does not fit %d bits (SPEC §4.6)", v, bits)
					continue
				}
				items = append(items, &ir.ConstItem{Value: v, Bits: bits}) // wire-only: no storage
			case *ast.ReservedItem:
				if inTable {
					c.errf(item.Pos, "reserved(bits) is a packet-wire construct — a table's wire is `id reference, kind, payload` against the id table, with no bit positions; remove it from table %s (docs/SPEC-TABLES.md §3)", owner)
					continue
				}
				if bits, ok := c.evalWidth(item.Bits, "reserved width"); ok {
					items = append(items, &ir.ReservedItem{Bits: bits})
				}
			case *ast.AlignItem:
				if inTable {
					c.errf(item.Pos, "align is a packet-wire construct — a table's wire is `id reference, kind, payload` against the id table, with no bit positions; remove it from table %s (docs/SPEC-TABLES.md §3)", owner)
					continue
				}
				items = append(items, &ir.AlignItem{})
			}
		}
		return items
	}
	items := walk(body, "", []*scopeFrame{{fields: map[string]*ir.Field{}}}, nil)
	return out, items
}

// enterCond records the guard a branch enters and refuses one that no value
// of its condition field satisfies (schema#268): an enclosing guard on the
// same name already fixed that field the other way, the two conjoin in every
// generated target, and nothing under the branch is ever written or read.
// C++ says so at the header, where clang reads `value.on && !value.on` and
// refuses it under -Werror; the other eight targets say nothing at all, which
// is why the answer belongs here.
//
// The frames are compared by NAME, which is the whole identity a condition
// has: one body's field names are unique across branch sides (SPEC §4.6), so
// a name in an enclosing frame is the same field this branch names.
func (c *checker) enterCond(conds []condFrame, cond ast.Name, desc string, want bool) []condFrame {
	for _, outer := range conds {
		if outer.name != cond.Text || outer.want == want {
			continue
		}
		c.errf(cond.Pos, "%s can never ride: it is nested inside %s at %s, which fixes %s the other way, so no field under it is ever written (the dominance rule, SPEC §4.5)",
			desc, outer.desc, outer.pos, cond.Text)
		break
	}
	return append(conds[:len(conds):len(conds)], condFrame{name: cond.Text, want: want, desc: desc, pos: cond.Pos})
}

func (c *checker) lookupScope(scopes []*scopeFrame, name string) *ir.Field {
	for _, scope := range slices.Backward(scopes) {
		if f, ok := scope.fields[name]; ok {
			return f
		}
	}
	return nil
}

func (c *checker) evalWidth(e ast.Expr, what string) (int64, bool) {
	v, ok := c.evalInt(e)
	if !ok {
		return 0, false
	}
	if !v.IsInt64() || v.Int64() < 1 || v.Int64() > 64 {
		c.errf(e.ExprPos(), "%s %s outside [1, 64] (SPEC §4.6)", what, v)
		return 0, false
	}
	return v.Int64(), true
}

// timestampWord is the contextual type word of SPEC §4.13.
const timestampWord = "timestamp"

// checkTimestampSpelling is the scope of the `timestamp` kind (SPEC §4.13,
// docs/SPEC-TABLES.md §2.11): a BARE field of a table body, and nothing else.
// Every other placement is refused BY NAME here, once, so no emitter meets a
// timestamp it was not specified to carry: a packet `type` has no wire for it
// yet, and an array, an optional, a union arm, a map value and a specified
// default are each follow-ons that take their own rule.
func (c *checker) checkTimestampSpelling(owner string, f *ast.Field, inTable bool) bool {
	switch {
	case f.Name == ir.MapValueFieldName && strings.HasSuffix(owner, "Entry") && c.astDecls[owner] == nil:
		c.errf(f.Type.Pos, "a map of timestamp values is a named follow-on — timestamp is a bare table field in this major (SPEC §4.13, docs/SPEC-TABLES.md §2.11)")
	case !inTable:
		c.errf(f.Type.Pos, "field %s: timestamp is a TABLE field type — the table wire carries it as nanoseconds since the Unix epoch and the packet wire does not yet, so a `type` cannot declare one; hold it in a table body (SPEC §4.13, docs/SPEC-TABLES.md §2.11)", f.Name)
	case c.arm != "":
		c.errf(f.Type.Pos, "%s: timestamp is a bare table field and not a union arm payload yet (SPEC §4.13, docs/SPEC-TABLES.md §2.11)", c.arm)
	case f.Array != nil:
		c.errf(f.Type.Pos, "field %s: an array of timestamp is a named follow-on — timestamp is a bare table field in this major (SPEC §4.13, docs/SPEC-TABLES.md §2.11)", f.Name)
	case f.Type.Optional:
		c.errf(f.Type.Pos, "field %s: ?timestamp is a named follow-on — the zero time is the absence timestamp already has; declare the bare field (SPEC §4.13, docs/SPEC-TABLES.md §2.11)", f.Name)
	case f.Default != nil:
		c.errf(f.Default.ExprPos(), "field %s: a timestamp takes no specified default — its fresh value is the zero time, 1970-01-01T00:00:00Z, everywhere (SPEC §4.13)", f.Name)
	default:
		return true
	}
	return false
}

func (c *checker) resolveField(owner string, f *ast.Field, inTable bool) *ir.Field {
	if f.Map != nil {
		// `ships map[string(32)]ShipConfig` — a MAP (docs/SPEC-TABLES.md
		// §2.8). The construct hangs off the generated entry, so it resolves
		// on its own path and comes back as an ir.TMap field.
		return c.resolveMapField(owner, f, inTable)
	}
	if f.Array != nil && (f.Type.ElemOptional || f.Type.Kind == ast.ScalarString && !f.Type.Pointer) {
		// `rules [..16]string(64)` — a TEXT LIST (docs/SPEC-TABLES.md §2.13),
		// and `[..N]?T` for every other element, refused by name
		return c.resolveTextListField(owner, f, inTable)
	}
	out := &ir.Field{Name: f.Name, Doc: f.Doc}

	// scalar type
	switch f.Type.Kind {
	case ast.ScalarInt:
		out.Type = ir.FieldType{Kind: ir.TInt, Signed: f.Type.Signed, Width: f.Type.Width}
	case ast.ScalarBool:
		out.Type = ir.FieldType{Kind: ir.TBool}
	case ast.ScalarFloat32:
		out.Type = ir.FieldType{Kind: ir.TFloat32}
	case ast.ScalarFloat64:
		out.Type = ir.FieldType{Kind: ir.TFloat64}
	case ast.ScalarBits:
		w, ok := c.evalWidth(f.Type.Arg, "bits width")
		if !ok {
			return nil
		}
		out.Type = ir.FieldType{Kind: ir.TBits, Width: int(w)}
	case ast.ScalarFixed:
		// fixed(I, F) — SIGNED — and its unsigned sibling
		// ufixed(I, F): the storage is an integer of exactly I+F
		// bits; for fixed the sign bit counts toward I, for ufixed there is no
		// sign bit and the whole-unit domain is [0, 2^I). Both mirror
		// serialize_fixed's static_asserts (SPEC §4.3, §4.6) — I >= 1 is the
		// runtime's own unconditional requirement, unsigned included.
		spelling := "fixed"
		if !f.Type.Signed {
			spelling = "ufixed"
		}
		iv, ok1 := c.evalInt(f.Type.Arg)
		fv, ok2 := c.evalInt(f.Type.Arg2)
		if !ok1 || !ok2 {
			return nil
		}
		if !iv.IsInt64() || iv.Int64() < 1 {
			if f.Type.Signed {
				c.errf(f.Type.Pos, "fixed(%s, %s): at least one integer bit is required — the sign bit counts toward I (SPEC §4.6)", iv, fv)
			} else {
				c.errf(f.Type.Pos, "ufixed(%s, %s): at least one integer bit is required — the runtime's own floor, unsigned included (SPEC §4.6)", iv, fv)
			}
			return nil
		}
		if fv.Sign() < 0 || !fv.IsInt64() {
			c.errf(f.Type.Pos, "%s(%s, %s): fractional bits cannot be negative (SPEC §4.6)", spelling, iv, fv)
			return nil
		}
		total := iv.Int64() + fv.Int64()
		switch total {
		case 8, 16, 32, 64, 128:
		default:
			c.errf(f.Type.Pos, "%s(%s, %s): I + F = %d must equal a storage width — 8, 16, 32, 64 or 128 (SPEC §4.6)", spelling, iv, fv, total)
			return nil
		}
		out.Type = ir.FieldType{Kind: ir.TFixed, Signed: f.Type.Signed, Width: int(total),
			IntBits: int(iv.Int64()), FracBits: int(fv.Int64())}
	case ast.ScalarString, ast.ScalarWString, ast.ScalarBytes:
		if f.Type.Kind == ast.ScalarWString {
			fix := "string(N)"
			if f.Type.Pointer {
				fix = "*string"
			}
			c.errf(f.Type.Pos, wstringRefusalMsg, fix)
			return nil
		}
		minN := int64(1)
		what := "bytes"
		k := ir.TBytes
		if f.Type.Kind == ast.ScalarString {
			minN = 2
			what = "string"
			k = ir.TString
		}
		if f.Type.Unbounded && !f.Type.Pointer {
			// a bare `string` — UNBOUNDED text (docs/SPEC-TABLES.md §2.13.1):
			// legal as a text-list element and a map key, through this one
			// path, and refused by name everywhere else
			if !c.unboundedText {
				c.refuseBareString(owner, f, inTable)
				return nil
			}
			out.Type = ir.FieldType{Kind: ir.TString, Unbounded: true}
			break
		}
		if f.Type.Pointer {
			// `*bytes` / `*string` — a BYTE BUFFER at its used size
			// (docs/SPEC-TABLES.md §2.5): a pointer to a blob node, under
			// every rule a pointer lives under
			if !c.checkBlobSpelling(f, what, inTable) {
				return nil
			}
			out.Type = ir.FieldType{Kind: k, Pointer: true}
			break
		}
		n, ok := c.evalInt(f.Type.Arg)
		if !ok {
			return nil
		}
		if !n.IsInt64() || n.Int64() < minN {
			c.errf(f.Type.Pos, "%s(%s): N below %d (SPEC §4.6)", what, n, minN)
			return nil
		}
		if n.Int64() > math.MaxInt32 {
			c.errf(f.Type.Pos, "%s(%s): N above %d — lengths live in int32 storage and the count's integer range is the bound (SPEC §4.3, §6.1)", what, n, math.MaxInt32)
			return nil
		}
		out.Type = ir.FieldType{Kind: k, Size: n.Int64(), SizeExpr: f.Type.Arg}
	case ast.ScalarNamed:
		d, ok := c.astDecls[f.Type.Name]
		if !ok && f.Type.Name == timestampWord && !f.Type.Pointer {
			// `timestamp` is a CONTEXTUAL type word, not a reserved one (SPEC
			// §4.13): the parser hands it over as a name, and a name no
			// declaration claims is the kind. A field may still be called
			// timestamp, and a declaration of that name still wins.
			if !c.checkTimestampSpelling(owner, f, inTable) {
				return nil
			}
			// an int64 count of nanoseconds: the width and the sign are the
			// storage's, and the projection renders them beside its own kind
			out.Type = ir.FieldType{Kind: ir.TInt, Signed: true, Width: 64, Timestamp: true}
			break
		}
		if !ok {
			c.errf(f.Type.Pos, "undefined type %s", f.Type.Name)
			return nil
		}
		if f.Type.Pointer && !c.checkPointerSpelling(f, inTable, d) {
			return nil
		}
		switch d.(type) {
		case *ast.TypeDecl:
			out.Type = ir.FieldType{Kind: ir.TNamed, Name: f.Type.Name, Ref: c.structs[f.Type.Name]}
		case *ast.TableDecl:
			if !inTable {
				c.errf(f.Type.Pos, "%s is a table, not a wire type — tables live on the TABLE wire and cannot ride in a `type`; declare the field's type with `type`, or move the declaring type to a `table` (docs/SPEC-TABLES.md)", f.Type.Name)
				return nil
			}
			out.Type = ir.FieldType{Kind: ir.TNamed, Name: f.Type.Name, Ref: c.tables[f.Type.Name], Pointer: f.Type.Pointer}
		case *ast.EnumDecl:
			out.Type = ir.FieldType{Kind: ir.TNamed, Name: f.Type.Name, Ref: c.enums[f.Type.Name]}
		case *ast.FlagsDecl:
			out.Type = ir.FieldType{Kind: ir.TNamed, Name: f.Type.Name, Ref: c.flagsD[f.Type.Name]}
		case *ast.UnionDecl:
			un := c.unions[f.Type.Name]
			if !inTable && un.TableClosureOnly() {
				// a union declared for the TYPE wire takes `type` payloads
				// only: types are value semantics and their wire is
				// positional, and an arm that is not a declared `type` is a
				// table-closure construct (docs/SPEC-TABLES.md §2.6, §11)
				c.errf(f.Type.Pos, "%s has the arm %s, and a union in a `type` body takes `type` payloads only — types are value semantics, and an arm that is not a declared type has no packet wire yet; hold the union in a table body, or make the arm a type (docs/SPEC-TABLES.md §2.6, §11, §15)",
					f.Type.Name, un.GeneralArm())
				return nil
			}
			// THE FIELD NAMED THE UNION, whatever becomes of the field.
			// checkTableArmsReached reads this rather than the surviving IR:
			// a field refused for any other reason — `?U` is the one a reader
			// meets — used to vanish from the reachability walk, so one
			// refusable mistake drew a SECOND error saying no table reaches
			// the union and telling the author to hold it in a table body,
			// which is what the line under the first error already did
			// (#521 G-09).
			if c.arm == "" {
				if c.unionNamedBy == nil {
					c.unionNamedBy = map[string][]string{}
				}
				c.unionNamedBy[f.Type.Name] = append(c.unionNamedBy[f.Type.Name], owner)
			}
			out.Type = ir.FieldType{Kind: ir.TNamed, Name: f.Type.Name, Ref: un}
		default:
			c.errf(f.Type.Pos, "%s is not a type", f.Type.Name)
			return nil
		}
	}

	// the OPTIONAL prefix (docs/SPEC-TABLES.md §2.3)
	if f.Type.Optional {
		if !c.checkOptionalSpelling(f, out, inTable) {
			return nil
		}
		out.Type.Optional = true
	}

	// array bound
	if f.Array != nil {
		switch out.Type.Kind {
		case ir.TString, ir.TBytes, ir.TBits:
			c.errf(f.Pos, "an array of %s is not supported in v1 — wrap the element in a type", scalarName(out.Type.Kind))
			return nil
		}
		// `placements []Placement` — an UNBOUNDED ARRAY
		// (docs/SPEC-TABLES.md §2.9). The ELEMENT is an array element like any
		// other, so it has already resolved through the path above and the
		// bounded array's own refusals have already fired; what is left is the
		// construct's own rules, and there is no bound to evaluate.
		if f.Array.Kind == ast.ArrayList {
			if !c.checkListSpelling(f, inTable) {
				return nil
			}
			out.Array = ir.ArrayList
		} else {
			// an ENUM-KEYED array: the bound NAMES a declared enum rather than
			// evaluating to a count — `ships [ShipType]ShipConfig`, one slot per
			// variant, indexed by the variant (docs/SPEC-TABLES.md §2.4)
			if !c.resolveKeyBound(f, out) {
				return nil
			}
			switch {
			case out.KeyEnum != "":
				if out.Type.Pointer {
					// a KEYED array of pointers is a named follow-on (docs/SPEC-TABLES.md
					// §2.4, §15); the bounded spellings `[N]*T` and `[..N]*T` serve (§2.1)
					c.errf(f.Type.Pos, "field %s: [%s]*%s is a named follow-on — an enum-keyed array of pointers; declare [..N]*%s or [N]*%s, or key an array of tables by value (docs/SPEC-TABLES.md §2.4, §15)",
						f.Name, out.KeyEnum, f.Type.Name, f.Type.Name, f.Type.Name)
					return nil
				}
				if _, isUnion := out.Type.Ref.(*ir.Union); isUnion {
					// a KEYED array of unions is a named follow-on (docs/SPEC-TABLES.md
					// §2.6, §15); the bounded spellings `[N]U` and `[..N]U` serve
					c.errf(f.Type.Pos, "field %s: [%s]%s is a named follow-on — an enum-keyed array of unions; declare [..N]%s or [N]%s (docs/SPEC-TABLES.md §2.6, §15)",
						f.Name, out.KeyEnum, f.Type.Name, f.Type.Name, f.Type.Name)
					return nil
				}
				// ONE SLOT PER NAMED VARIANT and not one more: None is the null
				// key, so nothing is stored for it and the storage SHIFTS LEFT —
				// the key k lives at index k-1 (docs/SPEC-TABLES.md §2.4). The bound is
				// E.Max, the same count `[E.Max]T` resolves to, so the two
				// spellings share one projection and one protocol id.
				out.Array = ir.ArrayFixed
				out.ArrayBound = out.KeyEnumRef.Max
				out.ArrayExpr = f.Array.Hi
			default:
				// A POSITIONAL BOUND THAT FOLDS FROM AN ENUM is refused in a
				// table body and a union arm on the bound's PROVENANCE
				// (docs/SPEC-TABLES.md §2.4, §11), and that reads a closure
				// rather than a field, so it runs in
				// checkPositionalEnumBoundInClosure once the closure is known.
				// The bound still evaluates here: the refusal reports on the
				// resolved field, and a bound that cannot be evaluated is a
				// different diagnostic that belongs at the field.
				hi, ok := c.evalInt(f.Array.Hi)
				if !ok {
					return nil
				}
				if !hi.IsInt64() || hi.Int64() < 1 {
					c.errf(f.Pos, "array bound %s below 1 (SPEC §4.6)", hi)
					return nil
				}
				if hi.Int64() > math.MaxInt32 {
					c.errf(f.Pos, "array bound %s above %d — counts live in int32 storage (SPEC §4.3, §6.1)", hi, math.MaxInt32)
					return nil
				}
				out.ArrayBound = hi.Int64()
				out.ArrayExpr = f.Array.Hi
				switch f.Array.Kind {
				case ast.ArrayFixed:
					out.Array = ir.ArrayFixed
				case ast.ArrayUpTo:
					out.Array = ir.ArrayCounted
				case ast.ArrayRange:
					out.Array = ir.ArrayCounted
					lo, ok := c.evalInt(f.Array.Lo)
					if !ok {
						return nil
					}
					if lo.Sign() < 0 || !lo.IsInt64() || lo.Int64() >= hi.Int64() {
						c.errf(f.Pos, "array count range [%s..%s] requires 0 <= Min < N (SPEC §4.6)", lo, hi)
						return nil
					}
					out.ArrayMin = lo.Int64()
				}
			}
		}
	}

	c.resolveAttrsInTable(f, out, inTable)
	if out.Required {
		if !inTable {
			c.errf(f.Pos, "field %s: | required is refused on a `type` field — a type's wire is positional and every field always rides, so there is no absence for a required marker to cure; move the field to a table body (docs/SPEC-TABLES.md §2.3)", f.Name)
		} else if f.Type.Optional {
			c.errf(f.Pos, "field %s: | required is refused with ? — an optional is absent or present by definition, and required would forbid the absence that makes it optional; drop one of them (docs/SPEC-TABLES.md §2.3)", f.Name)
		} else if st := c.tables[owner]; st != nil && st.FixedDeclared {
			c.errf(f.Pos, "fixed table %s: field %s is `| required`; every fixed field is always written, so there is no absence to refuse — drop `required`, or drop `fixed` from %s (docs/SPEC-TABLES.md §2.3)", owner, f.Name, owner)
		}
	}

	// `was` and `json` outside a table CLOSURE are refused in checkTables,
	// where the closure is known: a `type` a table reaches has table-wire
	// field ids and a text form and may carry both, and only membership
	// decides it (docs/SPEC-TABLES.md §5, §16.4).

	// the fixed and 128-bit families mirror serialize's own surface exactly
	// (SPEC §4.3, runtime-first): fixed(I, F) and int128 are RANGED — the
	// bounds are part of the wire format — and uint128 is the raw field.
	// A field whose declared bounds failed above was already diagnosed, so
	// the requirement error fires only when no bounds were attempted at all.
	attempted := false
	for _, a := range f.Attrs {
		if a.Key == "min" || a.Key == "max" {
			attempted = true
		}
	}
	if !attempted && out.Type.Kind == ir.TFixed && !out.HasIntRange {
		c.errf(f.Pos, "field %s: %s(%d, %d) requires | min = A, max = B — the whole-unit bounds are part of the wire format, exactly like a ranged integer's (SPEC §4.3)",
			f.Name, fixedSpelling(out.Type.Signed), out.Type.IntBits, out.Type.FracBits)
		return nil
	}
	if !attempted && out.Type.Kind == ir.TInt && out.Type.Width == 128 && out.Type.Signed && !out.HasIntRange {
		c.errf(f.Pos, "field %s: int128 requires | min = A, max = B — serialize_int128 is the only ranged 128-bit operation; a raw 128-bit field is uint128 (SPEC §4.3)",
			f.Name)
		return nil
	}
	if out.Type.Kind == ir.TFixed && !out.HasIntRange {
		return nil // bounds attempted and rejected above — already diagnosed
	}
	if out.Type.Kind == ir.TInt && out.Type.Width == 128 && out.Type.Signed && !out.HasIntRange {
		return nil // bounds attempted and rejected above — already diagnosed
	}

	c.resolveDefault(f, out)
	c.requireDefaultInRange(f, out)
	return out
}

// requireDefaultInRange refuses a field whose declared range excludes zero and
// that declares no default (SPEC §4.6). Zero initialization is the rule, so
// such a field is born outside its own range: the write side refuses the fresh
// value, and any read-side clamp substitutes a value the author never wrote.
// A declared default is the fix, and it is range-checked in resolveDefault — a
// field that declared one and failed that check is left alone here, no
// cascade. An ARRAY takes no specified default (its elements zero-initialize),
// so for an array the only fix is a range that reaches zero, and the
// diagnostic says so.
func (c *checker) requireDefaultInRange(f *ast.Field, out *ir.Field) {
	if f.Default != nil {
		return
	}
	if out.Required {
		// A `| required` field takes no default: its fresh value is the
		// storage zero, which is outside the range, so the writer refuses the
		// record until the field is set, and a stored record lacking it is
		// missing_required on read (docs/SPEC-TABLES.md §2.3, SPEC §4.6).
		return
	}
	var rng, fix string
	switch {
	case out.HasIntRange && out.IntMin != nil && out.IntMax != nil:
		if out.IntMin.Sign() <= 0 && out.IntMax.Sign() >= 0 {
			return // zero is in range; the implicit zero default is legal
		}
		rng, fix = fmt.Sprintf("[%s, %s]", out.IntMin, out.IntMax), out.IntMin.String()
		if out.Type.Kind == ir.TFixed {
			rng += " (whole units)"
		}
	case out.HasFloatRange:
		if out.FMin <= 0 && out.FMax >= 0 {
			return
		}
		fix = formatFloat(out.FMin)
		rng = fmt.Sprintf("[%s, %s]", fix, formatFloat(out.FMax))
	default:
		return
	}
	if c.arm != "" {
		// an ARM zero-establishes at selection (SPEC §5) and takes no
		// specified default, so the field's fix is not one here
		c.errf(f.Pos, "%s: its range %s excludes zero, so the value it establishes at selection is outside it — an arm takes no specified default, so widen the range to reach zero (docs/SPEC-TABLES.md §2.6, SPEC §4.6)",
			c.arm, rng)
		return
	}
	if out.Array != ir.ArrayNone {
		c.errf(f.Pos, "field %s: its range %s excludes zero, so every element is born outside it — an array takes no specified default, so widen the range to reach zero (SPEC §4.6)",
			f.Name, rng)
		return
	}
	c.errf(f.Pos, "field %s: its range %s excludes zero, so the implicit zero default is outside it — declare a default in range, %s = %s (SPEC §4.6)",
		f.Name, rng, f.Name, fix)
}

func formatFloat(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }

// resolveDefault validates an optional specified default: zero initialization
// for all types in all generated languages unless a specified default
// overrides it (SPEC §5).
func (c *checker) resolveDefault(f *ast.Field, out *ir.Field) {
	if f.Default == nil {
		return
	}
	if out.Array != ir.ArrayNone {
		c.errf(f.Default.ExprPos(), "field %s: an array takes no specified default — elements zero-initialize", f.Name)
		return
	}
	out.DefExpr = f.Default
	// A STRING or BYTES default is the literal's bytes (SPEC §4.2): the one
	// literal the language has, at most N of them, and for a string valid
	// UTF-8, because that is what the read accepts (§4.7). A FLAGS default is
	// a brace list of the declaration's variant names, and the mask it
	// spells is the fresh value (§4.2). Each literal stands only at its own
	// kind, so a list on a scalar and a string on a mask are refused by name.
	if lit, isSet := f.Default.(*ast.SetLit); isSet {
		fl, isFlags := out.Type.Ref.(*ir.Flags)
		if out.Type.Kind != ir.TNamed || !isFlags {
			c.errf(lit.Pos, "field %s: a brace list is a FLAGS default, { Jump, Crouch } — this field is not a flags field (SPEC §4.2)", f.Name)
			return
		}
		c.resolveFlagsDefault(f, out, fl, lit)
		return
	}
	if lit, isStr := f.Default.(*ast.StringLit); isStr {
		switch out.Type.Kind {
		case ir.TString, ir.TBytes:
			if int64(len(lit.Value)) > out.Type.Size {
				c.errf(lit.Pos, "field %s: default %q is %d bytes, past the field's capacity of %d (SPEC §4.2)", f.Name, lit.Value, len(lit.Value), out.Type.Size)
				return
			}
			if out.Type.Kind == ir.TString && !utf8.ValidString(lit.Value) {
				c.errf(lit.Pos, "field %s: default %q is not valid UTF-8, which is what a string(N) holds (SPEC §4.2, §4.7)", f.Name, lit.Value)
				return
			}
			if out.Type.Kind == ir.TString && strings.IndexByte(lit.Value, 0) >= 0 {
				c.errf(lit.Pos, "field %s: a string(N) default cannot contain a zero byte (SPEC §4.7)", f.Name)
				return
			}
			out.HasDefault = true
			out.DefBytes = []byte(lit.Value)
		default:
			c.errf(lit.Pos, "field %s: a quoted string is a string(N) or bytes(N) default — this field is neither (SPEC §4.2)", f.Name)
		}
		return
	}
	switch out.Type.Kind {
	case ir.TBool:
		id, ok := f.Default.(*ast.IdentExpr)
		if !ok || (id.Name != "true" && id.Name != "false") {
			c.errf(f.Default.ExprPos(), "field %s: a bool default is true or false", f.Name)
			return
		}
		out.HasDefault = true
		out.DefBool = id.Name == "true"
	case ir.TInt, ir.TBits:
		v, ok := c.evalInt(f.Default)
		if !ok {
			return
		}
		if out.Type.Kind == ir.TInt && !fitsStorage(v, intTypeName(out.Type.Signed, out.Type.Width)) {
			c.errf(f.Default.ExprPos(), "field %s: default %s does not fit %s", f.Name, v, intTypeName(out.Type.Signed, out.Type.Width))
			return
		}
		if out.Type.Kind == ir.TBits {
			lim := new(big.Int).Lsh(big.NewInt(1), uint(out.Type.Width))
			if v.Sign() < 0 || v.Cmp(lim) >= 0 {
				c.errf(f.Default.ExprPos(), "field %s: default %s does not fit bits(%d)", f.Name, v, out.Type.Width)
				return
			}
		}
		if out.HasIntRange && (v.Cmp(out.IntMin) < 0 || v.Cmp(out.IntMax) > 0) {
			c.errf(f.Default.ExprPos(), "field %s: default %s is outside its range [%s, %s]", f.Name, v, out.IntMin, out.IntMax)
			return
		}
		out.HasDefault = true
		out.DefInt = v
	case ir.TFloat32, ir.TFloat64:
		v, ok := c.evalFloat(f.Default)
		if !ok {
			return
		}
		if out.Type.Kind == ir.TFloat32 && (math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > math.MaxFloat32) {
			c.errf(f.Default.ExprPos(), "field %s: default %g does not fit finite float32 storage", f.Name, v)
			return
		}
		if out.HasFloatRange && !ir.CompressedFloatInRange(out.FMin, out.FMax, v) {
			c.errf(f.Default.ExprPos(), "field %s: default %g is outside its range [%s, %s]", f.Name, v, formatFloat(out.FMin), formatFloat(out.FMax))
			return
		}
		out.HasDefault = true
		out.DefFloat = v
	case ir.TFixed:
		// the quaternion identity (w = 1.0) is
		// the real case. A fixed default is declared in WHOLE UNITS — the same
		// domain as the | min, max bounds — and must scale EXACTLY: v * 2^F an
		// integer, so no rounding rule is ever involved in a default.
		//
		// An integer expression stays in big.Int end to end. Narrowing to
		// float64 first rounds away the low bits above 2^53, and re-raising
		// the precision cannot put them back, so both the exactness test and
		// the range test would read the rounded value — an exact default of
		// 9007199254740993 would be stored as 9007199254740992, and one equal
		// to max 9223372036854775807 would round to 2^63 and be refused. Only
		// a genuinely fractional (float-kind) expression takes the float path.
		if c.exprKind(f.Default) == kindInt {
			v, ok := c.evalInt(f.Default)
			if !ok {
				return
			}
			if out.HasIntRange && (v.Cmp(out.IntMin) < 0 || v.Cmp(out.IntMax) > 0) {
				c.errf(f.Default.ExprPos(), "field %s: default %s is outside its range [%s, %s] (whole units)", f.Name, v, out.IntMin, out.IntMax)
				return
			}
			raw := new(big.Int).Lsh(v, uint(out.Type.FracBits))
			fv, _ := new(big.Float).SetInt(v).Float64()
			out.HasDefault = true
			out.DefInt = raw  // the RAW scaled integer — what storage initializes to
			out.DefFloat = fv // the whole-unit value, for comments
			out.DefExpr = nil // never render the units expression as the raw initializer
			return
		}
		v, ok := c.evalFloat(f.Default)
		if !ok {
			return
		}
		scaled := new(big.Float).SetPrec(256).SetFloat64(v)
		scaled.SetMantExp(scaled, out.Type.FracBits) // scaled = v * 2^F (SetMantExp uses its mant argument as-is)
		raw, acc := scaled.Int(nil)
		if acc != big.Exact {
			c.errf(f.Default.ExprPos(), "field %s: default %g is not exactly representable in %s — a fixed default must scale to an integer with no rounding (units × 2^%d)", f.Name, v, qFormatName(out.Type), out.Type.FracBits)
			return
		}
		if out.HasIntRange {
			minUnits := new(big.Float).SetInt(out.IntMin)
			maxUnits := new(big.Float).SetInt(out.IntMax)
			vf := new(big.Float).SetFloat64(v)
			if vf.Cmp(minUnits) < 0 || vf.Cmp(maxUnits) > 0 {
				c.errf(f.Default.ExprPos(), "field %s: default %g is outside its range [%s, %s] (whole units)", f.Name, v, out.IntMin, out.IntMax)
				return
			}
		}
		out.HasDefault = true
		out.DefInt = raw  // the RAW scaled integer — what storage initializes to
		out.DefFloat = v  // the whole-unit value, for comments
		out.DefExpr = nil // never render the units expression as the raw initializer
	case ir.TNamed:
		if en, isEnum := out.Type.Ref.(*ir.Enum); isEnum {
			id, ok := f.Default.(*ast.IdentExpr)
			if !ok || (id.Name != "None" && !contains(en.Variants, id.Name)) {
				c.errf(f.Default.ExprPos(), "field %s: an enum default names a variant of %s", f.Name, en.Name)
				return
			}
			if i := slices.Index(en.Variants, id.Name); i >= 0 && i < len(en.VariantDeprecated) && en.VariantDeprecated[i] {
				c.errf(f.Default.ExprPos(), "field %s: default names variant %s of %s, which is marked `| deprecated` — a deprecated variant is retired in place and a default is a NEW USE that names it; default a live variant (docs/SPEC-TABLES.md §2.15)", f.Name, id.Name, en.Name)
				return
			}
			out.HasDefault = true
			out.DefVariant = id.Name
			return
		}
		c.errf(f.Default.ExprPos(), "field %s: defaults cover bool, integer, float, enum, string, bytes and flags fields (SPEC §4.2)", f.Name)
	default:
		c.errf(f.Default.ExprPos(), "field %s: defaults cover bool, integer, float, enum, string, bytes and flags fields (SPEC §4.2)", f.Name)
	}
}

func scalarName(k ir.FieldTypeKind) string {
	switch k {
	case ir.TString:
		return "string(N)"
	case ir.TBytes:
		return "bytes(N)"
	case ir.TBits:
		return "bits(N)"
	}
	return "?"
}

// resolveAttrs reads a `type` body's or packet field's attributes. A table
// field goes through resolveAttrsInTable, which knows the owner's kind (the
// one-sided integer range is a table spelling, docs/SPEC-TABLES.md §4.3).
func (c *checker) resolveAttrs(f *ast.Field, out *ir.Field) {
	c.resolveAttrsInTable(f, out, false)
}

func (c *checker) resolveAttrsInTable(f *ast.Field, out *ir.Field, inTable bool) {
	// the section's tags, and its valued entries with every refusal the
	// vocabulary shares already drawn (a bare valued key, doc, round, an
	// unknown or repeated key), so nothing below meets a nil value
	tags, valued := c.qualification("field "+f.Name, "a field", f.Attrs, fieldKeys, "total")
	out.Tags = tags
	// THE `deprecated` MARKER (docs/SPEC-TABLES.md §2.10). It is a TAG, not a
	// valued key — there is nothing for it to take a value of — so it costs
	// the grammar nothing and reads the way every other valueless qualifier
	// reads. It stays in Tags as well as here: a tag rides into the
	// reflection descriptors' tags column (§8.1), and a retired field is
	// exactly the kind of thing a tool walking those descriptors wants told.
	for _, t := range tags {
		if t == deprecatedTag {
			out.Deprecated = true
		}
		if t == requiredTag {
			out.Required = true
		}
	}
	byKey := map[string]*ast.Attr{}
	for _, a := range valued {
		byKey[a.Key] = a
	}

	for _, a := range valued { // declaration order, so diagnostics are deterministic
		switch a.Key {
		case "min", "max", "resolution":
			// validated below
		case "total":
			// a text list's total (docs/SPEC-TABLES.md §2.13): read and placed
			// by resolveTextListField, and refused by name on every other field
			if out.TextTotal == 0 {
				c.errf(a.Pos, "field %s: total applies only to a text list — | total = N bounds the sum of a [..N]string(M) or []string(M) list's element bytes in a variable table; drop the attribute (docs/SPEC-TABLES.md §2.13, §11)", f.Name)
				return
			}
		case "was":
			// rename aliasing (docs/SPEC-TABLES.md): the field's TABLE-wire id
			// stays the hash of the OLD name, so identity survives the
			// rename. Table fields only — enforced by resolveField, which
			// knows the owner's kind.
			lit, ok := a.Value.(*ast.StringLit)
			if !ok {
				c.errf(a.Pos, `was takes the field's old name as a quoted string, e.g. was = "velocity" (docs/SPEC-TABLES.md)`)
				continue
			}
			if lit.Value == "" {
				c.errf(a.Pos, "was = \"\" names nothing — was records the field's old name after a rename (docs/SPEC-TABLES.md)")
				continue
			}
			if lit.Value == f.Name {
				c.errf(a.Pos, "field %s: was = %q names the field's own current name — was records the OLD name after a rename; drop the attribute until one happens (docs/SPEC-TABLES.md)", f.Name, lit.Value)
				continue
			}
			out.WasName = lit.Value
		case "json":
			// the text form's key (docs/SPEC-TABLES.md §16.4): the one attribute
			// the JSON walk adds, so a declaration can meet an existing text.
			// Table fields only — enforced below, where the owner's kind is
			// known — and it moves no wire byte.
			lit, ok := a.Value.(*ast.StringLit)
			if !ok {
				c.errf(a.Pos, `json takes the field's text key as a quoted string, e.g. json = "type" (docs/SPEC-TABLES.md §16.4)`)
				continue
			}
			if lit.Value == "" {
				c.errf(a.Pos, "json = \"\" names nothing — json records the key this field reads and writes in the text form (docs/SPEC-TABLES.md §16.4)")
				continue
			}
			if strings.ContainsRune(lit.Value, '\x00') {
				c.errf(a.Pos, "json key %q holds U+0000 — a field key cannot contain a zero that the text reader refuses (docs/SPEC-TABLES.md §16.4)", lit.Value)
				continue
			}
			out.JsonKey = lit.Value
		}
	}

	hasMin, hasMax := byKey["min"] != nil, byKey["max"] != nil
	hasRes := byKey["resolution"] != nil

	isInt := out.Type.Kind == ir.TInt && !out.Type.Timestamp
	isFixed := out.Type.Kind == ir.TFixed
	isFloat := out.Type.Kind == ir.TFloat32 || out.Type.Kind == ir.TFloat64

	if hasRes || (isFloat && (hasMin || hasMax)) {
		// the compressed-float triple (SPEC §4.3) / ranged-int projection (§4.8 rule 4)
		if !isFloat {
			c.errf(byKey["resolution"].Pos, "resolution applies to float fields (SPEC §4.6)")
			return
		}
		if out.Type.Kind == ir.TFloat64 {
			c.errf(f.Pos, "field %s: the compressed float is float32 (SPEC §4.3)", f.Name)
			return
		}
		if hasMin != hasMax {
			// a one-sided float range — with or without resolution beside it — is
			// refused by name: a compressed float needs the whole triple
			// (SPEC §4.6)
			if hasRes {
				c.errf(f.Pos, "field %s: a one-sided range beside resolution is refused — a float range is min, max and resolution, all three together (SPEC §4.6)", f.Name)
			} else {
				c.errf(f.Pos, "field %s: a one-sided float range is refused — a float range is min, max and resolution, all three together (SPEC §4.6)", f.Name)
			}
			return
		}
		if !hasMin || !hasRes {
			c.errf(f.Pos, "field %s: a float range is min, max and resolution, all three together (SPEC §4.6)", f.Name)
			return
		}
		fmin, ok1 := c.evalFloat(byKey["min"].Value)
		fmax, ok2 := c.evalFloat(byKey["max"].Value)
		res, ok3 := c.evalFloat(byKey["resolution"].Value)
		if !ok1 || !ok2 || !ok3 {
			return
		}
		// Non-finite triple parameters are rejected HERE, by name, before any
		// derived check can trip over them 		// send NaN or INF or anything else through compressed float is
		// non-conforming and should assert out on write too" — the runtimes
		// carry the write asserts; the compiler's half is refusing the
		// declaration). Both levels matter: non-finite at float64, and finite
		// at float64 but infinite at FLOAT32, where every runtime evaluates
		// the triple — before this check | min = -1e39, max = 1e39,
		// resolution = 1e30 compiled, and the C++ emitter printed -Inf.0f,
		// a token no C++ compiler accepts (SPEC §4.6, the non-finite rule).
		for _, p := range [3]struct {
			key string
			v   float64
		}{{"min", fmin}, {"max", fmax}, {"resolution", res}} {
			if math.IsInf(p.v, 0) || math.IsNaN(p.v) {
				c.errf(byKey[p.key].Pos, "field %s: %s = %g is not finite — NaN and infinity are non-conforming through a compressed float (SPEC §4.6)", f.Name, p.key, p.v)
				return
			}
			if math.IsInf(float64(float32(p.v)), 0) {
				c.errf(byKey[p.key].Pos, "field %s: %s = %g overflows float32, where every runtime evaluates the triple — a non-finite compressed-float parameter is non-conforming (SPEC §4.6)", f.Name, p.key, p.v)
				return
			}
		}
		if res <= 0 {
			c.errf(byKey["resolution"].Pos, "resolution %g must be positive (SPEC §4.6)", res)
			return
		}
		if fmin >= fmax {
			c.errf(byKey["min"].Pos, "degenerate float range [%g, %g] — min must be below max (SPEC §4.6)", fmin, fmax)
			return
		}
		// every runtime narrows the triple to FLOAT32 at the call; a triple
		// that only survives in float64 generates code that throws/panics
		// unconditionally — including on the hostile-read path
		if float32(res) <= 0 {
			c.errf(byKey["resolution"].Pos, "resolution %g collapses to zero at float32, where every runtime evaluates it (SPEC §4.6)", res)
			return
		}
		if float32(fmin) >= float32(fmax) {
			c.errf(byKey["min"].Pos, "float range [%g, %g] is degenerate at float32, where every runtime evaluates it (SPEC §4.6)", fmin, fmax)
			return
		}
		steps := math.Ceil((fmax - fmin) / res)
		if math.IsNaN(steps) || steps < 1 || steps > 4294967295 {
			c.errf(byKey["resolution"].Pos,
				"field %s: step count ceil((%g - %g) / %g) is outside the 32-bit wire range [1, 4294967295] (SPEC §4.3)",
				f.Name, fmax, fmin, res)
			return
		}
		if !ir.ValidCompressedFloatParams(fmin, fmax, res) {
			c.errf(byKey["resolution"].Pos, "field %s: compressed-float step derivation overflows or requires the upper clamp at float32 (SPEC §4.3)", f.Name)
			return
		}
		if !ir.CompressedFloatDecodeFinite(fmin, fmax, res) {
			c.errf(byKey["max"].Pos, "field %s: the top quantization step dequantizes past the largest float32, so a reader would decode an infinity (SPEC §4.3)", f.Name)
			return
		}
		out.HasFloatRange = true
		out.FMin, out.FMax, out.Resolution = fmin, fmax, res
		// Steps is a frozen projection token computed from the source triple.
		// The projection also includes every triple parameter, so this is
		// not the codec's width or a source of false protocol matches.
		// Runtime widths come only from ir.CompressedFloatParams.
		out.Steps = int64(steps)
		// `nearest` is a FROZEN projection token: every compressed-float
		// line renders `round=nearest`, and keeping the assignment keeps
		// every compressed-float unit's id stable. Changing it is a
		// ProjectionVersion bump, taken deliberately or not at all.
		out.Round = "nearest"
		return
	}

	// SPEC §4.6: an unsigned integer's omitted min is zero when max is
	// declared. Normalize before the range checks and projection so both
	// spellings carry the same bounds and symbolic expressions. uint128 is
	// still raw-only and is refused below; fixed-point still needs both. A
	// table field takes the one-sided rule below instead, which fills the
	// same zero and marks the field RangeOneSided (docs/SPEC-TABLES.md §4.3).
	if !inTable && isInt && !out.Type.Signed && hasMax && !hasMin {
		byKey["min"] = &ast.Attr{
			Key: "min", Pos: f.Pos,
			Value: &ast.IntLit{Pos: f.Pos, Value: new(big.Int), Text: "0"},
		}
		hasMin = true
	}
	if hasMin != hasMax {
		if inTable && isInt && out.Type.Width != 128 {
			// A one-sided range on an integer table field IS the two-sided
			// declaration: the type's own limit stands in for the missing side
			// (docs/SPEC-TABLES.md §4, SPEC §4.6). The filled spelling is byte
			// identical to spelling both sides, so the checkers' two-sided path
			// below runs unchanged.
			out.RangeOneSided = true
			lo, hi := storageBounds(out.Type.Signed, out.Type.Width)
			side := byKey["min"]
			if !hasMin {
				side = byKey["max"]
				byKey["min"] = &ast.Attr{Key: "min", Pos: side.Pos, Value: &ast.IntLit{Pos: side.Pos, Value: lo, Text: lo.String()}}
			} else {
				byKey["max"] = &ast.Attr{Key: "max", Pos: side.Pos, Value: &ast.IntLit{Pos: side.Pos, Value: hi, Text: hi.String()}}
			}
			hasMin, hasMax = true, true
		} else {
			side := byKey["min"]
			if !hasMin {
				side = byKey["max"]
			}
			switch {
			case !inTable && hasMin && isInt && !out.Type.Signed:
				// an unsigned max-only range was normalized above; min alone is
				// still refused off a table (SPEC §4.6)
				c.errf(f.Pos, "field %s: min without max is a compile error — the unsigned storage maximum is not a declared bound; declare max (SPEC §4.6)", f.Name)
			case !inTable && hasMax && isInt && out.Type.Signed:
				c.errf(f.Pos, "field %s: max without min is a compile error on a signed integer — declare both bounds (SPEC §4.6)", f.Name)
			case !inTable:
				// the sentence the SPEC has always carried — a one-sided range is
				// a compile error on a type body or a packet field (SPEC §4.6)
				c.errf(f.Pos, "field %s: min without max (or vice versa) is a compile error (SPEC §4.6)", f.Name)
			case out.Type.Timestamp:
				c.errf(side.Pos, "field %s: a one-sided range is not valid on timestamp — every count of nanoseconds is a legal time (SPEC §4.13)", f.Name)
			case out.Type.Kind == ir.TNamed:
				c.errf(side.Pos, "field %s: a one-sided range is not valid on %s — a field that indexes a declared set derives its range from the set (SPEC §4.2)", f.Name, out.Type.Name)
			case isFixed:
				c.errf(side.Pos, "field %s: a one-sided range is not valid on fixed point — a fixed-point range always spells both bounds (SPEC §4.6)", f.Name)
			case isInt && out.Type.Width == 128 && !out.Type.Signed:
				c.errf(side.Pos, "field %s: a one-sided range is not valid on uint128 — it is the raw 128-bit field; a ranged 128-bit integer always spells both bounds (SPEC §4.3)", f.Name)
			case isInt && out.Type.Width == 128:
				c.errf(side.Pos, "field %s: a one-sided range is not valid on int128 — a ranged 128-bit integer always spells both bounds (SPEC §4.3)", f.Name)
			default:
				c.errf(f.Pos, "field %s: min without max (or vice versa) is a compile error (SPEC §4.6)", f.Name)
			}
			return
		}
	}
	if hasMin && hasMax {
		if !isInt && !isFixed {
			switch {
			case out.Type.Timestamp:
				c.errf(byKey["min"].Pos, "min/max are not valid on timestamp — every count of nanoseconds is a legal time and the zero time is its fresh value, so a range would clamp a time the wire can carry (SPEC §4.13)")
			case out.Type.Kind == ir.TNamed:
				c.errf(byKey["min"].Pos, "min/max are not valid on %s — a field that indexes a declared set derives its range from the set (SPEC §4.2)", out.Type.Name)
			default:
				c.errf(byKey["min"].Pos, "min/max apply to integer fields (SPEC §4.6)")
			}
			return
		}
		if isInt && out.Type.Width == 128 && !out.Type.Signed {
			// serialize's own surface: serialize_uint128 is the RAW 128-bit
			// field; the only ranged 128-bit operation is serialize_int128
			c.errf(byKey["min"].Pos, "min/max are not valid on uint128 — it is the raw 128-bit field, always 128 bits on the wire; a ranged 128-bit integer is int128 (SPEC §4.3)")
			return
		}
		vmin, ok1 := c.evalInt(byKey["min"].Value)
		vmax, ok2 := c.evalInt(byKey["max"].Value)
		if !ok1 || !ok2 {
			return
		}
		// min == max is LEGAL: a degenerate
		// range costs zero bits and the reader recovers the value from the
		// range alone, the same rule STANDARD.md has always stated for
		// ranged integers and the empty enum already exercises. Only an
		// INVERTED range is an error.
		if vmin.Cmp(vmax) > 0 {
			c.errf(byKey["min"].Pos, "inverted range [%s, %s] — min must not exceed max (SPEC §4.6)", vmin, vmax)
			return
		}
		if isFixed {
			// the bounds are WHOLE UNITS and must be representable in the Q
			// format — Q I.F with the sign bit in I for fixed, [0, 2^I) for
			// ufixed — and in int64, where the runtime's compile-time bound
			// parameters live (serialize_fixed's static_asserts, restated as
			// language rules — SPEC §4.6)
			lo, hi := fixedUnitBounds(out.Type.Signed, out.Type.IntBits)
			if vmin.Cmp(lo) < 0 || vmax.Cmp(hi) > 0 {
				c.errf(f.Pos, "field %s: bounds [%s, %s] whole units do not fit %s(%d, %d) — %s holds [%s, %s] (SPEC §4.6)",
					f.Name, vmin, vmax, fixedSpelling(out.Type.Signed), out.Type.IntBits, out.Type.FracBits, qFormatName(out.Type), lo, hi)
				return
			}
		} else {
			lo, hi := storageBounds(out.Type.Signed, out.Type.Width)
			if vmin.Cmp(lo) < 0 || vmax.Cmp(hi) > 0 {
				c.errf(f.Pos, "field %s: range [%s, %s] does not fit its declared storage %s (SPEC §4.6 — a legal wire value the storage truncates would be silent corruption)",
					f.Name, vmin, vmax, intTypeName(out.Type.Signed, out.Type.Width))
				return
			}
		}
		out.HasIntRange = true
		out.IntMin, out.IntMax = vmin, vmax
		out.IntMinExpr, out.IntMaxExpr = byKey["min"].Value, byKey["max"].Value
	}
}

// fixedSpelling names the source spelling of a fixed-point type: the sign is
// part of the name, the integer family's own int/uint precedent (SPEC §4.3).
func fixedSpelling(signed bool) string {
	if signed {
		return "fixed"
	}
	return "ufixed"
}

// qFormatName is the Q-notation twin of fixedSpelling: Q I.F signed,
// UQ I.F unsigned.
func qFormatName(t ir.FieldType) string {
	if t.Signed {
		return fmt.Sprintf("Q%d.%d", t.IntBits, t.FracBits)
	}
	return fmt.Sprintf("UQ%d.%d", t.IntBits, t.FracBits)
}

// fixedUnitBounds is the whole-unit domain of a Q I.F format — signed
// [-2^(I-1), 2^(I-1) - 1] (the sign bit counts toward I), unsigned
// [0, 2^I - 1] — clamped to int64, where serialize_fixed's compile-time
// MinUnits/MaxUnits parameters live in every runtime (SPEC §4.6).
func fixedUnitBounds(signed bool, intBits int) (*big.Int, *big.Int) {
	lo, hi := storageBounds(signed, intBits)
	i64lo, i64hi := storageBounds(true, 64)
	if lo.Cmp(i64lo) < 0 {
		lo = i64lo
	}
	if hi.Cmp(i64hi) > 0 {
		hi = i64hi
	}
	return lo, hi
}

func intTypeName(signed bool, width int) string {
	if signed {
		return fmt.Sprintf("int%d", width)
	}
	return fmt.Sprintf("uint%d", width)
}

func storageBounds(signed bool, width int) (*big.Int, *big.Int) {
	one := big.NewInt(1)
	if signed {
		hi := new(big.Int).Lsh(one, uint(width-1))
		lo := new(big.Int).Neg(hi)
		return lo, new(big.Int).Sub(hi, one)
	}
	hi := new(big.Int).Lsh(one, uint(width))
	return big.NewInt(0), new(big.Int).Sub(hi, one)
}

func fitsStorage(v *big.Int, storage string) bool {
	signed := strings.HasPrefix(storage, "int")
	width := 64
	_, _ = fmt.Sscanf(strings.TrimPrefix(strings.TrimPrefix(storage, "uint"), "int"), "%d", &width) // no digits: width stays 64
	lo, hi := storageBounds(signed, width)
	return v.Cmp(lo) >= 0 && v.Cmp(hi) <= 0
}

func contains(list []string, s string) bool {
	return slices.Contains(list, s)
}

// ---- composition cycles (SPEC §4.6) ----

func (c *checker) checkCycles() {
	const (
		white = 0
		grey  = 1
		black = 2
	)
	color := map[string]int{}
	var path []string
	var visit func(name string) bool
	visit = func(name string) bool {
		switch color[name] {
		case grey:
			c.errf(c.astDecls[name].DeclPos(), "type composition cycle: %s -> %s (SPEC §4.6)",
				strings.Join(path, " -> "), name)
			return false
		case black:
			return true
		}
		color[name] = grey
		path = append(path, name)
		if st := c.tables[name]; st != nil {
			// tables join the composition graph exactly as types do: nesting
			// is by value, so a table holding itself — directly or through a
			// chain — has infinite size (docs/SPEC-TABLES.md, the §4.6 rule).
			// POINTER edges are exempt and carry no size: `next *Node` inside
			// Node is finite, and recursion through pointers is the whole
			// point of the freedom tables were given.
			for _, f := range st.Fields {
				if f.Type.Pointer {
					continue
				}
				if f.IsMap() {
					// a MAP's value is held BY VALUE (docs/SPEC-TABLES.md
					// §2.8), so a table holding a map of ITSELF closes a
					// by-value cycle and is refused naming it; a map of *Self
					// is the ordinary legal recursion through a pointer, and
					// the pointer exemption above reaches it inside the entry
					if !visit(f.MapEntry.Name) {
						break
					}
					continue
				}
				if f.Type.Kind == ir.TNamed {
					switch f.Type.Ref.(type) {
					case *ir.Struct, *ir.Union:
						if !visit(f.Type.Name) {
							break
						}
					}
				}
			}
		}
		if st := c.structs[name]; st != nil {
			for _, f := range st.Fields {
				if f.Type.Kind == ir.TNamed {
					// unions join the composition graph: a payload holding
					// its own union has infinite size (SPEC §4.8)
					switch f.Type.Ref.(type) {
					case *ir.Struct, *ir.Union:
						if !visit(f.Type.Name) {
							break
						}
					}
				}
			}
		}
		if un := c.unions[name]; un != nil {
			// AN ARM IS AN EDGE like a field is (docs/SPEC-TABLES.md §2.6):
			// by value it carries the payload's size, so an arm chain that
			// returns to its own union has infinite size. A POINTER arm
			// carries no size and is exempt, exactly as a pointer field is.
			for _, v := range un.Variants {
				if v.F == nil || v.F.Type.Pointer || v.F.Type.Kind != ir.TNamed {
					continue
				}
				switch v.F.Type.Ref.(type) {
				case *ir.Struct, *ir.Union:
					if !visit(v.F.Type.Name) {
						break
					}
				}
			}
		}
		path = path[:len(path)-1]
		color[name] = black
		return true
	}
	names := make([]string, 0, len(c.structs)+len(c.unions)+len(c.tables))
	for n := range c.structs {
		names = append(names, n)
	}
	for n := range c.unions {
		names = append(names, n)
	}
	for n := range c.tables {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		visit(n)
	}
}

// ---- tables (docs/SPEC-TABLES.md) ----

// closureMember resolves a closure name to its resolved struct — a table or
// a plain type.
func (c *checker) closureMember(name string) *ir.Struct {
	if st := c.tables[name]; st != nil {
		return st
	}
	return c.structs[name]
}

// checkTables enforces the table closure's wire capability and the field-id
// uniqueness the TABLE wire's identity scheme requires (docs/SPEC-TABLES.md).
//
// Capability: a `table` and everything it references, transitively, must stay
// on table-wire kinds — plain fixed-width scalars, length-prefixed
// strings/bytes/tables, the neutral encoding a third party could implement
// from a one-page description. int128/uint128 and fixed(I, F) have no
// table-wire kind and string/bytes/array extents ride in uint16 — each is
// refused HERE, loudly, instead of surprising a generated reader later.
//
// Identity: a field's wire id is fnv1a64(name) — of the `was` alias where one
// is declared — and two fields of one closure member whose effective ids
// collide would be indistinguishable on the wire, so the collision is a
// compile error. ONE ID IS HELD BACK, the node table's, and a declared name
// that produces it is refused here naming the field (docs/SPEC-TABLES.md §5,
// §11).
// checkReservedWireIds is §5's two refusals over a unit's table closure: ONE ID
// IS HELD BACK, the node table's, and no declared name may produce it — a
// `was` alias included, because the alias is what rides; and two TABLES of one
// closure whose name ids collide are a compile error naming both, because a
// node record says what it is by that id alone (docs/SPEC-TABLES.md §3.1, §5,
// §11).
//
// At sixty-four bits both are formalities rather than schedule risks — a
// closure of a thousand tables expects about 3e-14 collisions — and they are
// enforced all the same, because a formality that is not enforced is a hazard
// that fires once.
func (c *checker) checkReservedWireIds(names []string) {
	byId := map[uint64]string{}
	for _, name := range names {
		st := c.closureMember(name)
		if st == nil {
			continue
		}
		at := ast.Pos{}
		if d, ok := c.astDecls[name]; ok {
			at = d.DeclPos()
		}
		what := "type"
		if st.IsTable {
			what = "table"
		}
		// THE EFFECTIVE NAME: a table renamed under `was` rides under the
		// hash of its old name (docs/SPEC-TABLES.md §5), so that is the id
		// the reserved check and the collision check see
		if id := ir.TableWireId(st.WireName()); id == ir.TableNodeWireId || id == ir.TableBuildVersionWireId || id == ir.TableMessageVocabularyWireId {
			c.errf(at, "%s %s: its name takes one of the three ids the language holds back, 0x%016x, so rename it (docs/SPEC-TABLES.md §3.1, §3.3, §5)",
				what, describeTableName(st), id)
		} else if prev, dup := byId[id]; dup {
			c.errf(at, "tables %s and %s collide on table-wire type id 0x%016x — a node record says what it is by that id alone, so the two would be indistinguishable in a save; rename one (docs/SPEC-TABLES.md §3.1, §5)",
				prev, describeTableName(st), id)
		} else {
			byId[id] = describeTableName(st)
		}
		for _, f := range st.Fields {
			// THE THREE RESERVED IDS (docs/SPEC-TABLES.md §3.1, §3.3, §5): the
			// node table's 0xFFFFFFFFFFFFFFFF, the announcement's build
			// version 0xFFFFFFFFFFFFFFFE and its vocabulary 0xFFFFFFFFFFFFFFFD.
			// A reserved id in any body but the one whose transport it is, is
			// malformed, so a declared name that takes one, a `was` included,
			// is refused at the source.
			id := ir.TableFieldWireId(f)
			if id != ir.TableNodeWireId && id != ir.TableBuildVersionWireId && id != ir.TableMessageVocabularyWireId {
				continue
			}
			c.errf(at, "%s %s: field %s takes one of the three ids the language holds back, 0x%016x, so rename it or name another `was` (docs/SPEC-TABLES.md §3.1, §3.3, §5)",
				what, name, describeTableField(f), id)
		}
	}
}

// walkArms calls visit on every DECLARATION a union's arms name, descending an
// arm that is itself a union (docs/SPEC-TABLES.md §2.6). An arm is a field
// line, so an arm names a declaration by value, through a pointer or as an
// array's element, and each reaches the closure the same way.
func walkArms(un *ir.Union, visit func(string), seen map[*ir.Union]bool) {
	if seen[un] {
		return
	}
	seen[un] = true
	for _, v := range un.Variants {
		if v.F == nil || v.F.Type.Kind != ir.TNamed {
			continue
		}
		switch ref := v.F.Type.Ref.(type) {
		case *ir.Struct:
			visit(ref.Name)
		case *ir.Union:
			walkArms(ref, visit, seen)
		}
	}
}

func (c *checker) checkTables() {
	closure := map[string]bool{}
	var walk func(name string)
	walk = func(name string) {
		if closure[name] {
			return
		}
		st := c.closureMember(name)
		if st == nil {
			return
		}
		closure[name] = true
		for _, f := range st.Fields {
			if f.Type.Kind != ir.TNamed {
				continue
			}
			switch ref := f.Type.Ref.(type) {
			case *ir.Struct:
				walk(ref.Name)
			case *ir.Union:
				walkArms(ref, walk, map[*ir.Union]bool{})
			}
		}
	}
	// SORTED: map iteration order must not shuffle the diagnostics run to run
	roots := make([]string, 0, len(c.tables))
	for name := range c.tables {
		roots = append(roots, name)
	}
	sort.Strings(roots)
	for _, name := range roots {
		walk(name)
	}
	c.tableClosure = closure
	c.checkTableArmsReached(closure)
	c.checkPositionalEnumBoundInClosure()

	names := make([]string, 0, len(closure))
	for name := range closure {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		st := c.closureMember(name)
		if st == nil {
			continue
		}
		pos := ast.Pos{}
		if d, ok := c.astDecls[name]; ok {
			pos = d.DeclPos()
		}
		what := "type"
		if st.IsTable {
			what = "table"
		}
		if st.IsTable && slices.Contains(tableBuilderMembers, name) {
			c.errf(pos, "table %s: the name collides with a member of the generated %sBuilder — a member function hides the type name it shares, and the header would not compile; rename the table (docs/SPEC-TABLES.md §6.2)",
				name, name)
		}
		// THE DART BACKEND'S TABLE VERBS are members of the value (§11), so a
		// field whose Dart spelling is one of them collides with the method or
		// silently hides it. Claimed on EVERY closure member, tables and the
		// `type`s they reach alike, and only in a unit that declares a table —
		// the same scoping every other table-wire claim takes.
		for _, f := range st.Fields {
			if slices.Contains(dartTableMembers, ir.DartMemberName(f.Name)) {
				c.errf(pos, "%s %s: field %s collides with the generated Dart table verb `%s` — the verbs are members of the value there (a method on a table's class, an extension method on a `type`'s), and a field of that name hides one; rename the field (docs/SPEC-TABLES.md §11)",
					what, name, f.Name, ir.DartMemberName(f.Name))
			}
		}
		// the TEXT form's keys (docs/SPEC-TABLES.md §16.4): two fields of one
		// closure member whose keys collide are indistinguishable in a JSON
		// object, exactly as colliding ids are on the wire — refused once,
		// naming both, whether the collision comes from a `json` attribute
		// or from an attribute meeting a plain field name.
		// The BLOCK FORM's generated PROLOGUE (docs/SPEC-TABLES.md §19.1): every
		// fixed table's block projection opens with `magic`,
		// `build_version` and `byte_order`, generated exactly as an optional's `_present`
		// companion is — so a field may not be named after either half. The
		// claim is on EVERY table, not only the ones that have the form
		// today: a table gains and loses the form as its closure gains and
		// loses a pointer, and a name that was free yesterday must not become
		// a collision tomorrow (§11).
		if st.IsTable {
			for _, f := range st.Fields {
				if f.Name == "magic" || f.Name == "build_version" || f.Name == "byte_order" {
					c.errf(pos, "table %s: field %s collides with the block form's generated prologue — `magic`, `build_version` and `byte_order` open every block projection, as `<field>_present` is generated beside an optional's value; rename the field (docs/SPEC-TABLES.md §19.1, §11)",
						name, f.Name)
				}
			}
		}

		seenKey := map[string]*ir.Field{}
		for _, f := range st.Fields {
			key := ir.TableFieldJsonKey(f)
			// THE `&` PREFIX IS RESERVED TO THE FORM (docs/SPEC-TABLES.md
			// §16.7). It is what makes the sharing construct something a fixed
			// table's text can never produce, so a reader meeting one knows it
			// is not a field it lacks and refuses instead of skipping it. The
			// whole prefix is reserved, not the one spelling, so a later
			// construct cannot collide with a key a schema already declares.
			if strings.HasPrefix(key, "&") {
				c.errf(pos, "%s %s: field %s takes the JSON key %q, and a key beginning with `&` is reserved to the text form — `&node` is how a shared node is labeled (docs/SPEC-TABLES.md §16.7, §16.4); choose another key",
					what, name, describeTableJsonField(f), key)
				continue
			}
			if prev, dup := seenKey[key]; dup {
				c.errf(pos, "%s %s: fields %s and %s collide on the JSON key %q — rename one, or give one a different json key (docs/SPEC-TABLES.md §16.4)",
					what, name, describeTableJsonField(prev), describeTableJsonField(f), key)
				continue
			}
			seenKey[key] = f
		}

		seen := map[uint64]*ir.Field{}
		for _, f := range st.Fields {
			if f.Type.Pointer {
				// a pointer carries no extent of its own: the checks below
				// bound STORAGE, and a pointer's storage is one relocatable
				// u32 slot. Identity still applies — the id check runs below.
				id := ir.TableFieldWireId(f)
				if prev, dup := seen[id]; dup {
					c.errf(pos, "%s %s: fields %s and %s collide on table-wire id 0x%016x — rename one (docs/SPEC-TABLES.md)",
						what, name, describeTableField(prev), describeTableField(f), id)
					continue
				}
				seen[id] = f
				continue
			}
			id := ir.TableFieldWireId(f)
			if prev, dup := seen[id]; dup {
				c.errf(pos, "%s %s: fields %s and %s collide on table-wire id 0x%016x — rename one (docs/SPEC-TABLES.md)",
					what, name, describeTableField(prev), describeTableField(f), id)
				continue
			}
			seen[id] = f
		}
	}
	c.checkFixedTableClosures(names)
	c.checkReservedWireIds(names)
	c.checkTableVariantIdentity(names)
	c.checkOptionalVariableClosures(names)
	c.checkJsonKeysInClosure()
	c.checkWasInClosure()
}

// checkOptionalVariableClosures refuses an OPTIONAL ARRAY whose element's
// closure is VARIABLE-LENGTH — `?[N]T`/`?[..N]T` where T declares or nests a
// pointer — as a named follow-on (docs/SPEC-TABLES.md §2.3, §15). The SCALAR
// `?T` over a variable closure is allowed: §2.3's rule gates every walk that
// follows pointer edges on the presence companion, so an absent value owns no
// node (§3.1); the array forms wait for that gate over each element, and a map
// value is not lifted with it. The derivation mirrors ir.VariableTables over
// the checker's own members, because the unit is not assembled yet when this
// runs.
// unionVariable mirrors ir.VariableTables' arm rule over the checker's own
// members (docs/SPEC-TABLES.md §2.2, §2.6): a POINTER arm makes the holder
// variable, as does an arm naming a variable member or an arm that is a union
// which is itself variable.
func unionVariable(un *ir.Union, variable map[string]bool, seen map[*ir.Union]bool) bool {
	if seen[un] {
		return false
	}
	seen[un] = true
	for _, v := range un.Variants {
		if v.F == nil {
			continue
		}
		if v.F.Type.Pointer {
			return true
		}
		if v.Type != "" && variable[v.Type] {
			return true
		}
		if inner, ok := v.F.Type.Ref.(*ir.Union); ok && unionVariable(inner, variable, seen) {
			return true
		}
	}
	return false
}

func (c *checker) checkOptionalVariableClosures(names []string) {
	variable := map[string]bool{}
	for changed := true; changed; {
		changed = false
		for _, name := range names {
			if variable[name] {
				continue
			}
			st := c.closureMember(name)
			if st == nil {
				continue
			}
			for _, f := range st.Fields {
				if f.Type.Pointer {
					variable[name] = true
					break
				}
				if f.Type.Kind != ir.TNamed {
					continue
				}
				switch ref := f.Type.Ref.(type) {
				case *ir.Struct:
					variable[name] = variable[name] || variable[ref.Name]
				case *ir.Union:
					// mode derivation runs through ARMS (§2.2, §2.6): a
					// POINTER arm, an arm naming a variable table, or an arm
					// that is a union which is itself variable
					if unionVariable(ref, variable, map[*ir.Union]bool{}) {
						variable[name] = true
					}
				}
				if variable[name] {
					break
				}
			}
			if variable[name] {
				changed = true
			}
		}
	}
	for _, name := range names {
		st := c.closureMember(name)
		if st == nil {
			continue
		}
		pos := ast.Pos{}
		if d, ok := c.astDecls[name]; ok {
			pos = d.DeclPos()
		}
		for _, f := range st.Fields {
			if !f.Type.Optional {
				continue
			}
			ref, ok := f.Type.Ref.(*ir.Struct)
			if !ok || !variable[ref.Name] {
				continue
			}
			// the SCALAR ?T and the BY-VALUE ?[N]T are §2.3's gated
			// constructs: allowed — every walk gates on the presence companion,
			// so an absent value owns no node (G1.schema pins it)
			if (f.Array == ir.ArrayNone || f.Array == ir.ArrayFixed) && st.MapEntryOf == "" {
				continue
			}
			if st.MapEntryOf != "" {
				c.errf(pos, "%s.%s: ? on a map value whose closure is variable-length is a named follow-on — %s holds a pointer, and §2.3's presence gate is held for a scalar ?T and a by-value ?[N]T only, not over a map value; drop the ?, or wrap the field in a table and make that optional (docs/SPEC-TABLES.md §2.3, §2.8, §15)",
					name, f.Name, ref.Name)
				continue
			}
			c.errf(pos, "%s.%s: ? on a value whose closure is variable-length is a named follow-on — %s holds a pointer, and §2.3's presence gate is held for a scalar ?T and a by-value ?[N]T only, not over each element of an optional counted array; drop the ?, or wrap the field in a table and make that optional (docs/SPEC-TABLES.md §2.3, §15)",
				name, f.Name, ref.Name)
		}
	}
}

// checkJsonKeysInClosure refuses `json = "key"` on a field no table closure
// reaches (docs/SPEC-TABLES.md §16.4). The text form is the table closure's — a
// `type` a table nests has one and may carry the attribute; a type nothing in
// a closure reaches has no text form for a key to name.
func (c *checker) checkJsonKeysInClosure() {
	for _, name := range sortedKeys(c.structs) {
		if c.tableClosure[name] {
			continue
		}
		st := c.structs[name]
		pos := ast.Pos{}
		if d, ok := c.astDecls[name]; ok {
			pos = d.DeclPos()
		}
		for _, f := range st.Fields {
			if f.JsonKey != "" {
				c.errf(pos, "type %s: field %s carries json = %q, but no table reaches %s — the text form is the table closure's, and a type outside one has none (docs/SPEC-TABLES.md §16.4)",
					name, f.Name, f.JsonKey, name)
			}
		}
	}
}

// sortedKeys gives a map's keys in a stable order, so diagnostics do not
// shuffle run to run.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// checkTableFileDag refuses a cross-file reference CYCLE among a unit's table
// closure (docs/SPEC-TABLES.md §11): if a declaration in file A reaches one in file
// B, nothing in B may reach back into A.
//
// The rule is LANGUAGE-NEUTRAL and so it lives here, in the front end, not in
// a backend. C++ makes the consequence concrete — the generated <A>Table.h and
// <B>Table.h would have to include each other and neither could compile — but
// a unit that is legal under one target and illegal under another is the trap
// the rule exists to prevent, so every target refuses the same units.
//
// Same-file recursion is untouched: only edges that LEAVE a file are graphed,
// so a pointer chain inside one file is as legal as it ever was, and a
// by-value cycle is already refused as a composition cycle.
func (c *checker) checkTableFileDag() {
	if len(c.tables) == 0 {
		return
	}
	// SORTED throughout: map iteration order must not shuffle which cycle a
	// multi-cycle unit reports, run to run.
	deps := map[string]map[string]bool{}
	// the declaration that first created each cross-file edge, so the cycle
	// reports AT a source line the author can act on rather than at the unit
	type edgeOrigin struct {
		decl string
		pos  ast.Pos
	}
	edgeFrom := map[string]edgeOrigin{}
	closureNames := make([]string, 0, len(c.tableClosure))
	for name := range c.tableClosure {
		closureNames = append(closureNames, name)
	}
	sort.Strings(closureNames)
	for _, name := range closureNames {
		st := c.closureMember(name)
		base, known := c.declFile[name]
		if st == nil || !known {
			continue
		}
		if deps[base] == nil {
			deps[base] = map[string]bool{}
		}
		note := func(target string) {
			to, ok := c.declFile[target]
			if !ok || to == base {
				return
			}
			deps[base][to] = true
			key := base + " -> " + to
			if _, seen := edgeFrom[key]; !seen {
				pos := ast.Pos{}
				if d, known := c.astDecls[name]; known {
					pos = d.DeclPos()
				}
				edgeFrom[key] = edgeOrigin{decl: name, pos: pos}
			}
		}
		for _, f := range st.Fields {
			if f.Type.Kind != ir.TNamed {
				continue
			}
			note(f.Type.Name)
			if un, isUnion := f.Type.Ref.(*ir.Union); isUnion {
				// an ARM names a declaration exactly as a field does (§2.6),
				// through a pointer and an array bound too
				for _, v := range un.Variants {
					if v.F != nil && v.F.Type.Kind == ir.TNamed {
						note(v.F.Type.Name)
					}
				}
			}
		}
	}

	const (
		unvisited = 0
		onPath    = 1
		done      = 2
	)
	color := map[string]int{}
	var path []string
	var visit func(base string) bool
	visit = func(base string) bool {
		switch color[base] {
		case onPath:
			// name the whole cycle, from where it re-enters
			at := 0
			for i, p := range path {
				if p == base {
					at = i
					break
				}
			}
			closing := edgeFrom[path[len(path)-1]+" -> "+base]
			c.errf(closing.pos, "%s closes a cross-file table reference cycle: %s -> %s — a unit's table files form a DAG by reference, so if a declaration in one file reaches one in another, nothing there may reach back; move a declaration so the cross-file graph is acyclic (docs/SPEC-TABLES.md §11)",
				closing.decl, strings.Join(path[at:], " -> "), base)
			return false
		case done:
			return true
		}
		color[base] = onPath
		path = append(path, base)
		targets := make([]string, 0, len(deps[base]))
		for t := range deps[base] {
			targets = append(targets, t)
		}
		sort.Strings(targets)
		for _, t := range targets {
			if !visit(t) {
				return false
			}
		}
		path = path[:len(path)-1]
		color[base] = done
		return true
	}
	bases := make([]string, 0, len(deps))
	for b := range deps {
		bases = append(bases, b)
	}
	sort.Strings(bases)
	for _, b := range bases {
		if !visit(b) {
			return // one cycle named is enough; the fix changes the graph
		}
	}
}

// checkTableVariantIdentity enforces the table wire's variant identity
// (docs/SPEC-TABLES.md §5): an enum value rides as the name hash of its variant and
// a union body opens with the name hash of its arm, so the ids within one
// enum, and within one union, must be distinct — and a value with no name has
// no identity to ride under.
//
// Scoped to the TABLE CLOSURE. The packet wire identifies a variant by its
// ordinal and is untouched by any of this: an enum nothing in a table reaches
// keeps every spelling it ever had.
// collectArmVocabularies adds every enum and union a union's ARMS name, and
// those a nested union arm names in turn (docs/SPEC-TABLES.md §2.6).
func collectArmVocabularies(un *ir.Union, enums map[string]*ir.Enum, unions map[string]*ir.Union, reachedBy map[string]string, site string) {
	for _, v := range un.Variants {
		if v.F == nil || v.F.Type.Kind != ir.TNamed {
			continue
		}
		switch ref := v.F.Type.Ref.(type) {
		case *ir.Enum:
			if _, seen := enums[ref.Name]; !seen {
				enums[ref.Name] = ref
				reachedBy[ref.Name] = site
			}
		case *ir.Union:
			if _, seen := unions[ref.Name]; !seen {
				unions[ref.Name] = ref
				reachedBy[ref.Name] = site
				collectArmVocabularies(ref, enums, unions, reachedBy, site)
			}
		}
	}
}

func (c *checker) checkTableVariantIdentity(closureNames []string) {
	enums := map[string]*ir.Enum{}
	unions := map[string]*ir.Union{}
	// the field that pulled each vocabulary into the closure. The refusals
	// below exist BECAUSE of closure membership, so they name the edge that
	// created them — in a unit of many tables, "somewhere in a closure" is a
	// search the compiler can spare the user.
	reachedBy := map[string]string{}
	for _, name := range closureNames {
		st := c.closureMember(name)
		if st == nil {
			continue
		}
		what := "type"
		if st.IsTable {
			what = "table"
		}
		for _, f := range st.Fields {
			// an enum-keyed array reaches its KEY enum without naming it as a
			// field type, and the key rides under a variant hash exactly as a
			// value does (docs/SPEC-TABLES.md §3.2) — so the key is a closure
			// vocabulary, and both §5 refusals are owed to it
			if f.KeyEnumRef != nil {
				if _, seen := enums[f.KeyEnum]; !seen {
					enums[f.KeyEnum] = f.KeyEnumRef
					reachedBy[f.KeyEnum] = fmt.Sprintf("%s %s's field %s, which keys an array by %s,", what, name, f.Name, f.KeyEnum)
				}
			}
			if f.Type.Kind != ir.TNamed {
				continue
			}
			site := fmt.Sprintf("%s %s's field %s", what, name, f.Name)
			switch ref := f.Type.Ref.(type) {
			case *ir.Enum:
				if _, seen := enums[ref.Name]; !seen {
					enums[ref.Name] = ref
					reachedBy[ref.Name] = site
				}
			case *ir.Union:
				if _, seen := unions[ref.Name]; !seen {
					unions[ref.Name] = ref
					reachedBy[ref.Name] = site
				}
				// AN ARM REACHES A VOCABULARY TOO (§2.6): an enum arm's enum
				// rides under variant name hashes exactly as a field's does,
				// and an arm that is a union brings its own arms with it, so
				// both §5 refusals are owed to what an arm names
				collectArmVocabularies(ref, enums, unions, reachedBy,
					fmt.Sprintf("%s %s's field %s, through an arm of %s,", what, name, f.Name, ref.Name))
			}
		}
	}
	pos := func(name string) ast.Pos {
		if d, ok := c.astDecls[name]; ok {
			return d.DeclPos()
		}
		return ast.Pos{}
	}
	for _, name := range sortedKeys(enums) {
		e := enums[name]
		seen := map[uint64]string{}
		for i, v := range e.Variants {
			// THE EFFECTIVE NAME: a variant renamed under `was` rides under
			// the hash of its old name (docs/SPEC-TABLES.md §5)
			id := ir.TableWireId(e.VariantWireName(i))
			if prev, dup := seen[id]; dup {
				c.errf(pos(name), "enum %s: variants %s and %s collide on table-wire id 0x%016x, and %s reaches it, putting %s in a table closure — rename one (docs/SPEC-TABLES.md §5)",
					name, prev, describeVariant(v, e.Was[i]), id, reachedBy[name], name)
				continue
			}
			seen[id] = describeVariant(v, e.Was[i])
		}
	}
	for _, name := range sortedKeys(unions) {
		un := unions[name]
		seen := map[uint64]string{}
		for _, v := range un.Variants {
			id := ir.TableWireId(v.WireName())
			if prev, dup := seen[id]; dup {
				c.errf(pos(name), "union %s: arms %s and %s collide on table-wire id 0x%016x, and %s reaches it, putting %s in a table closure — rename one (docs/SPEC-TABLES.md §5)",
					name, prev, describeVariant(v.Name, v.WasName), id, reachedBy[name], name)
				continue
			}
			seen[id] = describeVariant(v.Name, v.WasName)
		}
	}
	// `was` IS A TABLE-WIRE CONCEPT (docs/SPEC-TABLES.md §5): a variant or an
	// arm has a wire identity only where a table closure reaches its
	// declaration, so an alias anywhere else preserves nothing and is refused
	// naming the declaration, exactly as a field's is outside a closure.
	for _, name := range sortedKeys(c.enums) {
		if _, reached := enums[name]; reached {
			continue
		}
		for i, w := range c.enums[name].Was {
			if w != "" {
				c.errf(pos(name), "enum %s: variant %s carries was = %q, but no table reaches %s — was is a table-wire concept, and a variant of an enum outside a table closure has no wire identity for it to keep (docs/SPEC-TABLES.md §5)", name, c.enums[name].Variants[i], w, name)
			}
		}
	}
	for _, name := range sortedKeys(c.unions) {
		if _, reached := unions[name]; reached {
			continue
		}
		for _, v := range c.unions[name].Variants {
			if v.WasName != "" {
				c.errf(pos(name), "union %s: arm %s carries was = %q, but no table reaches %s — was is a table-wire concept, and an arm of a union outside a table closure has no wire identity for it to keep (docs/SPEC-TABLES.md §5)", name, v.Name, v.WasName, name)
			}
		}
	}
}

// checkPointerSpelling enforces the `*T` spelling's rules, each refused by
// name (docs/SPEC-TABLES.md §11). The founding line: types remain VALUE semantics;
// tables ALLOW POINTER semantics — so a pointer is a table-to-table edge
// declared inside a table body, and nowhere else.
func (c *checker) checkPointerSpelling(f *ast.Field, inTable bool, d ast.Decl) bool {
	if !inTable {
		c.errf(f.Type.Pos, "field %s: *%s is a pointer, and pointers are a TABLE construct — types remain value semantics, tables allow pointer semantics; nest the field by value, or move the declaring type to a `table` (docs/SPEC-TABLES.md)",
			f.Name, f.Type.Name)
		return false
	}
	if _, isTable := d.(*ast.TableDecl); !isTable {
		c.errf(f.Type.Pos, "field %s: *%s points at a %s, and a pointer may only target a `table` — %s is value-semantics data with no independent identity to point at; nest it by value, or declare %s as a table (docs/SPEC-TABLES.md)",
			f.Name, f.Type.Name, declKindName(d), f.Type.Name, f.Type.Name)
		return false
	}
	if f.Default != nil {
		c.errf(f.Pos, "field %s: a pointer field takes no specified default — a fresh pointer is null, and null is the only value a default could name (docs/SPEC-TABLES.md)", f.Name)
		return false
	}
	return true
}

// checkBlobSpelling enforces the `*bytes` / `*string` spelling's rules, each
// refused by name (docs/SPEC-TABLES.md §2.5, §11): a byte buffer is a POINTER to a
// blob node, so it lives where a pointer lives and takes what a pointer takes
// — a table body, no default, no array.
func (c *checker) checkBlobSpelling(f *ast.Field, what string, inTable bool) bool {
	if !inTable {
		c.errf(f.Type.Pos, "field %s: *%s is a byte buffer, and a byte buffer is a pointer — pointers are a TABLE construct, and types remain value semantics; declare %s(N) at a bound, or move the declaring type to a `table` (docs/SPEC-TABLES.md §2.5)",
			f.Name, what, what)
		return false
	}
	if f.Array != nil {
		c.errf(f.Type.Pos, "field %s: an array of byte buffers is a named follow-on — declare an array of pointers to a table that holds the *%s, or a bounded array of tables by value (docs/SPEC-TABLES.md §15)", f.Name, what)
		return false
	}
	if f.Default != nil {
		c.errf(f.Pos, "field %s: a byte buffer takes no specified default — a fresh reference is null, and null is the only value a default could name (docs/SPEC-TABLES.md §2.5)", f.Name)
		return false
	}
	return true
}

// checkOptionalSpelling enforces the `?T` and `?[N]T` spellings' rules, each
// refused by name (docs/SPEC-TABLES.md §11). An optional is a table-body
// construct: it costs one presence bool beside the value — the array and its
// count included — and PRESENCE, not content, decides whether the field
// rides. The variable-closure refusal runs later, in checkTables, because the
// mode is a closure fact this function cannot see.
func (c *checker) checkOptionalSpelling(f *ast.Field, out *ir.Field, inTable bool) bool {
	spelling := "?" + scalarSpelling(f.Type)
	if !inTable {
		c.errf(f.Type.Pos, "field %s: %s is an OPTIONAL field, and optionals are a TABLE construct — a `type`'s wire is positional and every field always rides, so there is no absence to express; drop the ?, or move the declaring type to a `table` (docs/SPEC-TABLES.md §2.3)",
			f.Name, spelling)
		return false
	}
	if f.Array != nil {
		// `?[..N]T` and `?[N]T` are legal (docs/SPEC-TABLES.md §2.3): presence
		// decides whether the field rides, and a present array always does —
		// its live count included, zero and all. The refusals below are the
		// element shapes §2.3 holds back, each a named follow-on.
		if name, _, ok := boundIdent(f.Array); ok {
			if _, isEnum := c.astDecls[name].(*ast.EnumDecl); isEnum {
				elem := scalarSpelling(f.Type)
				if f.Array.Kind != ast.ArrayFixed {
					// a BOUNDED enum-key is refused with the `?` and without
					// it (docs/SPEC-TABLES.md §2.4), so the keyed refusal's
					// "drop the ?" would not be true advice here — the bound
					// is what has to go, and dropping the ? alone lands on
					// §2.4's refusal instead. The spelling is not quoted back:
					// either end may name the enum, so §2.4's own wording is
					// what stays true whichever end the author wrote.
					c.errf(f.Type.Pos, "field %s: a BOUNDED enum-keyed array is refused with the ? and without it — [%s] is COMPLETE by construction, one slot per variant, so ?[..%s] and ?[A..%s] name a count that cannot vary; size the optional array with a constant, ?[..N]%s or ?[N]%s, or spell the keyed array [%s]%s and drop the ? (docs/SPEC-TABLES.md §2.3, §2.4, §15)",
						f.Name, name, name, name, elem, elem, name, elem)
					return false
				}
				c.errf(f.Type.Pos, "field %s: ?[%s]%s is a named follow-on — a keyed array elides slots BY NAME, so what a presence bit means beside that elision wants stating before it is wire; declare ?[..N]%s or ?[N]%s, or drop the ? (docs/SPEC-TABLES.md §2.3, §15)",
					f.Name, name, elem, elem, elem)
				return false
			}
		}
		if f.Type.Pointer {
			c.errf(f.Type.Pos, "field %s: ? on an array of pointers is a named follow-on — an absent field is not an edge, and the authoring walks must gate on the presence companion before an optional field may hold pointer edges; declare the array without the ?, or wrap it in a table and make that optional (docs/SPEC-TABLES.md §2.3, §15)", f.Name)
			return false
		}
		if _, isUnion := out.Type.Ref.(*ir.Union); isUnion {
			c.errf(f.Type.Pos, "field %s: ? on an array of unions is a named follow-on — a union arm can nest a variable closure, and the authoring walks must gate on the presence companion before an optional field may hold pointer edges; declare the array without the ?, or wrap it in a table and make that optional (docs/SPEC-TABLES.md §2.3, §15)", f.Name)
			return false
		}
		if f.Default != nil {
			c.errf(f.Pos, "field %s: an optional field takes no specified default — PRESENCE is the only default an optional has, and an absent optional reads as absent with its value at the type's own zero (docs/SPEC-TABLES.md §2.3)", f.Name)
			return false
		}
		return true
	}
	if f.Type.Pointer {
		c.errf(f.Type.Pos, "field %s: %s marks a pointer optional, and a pointer is ALREADY optional — null is its absence, and it rides exactly as an absent optional does; drop the ? (docs/SPEC-TABLES.md §2.3)",
			f.Name, spelling)
		return false
	}
	switch out.Type.Kind {
	case ir.TString, ir.TBytes:
		c.errf(f.Type.Pos, "field %s: ? on %s is a named follow-on — the generated length companion already carries emptiness, and a second presence bit beside it would be two answers to one question; wrap it in a table and make that optional (docs/SPEC-TABLES.md §15)",
			f.Name, scalarName(out.Type.Kind))
		return false
	}
	if _, isUnion := out.Type.Ref.(*ir.Union); isUnion {
		c.errf(f.Type.Pos, "field %s: %s marks a union optional, and a union is ALREADY optional — its None arm IS the absence, and an empty union elides exactly as an absent optional does; drop the ? (docs/SPEC-TABLES.md §2.3)",
			f.Name, spelling)
		return false
	}
	if f.Default != nil {
		c.errf(f.Pos, "field %s: an optional field takes no specified default — PRESENCE is the only default an optional has, and an absent optional reads as absent with its value at the type's own zero (docs/SPEC-TABLES.md §2.3)", f.Name)
		return false
	}
	return true
}

// resolveKeyBound recognises the ENUM-KEYED array bound — a `[Name]T` whose
// Name is a declared ENUM rather than a constant (docs/SPEC-TABLES.md §2.4). The
// two spellings never overlap, because an enum is declared: `[Name]` naming a
// const is the fixed array it has always been, and `[Name]` naming an enum is
// one slot per variant, keyed by the variant. Returns false when the bound is
// refused.
func (c *checker) resolveKeyBound(f *ast.Field, out *ir.Field) bool {
	name, pos, ok := boundIdent(f.Array)
	if !ok {
		return true
	}
	switch c.astDecls[name].(type) {
	case *ast.FlagsDecl:
		c.errf(pos, "field %s: [%s] names a `flags` declaration, and a keyed array is keyed by a VARIANT — a mask holds any set of bits at once, so it names no single slot; key the array by an enum, or size it with a constant (docs/SPEC-TABLES.md §2.4)",
			f.Name, name)
		return false
	case *ast.EnumDecl:
	default:
		return true // a const name, or an undefined one evalInt diagnoses
	}
	if f.Array.Kind != ast.ArrayFixed {
		c.errf(pos, "field %s: a bounded enum-keyed array is refused — [%s] is COMPLETE by construction, one slot per variant, so [..%s] and [A..%s] name a count that cannot vary; spell it [%s] (docs/SPEC-TABLES.md §2.4)",
			f.Name, name, name, name, name)
		return false
	}
	en := c.enums[name]
	if en == nil {
		return true // the enum failed its own checks; it was already diagnosed
	}
	if len(en.Variants) == 0 {
		c.errf(pos, "field %s: [%s] keys an array by an empty enum — %s declares no variants (%s.Max is 0), and an array bound below 1 has no slot to key (SPEC §4.6, docs/SPEC-TABLES.md §2.4)", f.Name, name, name, name)
		return false
	}
	for i, v := range en.Variants {
		if i < len(en.VariantDeprecated) && en.VariantDeprecated[i] {
			c.errf(pos, "field %s: the key bound [%s] names variant %s, which is marked `| deprecated` — a deprecated variant is retired in place and a keyed array is a NEW USE that numbers a slot by it; key by a live enum, or size the array with a constant (docs/SPEC-TABLES.md §2.15)", f.Name, name, v)
			return false
		}
	}
	out.KeyEnum = name
	out.KeyEnumRef = en
	return true
}

// boundIdent reports the bare declaration name an array bound spells, if it
// spells one: `[E]`, and the two bounded forms whose either end names one, so
// `[..E]` is refused by name rather than by "undefined constant".
func boundIdent(b *ast.ArrayBound) (string, ast.Pos, bool) {
	for _, e := range []ast.Expr{b.Hi, b.Lo} {
		if id, isIdent := e.(*ast.IdentExpr); isIdent {
			return id.Name, id.Pos, true
		}
	}
	return "", ast.Pos{}, false
}

// scalarSpelling renders a field type as the author wrote it, for a
// diagnostic that quotes the spelling back.
func scalarSpelling(t ast.ScalarType) string {
	// a POINTER is spelled with its star, whatever it points at: `*Node`, and
	// `*bytes` or `*string` for a byte buffer, which takes no bound and so is
	// not the `bytes(N)` spelling (docs/SPEC-TABLES.md §2.5)
	if t.Pointer {
		switch t.Kind {
		case ast.ScalarNamed:
			return "*" + t.Name
		case ast.ScalarString:
			return "*string"
		case ast.ScalarWString:
			return "*wstring"
		case ast.ScalarBytes:
			return "*bytes"
		}
	}
	switch t.Kind {
	case ast.ScalarNamed:
		return t.Name
	case ast.ScalarBool:
		return "bool"
	case ast.ScalarFloat32:
		return "float32"
	case ast.ScalarFloat64:
		return "float64"
	case ast.ScalarInt:
		return intTypeName(t.Signed, t.Width)
	case ast.ScalarBits:
		return "bits(N)"
	case ast.ScalarString:
		return "string(N)"
	case ast.ScalarWString:
		return "wstring(N)"
	case ast.ScalarBytes:
		return "bytes(N)"
	}
	return "the field type"
}

// declKindName names a declaration's kind for a diagnostic.
func declKindName(d ast.Decl) string {
	switch d.(type) {
	case *ast.TypeDecl:
		return "type"
	case *ast.EnumDecl:
		return "enum"
	case *ast.FlagsDecl:
		return "flags"
	case *ast.UnionDecl:
		return "union"
	case *ast.TableDecl:
		return "table"
	}
	return "declaration"
}

// describeTableField names a field for the id-collision diagnostic, showing
// the was alias when that is where the colliding id comes from.
func describeTableField(f *ir.Field) string {
	if f.WasName != "" {
		return fmt.Sprintf("%s (was %q)", f.Name, f.WasName)
	}
	return f.Name
}

// describeTableName names a closure member for the type-id diagnostics,
// showing the was alias when that is where the id comes from.
func describeTableName(st *ir.Struct) string {
	if st.WasName != "" {
		return fmt.Sprintf("%s (was %q)", st.Name, st.WasName)
	}
	return st.Name
}

// describeTableJsonField names a field in a text-key diagnostic, showing the
// `json` attribute where one carries the key.
func describeTableJsonField(f *ir.Field) string {
	if f.JsonKey != "" {
		return fmt.Sprintf("%s (json %q)", f.Name, f.JsonKey)
	}
	return f.Name
}

// ---- target-name safety (SPEC §4.6) ----

// reservedLanguages is every supported language, by the display name the
// diagnostics use, with the reserved words a generated identifier in it must
// not take (SPEC §4.6): the language's keywords and literals, plus the
// predeclared names a generated declaration would shadow (Go's universe block,
// Dart's dart:core types and Object members, Elixir's arity-0 Kernel imports).
// It is THE one list: the checker refuses a schema name in any of them,
// whatever target is generated (Glenn, 2026-10-21: "generated output never
// puts out keywords in Y"), and an emitter that tests its own mapped spellings
// reads its language's words from here (ReservedIn), never from a copy. A
// port is added by adding its row; one cannot register without it
// (ReservedLanguageOf, read by the compiler's registration).
var reservedLanguages = []struct {
	lang    string   // the display name the diagnostics print
	targets []string // the --lang spellings that generate it
	words   string
}{
	{"C", []string{"c"}, `auto break case char const continue default do double else enum extern float for
		goto if inline int long register restrict return short signed sizeof static struct switch
		typedef union unsigned void volatile while _Alignas _Alignof _Atomic _Bool _Complex _Generic
		_Imaginary _Noreturn _Static_assert _Thread_local alignas alignof bool constexpr false
		nullptr static_assert thread_local true typeof typeof_unqual _BitInt _Decimal32 _Decimal64
		_Decimal128`},
	{"C++", []string{"cpp"}, `alignas alignof and and_eq asm auto bitand bitor bool break case catch char
		char8_t char16_t char32_t class compl concept const consteval constexpr constinit
		const_cast continue co_await co_return co_yield decltype default delete do double
		dynamic_cast else enum explicit export extern false float for friend goto if inline
		int long mutable namespace new noexcept not not_eq nullptr operator or or_eq out private
		protected public register reinterpret_cast requires return short signed sizeof static
		static_assert static_cast struct switch template this thread_local throw true try
		typedef typeid typename union unsigned using virtual void volatile wchar_t while xor xor_eq`},
	{"C#", []string{"cs", "csharp", "unity"}, `abstract as base bool break byte case catch char checked class const continue
		decimal default delegate do double else enum event explicit extern false finally fixed
		float for foreach goto if implicit in int interface internal is lock long namespace
		new null object operator out override params private protected public readonly ref
		return sbyte sealed short sizeof stackalloc static string struct switch this throw
		true try typeof uint ulong unchecked unsafe ushort using virtual void volatile while`},
	// Go's keywords, then its universe block (SPEC.md §4.6): every predeclared
	// identifier, so a schema name equal to one takes the treatment every
	// other Go word takes (a table escapes to name_, a field, arm or variant
	// is carried exported) rather than shadowing the builtin.
	{"Go", []string{"go"}, `break byte case chan const continue default defer else fallthrough false for func go goto
		if import interface map package range ref return select struct switch true type unsafe var
		append cap clear close complex copy delete imag len make max min new panic print println real recover
		any bool comparable complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string
		uint uint8 uint16 uint32 uint64 uintptr iota nil`},
	// gen is reserved in Rust 2024, the edition the generated crate builds with.
	{"Rust", []string{"rust"}, `abstract as async await become box break char const continue crate do dyn
		else enum extern false final fn for gen if impl in let loop macro match mod move mut
		override priv pub ref return self Self static struct super trait true try type typeof
		unsafe unsized use virtual where while yield`},
	// Java's keywords and literals, the contextual words a simple identifier
	// cannot safely be (var, yield, record), and the lone underscore.
	{"Java", []string{"java"}, `abstract assert boolean break byte case catch char class const continue default
		do double else enum extends final finally float for goto if implements import instanceof
		int interface long native new package private protected public return short static
		strictfp super switch synchronized this throw throws transient try void volatile while
		true false null var yield record _`},
	{"JavaScript", []string{"js", "javascript"}, `await break case catch class const continue debugger default delete do else
		enum export extends false finally for function if implements import in instanceof
		interface let new null package private protected public return static super switch
		this throw true try typeof var void while with yield
		__proto__ __defineGetter__ __defineSetter__ __lookupGetter__ __lookupSetter__`},
	// Dart 3's reserved words, the dart:core types generated files use
	// unqualified (shadowing `int` would corrupt every declaration below it),
	// and Object's members, which a static member may not share.
	{"Dart", []string{"dart"}, `assert break case catch class const continue default do else enum extends false
		final finally for if in is new null rethrow return super switch this throw true try var
		void when while with
		bool double int num String List Object Endian ByteData dynamic
		hashCode runtimeType toString noSuchMethod`},
	// Elixir's reserved words, and the arity-0 Kernel auto-imports a generated
	// 0-arity function would collide with (`def node, do: ...`).
	{"Elixir", []string{"elixir"}, `true false nil when and or not in fn do end catch rescue after else
		node self make_ref binding`},
	{"Lua", []string{"lua"}, `and break do else elseif end false for function goto if in local nil not or
		repeat return then true until while`},
	// Luau's reserved words, and its contextual keywords.
	{"Luau", []string{"luau"}, `and break do else elseif end false for function if in local nil not or
		repeat return then true until while continue export type typeof`},
	// moo's reserved words: Luau's, which the deterministic fork keeps whole
	// (mas-bandwidth/moo, Ast/src/Lexer.cpp at v1.3.0), and its contextual keywords.
	{"moo", []string{"moo"}, `and break do else elseif end false for function if in local nil not or
		repeat return then true until while continue export type typeof`},
	// Squirrel 3.2's reserved words (squirrel/sqlexer.cpp).
	{"Squirrel", []string{"squirrel"}, `while do if else break continue return null function local for foreach in
		typeof base delete try catch throw clone yield resume switch case default this class
		extends constructor instanceof true false static enum const __LINE__ __FILE__ rawcall`},
	// Goose's reserved words (the pinned v2026.2 goose_spec.md). Its scalar
	// type names (i8 ... f64) and std/main are namespace hazards only, which
	// the Goose port refuses for the package name alone.
	{"Goose", []string{"goose"}, `as block break const continue else enum export extern false fn for from guard
		if import in inline let loop match namespace null pad recursive return reusable self
		simd struct thread_fn true type var varint while`},
	// Lobster's keywords (docs/language_reference.html) and the predeclared
	// type names a declaration could shadow.
	{"Lobster", []string{"lobster"}, `nil return class struct import int float string any void def fn is from
		program private resource enum enum_flags typeof var let pakfile switch case default
		out_of_range namespace not and or attribute if for while super constructor guard
		abstract union member member_frame static static_frame operator elif else break
		continue bool true false`},
	// Python's hard keywords (keyword.kwlist, the same on both pinned
	// interpreters; docs/PORT-PYTHON.md, IDENTIFIERS). The soft keywords
	// (match, case, type, lazy, _) are identifiers in every position the
	// generated code spells a name, so they are not here.
	{"Python", []string{"python"}, `False None True and as assert async await break class continue def del
		elif else except finally for from global if import in is lambda nonlocal not or pass raise return
		try while with yield`},
	// Ruby's hard keywords (docs/PORT-RUBY.md, IDENTIFIERS), the same on both
	// pinned interpreters, with the __FILE__, __LINE__ and __ENCODING__
	// pseudo-variables and the BEGIN and END blocks, less three. defined? is
	// a keyword, but its question mark is no schema identifier, so no schema
	// name can spell it. next and alias are keywords the shared corpus spells
	// as field names in every leg (next in tables/pointers, tables/stream,
	// tables/blobs and some 150 Go tests; alias in tables/pointers and
	// tables/blobs), and the Ruby target carries them: it reaches a field only
	// through an explicit receiver, a symbol, a hash label or an instance
	// variable, where every keyword is legal (internal/codegen/ruby, fields.go;
	// docs/PORT-RUBY.md, IDENTIFIERS).
	{"Ruby", []string{"ruby"}, `and begin break case class def do else elsif end ensure false for if in
		module nil not or redo rescue retry return self super then true undef unless until when while
		yield __FILE__ __LINE__ __ENCODING__ BEGIN END`},
	// Zig's keywords (0.17, the pinned MacBook toolchain). test, packed and
	// undefined are contextual in Zig: generated fields are member names,
	// which Zig spells in those positions, and the shared corpus names
	// fields test and packed.
	{"Zig", []string{"zig"}, `addrspace align allowzero and anyframe anytype asm async await break
		callconv catch comptime const continue defer else enum errdefer error export extern
		false fn for if inline linksection noalias noinline nosuspend null opaque or orelse
		promise pub resume return struct suspend switch threadlocal true try
		union unreachable usingnamespace var volatile while`},
}

// targetReserved maps each reserved word of the supported languages to the
// SORTED list of languages that reserve it. A declaration or field using one
// is rejected, rename at the source, whatever target is generated — except
// where the Go escape carries a Go word (SPEC §4.6: fields, arms, variants and
// table names, which Go never refuses; see reservedTargetLangsGoEscaped).
var targetReserved = func() map[string][]string {
	m := map[string]map[string]bool{}
	for _, row := range reservedLanguages {
		for w := range strings.FieldsSeq(row.words) {
			if m[w] == nil {
				m[w] = map[string]bool{}
			}
			m[w][row.lang] = true
		}
	}
	out := map[string][]string{}
	for w, langs := range m {
		l := make([]string, 0, len(langs))
		for lang := range langs {
			l = append(l, lang)
		}
		sort.Strings(l)
		out[w] = l
	}
	return out
}()

// ReservedWords returns the §4.6 reserved-word table as a copy: each word a
// supported language reserves, mapped to the sorted list of languages that
// reserve it (SPEC §4.6). Tests pin the table against the emitters' real
// behavior.
func ReservedWords() map[string][]string {
	out := make(map[string][]string, len(targetReserved))
	for w, langs := range targetReserved {
		out[w] = append([]string(nil), langs...)
	}
	return out
}

// ReservedLanguages returns every supported language's display name, in the
// table's order (SPEC §4.6).
func ReservedLanguages() []string {
	out := make([]string, 0, len(reservedLanguages))
	for _, row := range reservedLanguages {
		out = append(out, row.lang)
	}
	return out
}

// ReservedTargetsOf returns the --lang spellings that generate lang (a display
// name), as a copy, or nil when the table has no row for it. The language
// list the docs print (internal/languages) reads the table's rows here, so a
// language whose generator a build leaves out is still a language.
func ReservedTargetsOf(lang string) []string {
	for _, row := range reservedLanguages {
		if row.lang == lang {
			return append([]string(nil), row.targets...)
		}
	}
	return nil
}

// ReservedIn returns lang's reserved words (lang is a display name: "Java",
// "Dart", ...) as a fresh set, read from the one table. An emitter that tests
// the spelling it maps a name to reads its words here; an unknown language
// panics, because a port without its words is a defect, not an empty list.
func ReservedIn(lang string) map[string]bool {
	for _, row := range reservedLanguages {
		if row.lang == lang {
			out := map[string]bool{}
			for w := range strings.FieldsSeq(row.words) {
				out[w] = true
			}
			return out
		}
	}
	panic("check: no reserved words for language " + lang + " (SPEC §4.6: a port adds its row to reservedLanguages)")
}

// ReservedLanguageOf returns the display name of the language a --lang
// spelling generates, and false when the table has no row for it: the
// compiler refuses to register such a port (SPEC §4.6).
func ReservedLanguageOf(target string) (string, bool) {
	for _, row := range reservedLanguages {
		if slices.Contains(row.targets, target) {
			return row.lang, true
		}
	}
	return "", false
}

// reservedTargetLangs returns the languages the checked run must flag `name`
// for: every supported language that reserves it, whatever target is
// generated (§4.6). A name no language reserves returns nil.
func (c *checker) reservedTargetLangs(name string) []string {
	return targetReserved[name]
}

// reservedTargetLangsGoEscaped is reservedTargetLangs for a name the Go escape
// carries (SPEC §4.6, the Go escape): a field name, a union arm, an enum or
// flags variant — which Go emits exported or prefixed, never bare — and a
// table's declared name, which Go emits as ir.GoEscape's spelling. Go does not
// refuse such a name, so it is left out; every other target still refuses its
// own words.
func (c *checker) reservedTargetLangsGoEscaped(name string) []string {
	var out []string
	for _, l := range c.reservedTargetLangs(name) {
		if l != "Go" {
			out = append(out, l)
		}
	}
	return out
}

// listReservedLangs joins the languages a name collides with into one
// diagnostic's target list: "C++", "C++ and C#", "C++, C#, and Go".
func listReservedLangs(langs []string) string {
	switch len(langs) {
	case 0:
		return ""
	case 1:
		return langs[0]
	case 2:
		return langs[0] + " and " + langs[1]
	default:
		return strings.Join(langs[:len(langs)-1], ", ") + ", and " + langs[len(langs)-1]
	}
}

// libcNamespaceScope is the C standard library's identifier set as a generated
// C++ translation unit sees it at namespace scope: the functions, types and
// object-like macros of the C11 library headers, which implementations also
// declare in the global namespace via the .h headers the runtime's own
// includes eventually pull in. A package named after one generates
// `namespace <name>` beside libc's declaration of the same name — proven with
// the compile fuzzer's specimen: clang rejects the generated `namespace exit`
// with "redefinition of 'exit' as different kind of symbol" (the compile
// fuzzer's run). Curated by walking the C11 header list, one block per
// header; additions are cheap — one word here. Omitted on purpose: function-like
// macros (assert, offsetof, va_arg, ...), which expand only before a '(' and
// cannot bite a namespace declaration; names that are target reserved words,
// refused by the check above this one; and the uppercase macro constants,
// which no schema ident collides with in practice — add any of them the day a
// specimen proves otherwise. Exact, case-sensitive match is correct: C++
// namespaces are case-sensitive.
var libcNamespaceScope = func() map[string]bool {
	m := map[string]bool{}
	for _, words := range []string{
		// <ctype.h>
		`isalnum isalpha isblank iscntrl isdigit isgraph islower isprint ispunct
		 isspace isupper isxdigit tolower toupper`,
		// <errno.h> — errno is an object-like macro, expands anywhere
		`errno`,
		// <fenv.h>
		`feclearexcept fegetexceptflag feraiseexcept fesetexceptflag fetestexcept
		 fegetround fesetround fegetenv feholdexcept fesetenv feupdateenv fenv_t
		 fexcept_t`,
		// <inttypes.h>
		`imaxabs imaxdiv strtoimax strtoumax wcstoimax wcstoumax imaxdiv_t`,
		// <locale.h>
		`localeconv setlocale lconv`,
		// <math.h> — base names; the f/l-suffixed variants join when a specimen asks
		`acos acosh asin asinh atan atan2 atanh cbrt ceil copysign cos cosh erf
		 erfc exp exp2 expm1 fabs fdim floor fma fmax fmin fmod frexp hypot ilogb
		 ldexp lgamma log log10 log1p log2 logb lrint llrint lround llround modf
		 nan nearbyint nextafter nexttoward pow remainder remquo rint round
		 scalbln scalbn sin sinh sqrt tan tanh tgamma trunc float_t double_t`,
		// <setjmp.h> — setjmp itself is a function-like macro
		`longjmp jmp_buf`,
		// <signal.h>
		`signal raise sig_atomic_t`,
		// <stdarg.h>
		`va_list`,
		// <stddef.h>
		`ptrdiff_t size_t max_align_t nullptr_t`,
		// <stdint.h>
		`intmax_t uintmax_t intptr_t uintptr_t
		 int8_t int16_t int32_t int64_t uint8_t uint16_t uint32_t uint64_t
		 int_least8_t int_least16_t int_least32_t int_least64_t
		 uint_least8_t uint_least16_t uint_least32_t uint_least64_t
		 int_fast8_t int_fast16_t int_fast32_t int_fast64_t
		 uint_fast8_t uint_fast16_t uint_fast32_t uint_fast64_t`,
		// <stdio.h> — stdin/stdout/stderr are object-like macros; FILE is the one
		// uppercase name a package could realistically reach for
		`clearerr fclose feof ferror fflush fgetc fgetpos fgets fopen fprintf
		 fputc fputs fread freopen fscanf fseek fsetpos ftell fwrite getc getchar
		 gets perror printf putc putchar puts remove rename rewind scanf setbuf
		 setvbuf snprintf sprintf sscanf tmpfile tmpnam ungetc vfprintf vfscanf
		 vprintf vscanf vsnprintf vsprintf vsscanf fpos_t stdin stdout stderr FILE`,
		// <stdlib.h> — the specimen's home
		`abort abs aligned_alloc atexit atof atoi atol atoll at_quick_exit
		 bsearch calloc div exit free getenv labs ldiv llabs lldiv malloc mblen
		 mbstowcs mbtowc qsort quick_exit rand realloc srand strtod strtof strtol
		 strtold strtoll strtoul strtoull system wcstombs wctomb div_t ldiv_t
		 lldiv_t`,
		// <string.h>
		`memchr memcmp memcpy memmove memset strcat strchr strcmp strcoll strcpy
		 strcspn strerror strlen strncat strncmp strncpy strpbrk strrchr strspn
		 strstr strtok strxfrm`,
		// <time.h>
		`asctime clock ctime difftime gmtime localtime mktime strftime time
		 timespec_get clock_t time_t timespec tm`,
		// <uchar.h> — char16_t/char32_t are C++ keywords, refused above
		`c16rtomb c32rtomb mbrtoc16 mbrtoc32`,
		// <wchar.h> — wchar_t is a C++ keyword, refused above
		`btowc fgetwc fgetws fputwc fputws fwide fwprintf fwscanf getwc getwchar
		 mbrlen mbrtowc mbsinit mbsrtowcs mbstate_t putwc putwchar swprintf
		 swscanf ungetwc vfwprintf vfwscanf vswprintf vswscanf vwprintf vwscanf
		 wcrtomb wcscat wcschr wcscmp wcscoll wcscpy wcscspn wcsftime wcslen
		 wcsncat wcsncmp wcsncpy wcspbrk wcsrchr wcsrtombs wcsspn wcsstr wcstod
		 wcstof wcstok wcstol wcstold wcstoll wcstombs wcstoul wcstoull wcsxfrm
		 wctob wint_t wmemchr wmemcmp wmemcpy wmemmove wmemset wprintf wscanf`,
		// <wctype.h>
		`iswalnum iswalpha iswblank iswcntrl iswdigit iswgraph iswlower iswprint
		 iswpunct iswspace iswupper iswxdigit iswctype towctrans towlower towupper
		 wctrans wctrans_t wctype wctype_t`,
	} {
		for w := range strings.FieldsSeq(words) {
			m[w] = true
		}
	}
	return m
}()

// jsObjectMembers are the members every JavaScript object inherits that a
// lowerCamelCase field spelling can reach (constructor from `constructor`,
// toString from `to_string`, and so on).
var jsObjectMembers = map[string]bool{
	"constructor": true, "hasOwnProperty": true, "isPrototypeOf": true,
	"propertyIsEnumerable": true, "toLocaleString": true, "toString": true, "valueOf": true,
}

// checkJavaScriptObjectMember refuses a name whose JavaScript member spelling
// is one every object inherits from Object.prototype (SPEC §4.6, §6.1). It
// applies to every name kind a target emits as an object member: a field, an
// enum or flags variant, and a union arm.
func (c *checker) checkJavaScriptObjectMember(name string, pos ast.Pos, what, noun string) {
	member := ir.DartMemberName(name)
	if !jsObjectMembers[member] {
		return
	}
	c.errf(pos, "%s %s becomes the JavaScript member %s, which every object inherits from Object.prototype; %s of that name shadows it — rename at the source (SPEC §4.6)", what, name, member, noun)
}

// goExportName delegates to the one true mapping (ir.GoExportName), which
// the Go backend also emits with — two names that collide under it cannot
// coexist in one type (SPEC §4.6).
func goExportName(name string) string {
	return ir.GoExportName(name)
}

func (c *checker) checkTargetNames() {
	checkName := func(name string, pos ast.Pos, what string) {
		if langs := c.reservedTargetLangs(name); len(langs) > 0 {
			c.errf(pos, "%s %q is a reserved word in %s — rename at the source; no escaping machinery (SPEC §4.6)",
				what, name, listReservedLangs(langs))
		}
	}
	// a name the Go escape carries (SPEC §4.6): Go is not refused for it
	checkEscaped := func(name string, pos ast.Pos, what string) {
		if langs := c.reservedTargetLangsGoEscaped(name); len(langs) > 0 {
			c.errf(pos, "%s %q is a reserved word in %s — rename at the source; no escaping machinery (SPEC §4.6)",
				what, name, listReservedLangs(langs))
		}
	}
	for _, f := range c.files {
		for _, d := range f.AST.Decls {
			if _, table := d.(*ast.TableDecl); table && d.DeclName() != "" {
				checkEscaped(d.DeclName(), d.DeclPos(), "declaration name")
			} else if d.DeclName() != "" {
				checkName(d.DeclName(), d.DeclPos(), "declaration name")
			}
			// each generated name records which field claims it and AS WHAT —
			// its own export, a length/count companion (SPEC §6.1), or a
			// claimed dispatch name — so a collision names the mechanism
			type claim struct {
				field string
				as    string // "" = the field's own name; else a description
			}
			var walkBlock func(b *ast.Block, owner string, export map[string]claim)
			walkBlock = func(b *ast.Block, owner string, export map[string]claim) {
				register := func(pos ast.Pos, fieldName, exp, as string) {
					// the Go target spells members with Go's initialisms
					// (internal/goname): ObjectId and ObjectID are two
					// members everywhere else and ONE Go field, so the Go
					// spelling is claimed in its own key space beside the
					// shared one, and refused when only it collides
					goKey := "\x00go:" + goname.Initialisms(exp)
					prev, ok := export[exp]
					where := "generated code"
					if !ok {
						if prevGo, okGo := export[goKey]; okGo && prevGo.field != fieldName {
							prev, ok = prevGo, true
							where = "the generated Go"
							exp = goname.Initialisms(exp)
						}
					}
					if !ok {
						export[exp] = claim{field: fieldName, as: as}
						export[goKey] = claim{field: fieldName, as: as}
						return
					}
					if prev.field == fieldName {
						return
					}
					describe := func(cl claim) string {
						if cl.field == "" {
							return cl.as // a claimed generated name, no field behind it
						}
						if cl.as == "" {
							return "field " + cl.field
						}
						return cl.as + " of field " + cl.field
					}
					c.errf(pos, "%s collides with %s (both become %s in %s) — rename at the source (SPEC §4.6)",
						describe(claim{field: fieldName, as: as}), describe(prev), exp, where)
				}
				for _, item := range b.Items {
					switch item := item.(type) {
					case *ast.Field:
						checkEscaped(item.Name, item.Pos, "field name")
						register(item.Pos, item.Name, goExportName(item.Name), "")
						// JavaScript storage members are lowerCamelCase own
						// properties of a plain class instance, so a field spelt
						// as an Object.prototype member would shadow it
						c.checkJavaScriptObjectMember(item.Name, item.Pos, "field", "a field")
						if owner != "" && goExportName(item.Name) == owner {
							c.errf(item.Pos, "field %s's exported name equals its declaring type %s — C# forbids a member sharing its enclosing type's name; rename at the source (SPEC §4.6)", item.Name, owner)
						}
						// generated companion storage claims names too: the
						// used length beside string/bytes, the used count
						// beside a counted array (SPEC §6.1)
						if item.Type.Kind == ast.ScalarString || item.Type.Kind == ast.ScalarWString || item.Type.Kind == ast.ScalarBytes {
							register(item.Pos, item.Name, goExportName(item.Name)+"Length", "the generated length companion")
						}
						if item.Array != nil && item.Array.Kind != ast.ArrayFixed {
							register(item.Pos, item.Name, goExportName(item.Name)+"Count", "the generated count companion")
						}
						// an optional's presence bool is storage too, and it
						// claims its name (docs/SPEC-TABLES.md §2.3)
						if item.Type.Optional {
							register(item.Pos, item.Name, goExportName(item.Name)+"Present", "the generated presence companion")
						}
					case *ast.IfItem:
						walkBlock(item.Then, owner, export)
						if item.Else != nil {
							walkBlock(item.Else, owner, export)
						}
					}
				}
			}
			switch d := d.(type) {
			case *ast.TypeDecl:
				walkBlock(d.Body, d.Name, map[string]claim{})
			case *ast.TableDecl:
				walkBlock(d.Body, d.Name, map[string]claim{})
			case *ast.EnumDecl:
				for _, v := range d.Variants {
					// None and Max are every enum's own names: the variant
					// rule refuses them (resolveEnum), once
					if reservedEnumVariant(v.Text) {
						continue
					}
					checkEscaped(v.Text, v.Pos, "enum variant")
					c.checkJavaScriptObjectMember(v.Text, v.Pos, "enum variant", "an enum variant")
				}
			case *ast.FlagsDecl:
				for _, v := range d.Variants {
					checkEscaped(v.Text, v.Pos, "flags variant")
					c.checkJavaScriptObjectMember(v.Text, v.Pos, "flags variant", "a flags variant")
				}
			}
		}
	}
}

// ---- claimed names (SPEC §4.6) ----

// tableRuntimeClaim says WHAT claims a registered runtime name, in the words
// its own reader needs.
//
// The registry is claimed in two scopes (docs/SPEC-TABLES.md §11) and the
// wording follows the scope, because the two have different readers. A
// VIEW-SURFACE name is refused in a unit with no table in it at all, and its
// author is owed the reason that refusal exists: the unit's generated VIEW
// FILE defines the name. Telling that author about "the generated TABLE-wire
// runtime" names a thing their unit does not have and cannot get.
// Everything else is refused only beside a table, where the table runtime is
// exactly what the reader is looking at.
func tableRuntimeClaim(gen string) string {
	if tablenames.InEveryUnit(gen) {
		return "the descriptor surface the unit's generated view file defines, in a unit that declares a table and in one that declares none (docs/SPEC-TABLES.md §8.2, §11)"
	}
	if gen[0] >= 'a' && gen[0] <= 'z' {
		// UNEXPORTED IS NOT PRIVATE, AND NEITHER IS snake_case. A
		// lowercase runtime name is still a unit-scope name a
		// declaration collides with exactly as a PascalCase one does —
		// `const tableJsonMaxDepth = 5` beside a table is a Go
		// redeclaration, and `int table_json_count;` beside one is a C
		// redeclaration. The diagnostic says WHICH BACKEND, because a
		// reader meeting it will otherwise wonder why a lowercase name
		// was reserved (§11) — and the answer differs by language, so
		// it is read from the registry rather than guessed from the
		// spelling.
		by := tablenames.By(gen)
		switch {
		case by&tablenames.Js != 0 && by&(tablenames.Go|tablenames.C) == 0:
			return "the generated TABLE-wire runtime's JavaScript half, which binds its private helpers at module scope, and an ES module's scope is the file the unit's own declarations are emitted into (docs/SPEC-TABLES.md §11)"
		case by&tablenames.Go != 0 && by&tablenames.C == 0:
			return "the generated TABLE-wire runtime's Go half, which puts unexported names at package scope where a Go package is one namespace (docs/SPEC-TABLES.md §11)"
		case by&tablenames.C != 0 && by&tablenames.Go == 0:
			return "the generated TABLE-wire runtime's C half, which spells its functions snake_case — the packet emitter's convention in that language — with no namespace to put them in (docs/SPEC-TABLES.md §11)"
		default:
			return "the generated TABLE-wire runtime's Go and C halves, which both put lowercase names at unit scope (docs/SPEC-TABLES.md §11)"
		}
	}
	return "the generated TABLE-wire runtime (docs/SPEC-TABLES.md)"
}

// rustConstantClaim names the Rust crate-scope constant a declaration lowers
// onto, in the scope that constant is claimed in.
func rustConstantClaim(gen string) string {
	if tablenames.InEveryUnit(gen) {
		return fmt.Sprintf("the descriptor surface's %s (Rust constant form of %s, which the unit's generated view file defines: docs/SPEC-TABLES.md §8.2, §11)",
			ir.RustConstName(gen), gen)
	}
	return fmt.Sprintf("the generated TABLE-wire runtime's %s (Rust constant form of %s, docs/SPEC-TABLES.md §11)",
		ir.RustConstName(gen), gen)
}

// JavaScriptUnbindableNames is every name no schema declaration, and no name
// derived from one, can take because the generated JavaScript module cannot
// bind it (SPEC §4.6, §6.1), and that no other rule already refuses.
func JavaScriptUnbindableNames() []string {
	return []string{"eval", "arguments", "undefined"}
}

// TypeScriptPredefinedTypeNames is every TypeScript predefined type name no
// other rule already refuses. A declaration the generated JavaScript makes a
// class or a type cannot take one (jsDeclBindsAType); a const is a value
// only, flags bind no name of their own, and TypeScript keeps values and
// types apart, so both can (SPEC §4.6, §6.1).
func TypeScriptPredefinedTypeNames() []string {
	return []string{"unknown", "never", "symbol", "number", "bigint"}
}

// jsDeclBindsAType reports whether the generated JavaScript binds a
// declaration's own name as a class or a type: a type, table or union is a
// class, and an enum is a type alias beside its frozen object. A const is a
// value, and flags bind no name of their own (their masks are
// <Name><Variant>), so TypeScript's type names stay open to both.
func jsDeclBindsAType(d ast.Decl) bool {
	switch d.(type) {
	case *ast.ConstDecl, *ast.FlagsDecl:
		return false
	}
	return true
}

// checkClaimedNames builds the FULL top-level symbol table generation will
// produce — every declaration plus every derived name any target emits (the
// split functions, constructors, size constants, tag/variant constants, the
// dispatch surface, the object families) — and refuses ANY duplicate. The
// registry is one map, so declared-vs-generated AND generated-vs-generated
// collisions are both caught (a unit whose generated symbols collide with
// each other cannot compile in any target, whatever the checker thinks).
func (c *checker) checkClaimedNames() {
	type origin struct {
		what string
		pos  ast.Pos
	}
	registry := map[string]origin{}
	add := func(name, what string, pos ast.Pos) {
		if prev, ok := registry[name]; ok {
			c.errf(pos, "%s collides with %s — both generate the symbol %s; rename at the source (SPEC §4.6)",
				what, prev.what, name)
			return
		}
		// Go spells top-level names with its initialisms (internal/goname),
		// so ProbeId and ProbeID are one Go symbol: claimed in a key space
		// of their own beside the shared one
		// (two of the compiler's own unit-level names, one per backend's
		// spelling of a shared runtime name, are not a user's collision)
		goKey := "\x00go:" + goname.Initialisms(name)
		if prev, ok := registry[goKey]; ok && (prev.pos != ast.Pos{} || pos != ast.Pos{}) {
			c.errf(pos, "%s collides with %s — both generate the Go symbol %s; rename at the source (SPEC §4.6)",
				what, prev.what, goname.Initialisms(name))
			return
		}
		registry[name] = origin{what: what, pos: pos}
		registry[goKey] = origin{what: what, pos: pos}
	}

	// unit-level symbols first, so every collision reports at the DECL side
	unitPos := ast.Pos{}
	add("ProtocolId", "the unit's generated ProtocolId", unitPos)
	// THE JAVASCRIPT MODULE SCOPE: every generated packet module binds these
	// beside the unit's own declarations (the runtime tier's scratch holders
	// and text validator, the flat tier's conversion scratch, build switch and
	// read slack), and an ES module refuses a second binding of one name.
	// globalThis is the one name the modules reach every builtin through,
	// so a unit name taking a builtin's name shadows nothing they call
	// (internal/codegen/js, internal/codegen/jstable).
	for _, gen := range []string{"NUMBER_SCRATCH", "BIGINT_SCRATCH", "BOOL_SCRATCH", "SC", "PRODUCTION", "FlatReadSlack", "validText", "globalThis"} {
		add(gen, "a binding every generated JavaScript packet module declares (SPEC §6.1)", unitPos)
	}
	// THE NAMES NO JAVASCRIPT MODULE CAN BIND. A declaration becomes a
	// module-scope binding of its own name (a class, a const) and a
	// declaration of it in the .d.ts. An ES module is strict code: it refuses
	// eval and arguments as a binding. undefined is the value the modules
	// compare against. Claimed for the whole unit, so a derived module-scope
	// name (a flags mask) is refused as well. A FIELD of any of these is a
	// property and binds nothing, so the refusal is here, at the declaration,
	// and not among the reserved words, which refuse every kind of name.
	// TypeScript's predefined type names are refused below, per declaration,
	// because only a declaration that becomes a class or type collides.
	for _, gen := range JavaScriptUnbindableNames() {
		add(gen, "a name no generated JavaScript module can bind (an ES module refuses eval and arguments as bindings, and undefined is the value its code compares against)", unitPos)
	}
	// THE VIEW'S OWN UNIT-SCOPE SPELLINGS (docs/SPEC-TABLES.md §8.3, §11),
	// refused as declaration names in EVERY unit, always. They belong to the
	// unit rather than to a declaration, so they are claimed once at unit
	// scope, as ProtocolId is (SPEC §6.1), and a unit that grows its first
	// table must not find a name that was free yesterday taken today.
	for _, gen := range []string{"UnitView", "unit_view", "UnitViewInfo", "ViewType", "ViewVocabulary", "ViewVariant", "ViewConstant"} {
		add(gen, "the generated unit registry (docs/SPEC-TABLES.md §8.3)", unitPos)
	}
	// names the generated Rust references unqualified: the serialize imports
	// (use serialize::{Stream, ReadStream, WriteStream}) and the prelude
	// items its emitted impls and expressions resolve through — a declaration
	// with any of these names shadows them and the crate cannot compile
	for _, gen := range []string{"serialize", "Stream", "ReadStream", "WriteStream", "Default", "From", "Ok", "Err"} {
		add(gen, "a name the generated Rust references unqualified (imports and prelude)", unitPos)
	}
	add("ErrValidation", "the unit's generated ErrValidation (Go)", unitPos)
	// the C# target's one namespace-level home for functions and constants:
	// a declaration named Schema would collide with the static class itself
	add("Schema", "the generated C# Schema class", unitPos)
	add("PROTOCOL_ID", "the unit's generated PROTOCOL_ID (Rust form)", unitPos)
	add("Error", "the unit's generated Error type (Rust form)", unitPos)
	add("Result", "the unit's generated Result alias (Rust form)", unitPos)
	// THE VIEW FILE'S DESCRIPTOR SURFACE, claimed in EVERY unit
	// (docs/SPEC-TABLES.md:560, §8.2, §11). Every unit is to emit a view
	// file, and a table-free unit's view carries the descriptor primitives
	// itself, behind the same include guard the table headers use, so a
	// name a unit may legally declare today would be a collision the day
	// its view is emitted. It is the rule the six view spellings above
	// already take, owed to the descriptors beside them for their reason.
	//
	// The list is not written here: internal/tablenames is the ONE
	// registry, read by this claim and held honest against what the
	// emitters actually emit. A second copy of it in this file is exactly
	// how the C# runtime's names came to be unclaimed in the first place.
	for _, gen := range tablenames.ClaimedInEveryUnit() {
		add(gen, tableRuntimeClaim(gen), unitPos)
	}
	// and the RUST CONSTANT SPACE of any view-surface name a port spells as a
	// crate-scope constant, on the same scope as the spelling it lowers from.
	// Rust's constant form is MANY-TO-ONE (below), so leaving the mapped
	// spelling free in a table-free unit would leave the every-unit claim
	// reachable through two other spellings of the one symbol.
	for _, gen := range tablenames.RustConstants() {
		if !tablenames.InEveryUnit(gen) {
			continue
		}
		add(ir.RustConstName(gen), rustConstantClaim(gen), unitPos)
	}
	// AND THE REST OF THE REGISTRY WHERE THE TABLE SOURCES ARE WRITTEN.
	// The announcement vocabulary (§3.3), the refusal vocabulary (§6.5,
	// §7, §19.2), the accelerators' runtimes and the cooked form's names
	// are defined by the generated TABLE sources and by no view file, so
	// the every-unit claim's one reason does not reach them: a packet-only
	// unit keeps `type Announce` and `const ok`, which SPEC §4.6 is the
	// page that says so.
	if len(c.tables) > 0 {
		// JavaScript names the variable descriptor registry after the package.
		// It shares module scope with declarations, unlike a nested member.
		add(strings.ToUpper(c.unit.Package[:1])+c.unit.Package[1:]+"UnitRegistry",
			"the generated JavaScript unit registry (docs/SPEC-TABLES.md §8.3, §11)", unitPos)
		for _, gen := range tablenames.ClaimedWithATable() {
			add(gen, tableRuntimeClaim(gen), unitPos)
		}
		// AND THE SAME NAMES IN THE RUST CONSTANT SPACE. Rust spells a
		// constant SCREAMING_SNAKE, and that spelling is MANY-TO-ONE:
		// TableCookMagic, TABLE_COOK_MAGIC and table_cook_magic all lower to
		// one crate-scope TABLE_COOK_MAGIC, so claiming the registered
		// spelling alone leaves the other two legal. What they generate is a
		// pair of ambiguous glob re-exports — the crate builds with a warning,
		// the user's own constant is silently shadowed at the crate root, and
		// a CONSUMER that names the symbol fails to compile under
		// ambiguous_glob_imports, which is deny-by-default and
		// future-incompatible.
		//
		// This is the claim two USER declarations already get from each other
		// ("const max_health … collides with const MaxHealth … both generate
		// the symbol MAX_HEALTH"), owed to the runtime for the same reason.
		// The view-surface members of this space are claimed above, in every
		// unit; what is left rides with the table sources that define it.
		for _, gen := range tablenames.RustConstants() {
			if tablenames.InEveryUnit(gen) {
				continue
			}
			add(ir.RustConstName(gen), rustConstantClaim(gen), unitPos)
		}
	}

	// THE RUST CRATE'S MODULE NAMES. lib.rs declares one module per schema
	// file (its lowercased basename), the table layer's per-file modules beside
	// it, the table runtimes, and the public `tables` module, all at the crate
	// root, where a declaration is glob re-exported too. A declaration named
	// like one of them is E0255 where lib.rs re-exports it by name, and is
	// silently shadowed by the module everywhere else, so the crate root loses
	// the user's type. Claimed for every target (SPEC §4.6): a file's own module
	// always, and the table layer's modules in a unit with tables, as the
	// table runtime's other names are (ClaimedWithATable, above). Last of the
	// unit-level claims, so a name one of them already holds stays theirs.
	for _, gen := range RustModuleNames(c.fileBases(), len(c.tables) > 0) {
		if _, taken := registry[gen]; taken {
			continue // a unit name claimed above (unit_view, serialize, announce): one module, never a user's collision
		}
		add(gen, "a module of the generated Rust crate (lib.rs)", unitPos)
	}

	declNames := make([]string, 0, len(c.astDecls))
	for name := range c.astDecls {
		declNames = append(declNames, name)
	}
	sort.Strings(declNames)
	c.checkGoEscapeClaims(declNames)
	// addRust registers a derived Rust spelling beside its Go/C++ siblings,
	// skipping a spelling that coincides with one already registered for the
	// same declaration (identical names would self-collide, not collide).
	addRust := func(name, what string, pos ast.Pos, siblings ...string) {
		if slices.Contains(siblings, name) {
			return
		}
		c.reserveCPrefix(name, pos)
		add(name, what, pos)
	}
	// Dart's explicit constants and flags masks use the shared member-name
	// mapping; type names stay verbatim. Claim the emitted spelling in this same
	// registry so initChat and init_chat both meet Chat's initChat helper.
	addDart := func(name, what string, pos ast.Pos, siblings ...string) {
		mapped := ir.DartMemberName(name)
		refuseDartMain(c, mapped, what, pos)
		if !slices.Contains(siblings, mapped) {
			add(mapped, what, pos)
		}
	}

	for _, name := range declNames {
		d := c.astDecls[name]
		c.reserveCPrefix(name, d.DeclPos())
		add(name, fmt.Sprintf("declaration %s", name), d.DeclPos())
		// a declaration the generated JavaScript makes a class or a type (a
		// type, table or union is a class; an enum is a type alias beside its
		// object) cannot take a TypeScript predefined type's name. A const is
		// a value, and flags emit only their masks, count and name functions,
		// so neither binds the name as a type and both keep it.
		refuseDartMain(c, name, fmt.Sprintf("declaration %s", name), d.DeclPos())
		if jsDeclBindsAType(d) && slices.Contains(TypeScriptPredefinedTypeNames(), name) {
			c.errf(d.DeclPos(), "declaration %s becomes a class or type in the generated JavaScript and its TypeScript declarations, and TypeScript refuses a class or type named after its predefined type %s; rename at the source (SPEC §4.6)", name, name)
		}
		switch d := d.(type) {
		case *ast.ConstDecl:
			// the Rust target spells constants SCREAMING_SNAKE in the flat
			// crate namespace
			addRust(ir.RustConstName(name), fmt.Sprintf("const %s's generated constant (Rust/C form)", name), d.DeclPos(), name)
			addDart(name, fmt.Sprintf("const %s's generated constant (Dart form)", name), d.DeclPos(), name, ir.RustConstName(name))
		case *ast.EnumDecl:
			// the Go target flattens variants into the package namespace;
			// the Rust target scopes them as associated consts, so their
			// SCREAMING_SNAKE spellings need only be unique WITHIN the enum —
			// including against the implicit NONE
			add(name+"None", fmt.Sprintf("enum %s's generated None constant", name), d.Pos)
			add(name+"Max", fmt.Sprintf("enum %s's generated Max extent (Go form)", name), d.Pos)
			assoc := map[string]string{
				"NONE": "the implicit None variant",
				"MAX":  "the generated Max extent",
			}
			for _, v := range d.Variants {
				if reservedEnumVariant(v.Text) {
					// THE RESERVED WORD IS ITS OWN DIAGNOSTIC, and the only
					// one worth reading: resolveEnum has already said "variant
					// None is a compile error — every enum has None = 0
					// implicitly". Registering it here would restate that in
					// three per-target spellings (the Go symbol, the Rust
					// associated const, the C #define), so one mistake would
					// greet a beginner with four errors of which one is
					// actionable. The collision checks stay live for every
					// name that merely COLLIDES — `none`, `NONE`, `max` — and
					// those are the names for which the per-target wording is
					// the whole explanation.
					continue
				}
				add(name+v.Text, fmt.Sprintf("enum %s's generated variant constant", name), v.Pos)
				rv := ir.RustConstName(v.Text)
				if prev, dup := assoc[rv]; dup {
					c.errf(v.Pos, "variant %s collides with %s inside enum %s (both become the associated constant %s in Rust) — rename at the source (SPEC §4.6)",
						v.Text, prev, name, rv)
				} else {
					assoc[rv] = "variant " + v.Text
				}
			}
			// the C target flattens variants as #define ENUM_VARIANT into the
			// one preprocessor namespace, plus _NONE, _MAX and the
			// debug-name function — spellings no other claim covers (they were
			// emitted and never registered, so a const like DriveModeLudicrous
			// beside enum DriveMode { Ludicrous } produced a silent duplicate
			// #define in C while every other target compiled)
			//
			// EACH SIDE NAMES ITSELF. One `whyC` for the three sentinels and
			// every variant made both halves of a collision read the same —
			// "enum E's generated variant constants (C form) collides with
			// enum E's generated variant constants (C form)" — so the C line
			// alone could not tell you which two declarations collided.
			addRust(ir.RustConstName(name)+"_NONE", fmt.Sprintf("enum %s's generated None constant (C form)", name), d.Pos, name+"None")
			addRust(ir.RustConstName(name)+"_MAX", fmt.Sprintf("enum %s's generated Max extent (C form)", name), d.Pos)
			addRust("enum_name_"+ir.RustSnake(name), fmt.Sprintf("enum %s's generated debug-name function (C form)", name), d.Pos)
			for _, v := range d.Variants {
				if reservedEnumVariant(v.Text) {
					continue // the reserved-word diagnostic above is the one to read
				}
				addRust(ir.RustConstName(name)+"_"+ir.RustConstName(v.Text),
					fmt.Sprintf("enum %s's generated variant constant %s (C form)", name, v.Text), v.Pos, name+v.Text)
			}
			if len(c.tables) > 0 {
				// the JavaScript table backend's per-enum identity pair
				// (docs/SPEC-TABLES.md §5, §11): C++ and C# overload the pair on
				// the enum's own type and JavaScript has no overloading, so its
				// spelling takes the enum's name in its own — one module-level
				// binding per enum, and a declaration of that name would be a
				// second binding for it. Claimed for EVERY enum of a unit that
				// declares a table, on the standing rule the runtime names
				// already follow: a name free today must not become a collision
				// the day a table gains a field of this type.
				whyIdentity := fmt.Sprintf("enum %s's generated TABLE-wire identity pair (JavaScript form)", name)
				add("TableEnumId"+name, whyIdentity, d.Pos)
				add("TableEnumValue"+name, whyIdentity, d.Pos)
				// and the JavaScript fixed form's text bridge (op 7): the name
				// lookup a fixed root's text read takes for an enum, a module-scope
				// map and its function, claimed on the same rule
				whyFixedName := fmt.Sprintf("enum %s's generated fixed-form name lookup (JavaScript form)", name)
				add(name+"FixedByName", whyFixedName, d.Pos)
				add(name+"FixedFromName", whyFixedName, d.Pos)
			}
		case *ast.UnionDecl:
			// the union's generated surface (SPEC §4.8): the <Name>Type tag
			// enum with None/Max and one constant per variant (flat in Go),
			// the wire pair and the bounds — plus the C forms: the flat
			// #define family and the tag debug-name function. Registering
			// them here is what refuses a union named Message in a unit with
			// messages (its MessageType/WriteMessage/ReadMessage collide
			// with the dispatch surface) — generated-vs-generated, one map.
			whyTag := fmt.Sprintf("union %s's generated tag enum", name)
			add(name+"Type", whyTag, d.Pos)
			add(name+"TypeNone", whyTag, d.Pos)
			add(name+"TypeMax", whyTag, d.Pos)
			for _, v := range d.Variants {
				add(name+"Type"+ir.GoExportName(v.Name), fmt.Sprintf("union %s's generated tag constant", name), v.Pos)
			}
			whyFn := fmt.Sprintf("union %s's generated functions and constants", name)
			add("Write"+name, whyFn, d.Pos)
			add("Read"+name, whyFn, d.Pos)
			add("Zero"+name, whyFn, d.Pos) // the C#/JS §5 zero-form helper
			add(name+"MaxBits", whyFn, d.Pos)
			add(name+"MaxBytes", whyFn, d.Pos)
			whyRustU := fmt.Sprintf("union %s's generated functions and constants (Rust/C form)", name)
			addRust("write_"+ir.RustSnake(name), whyRustU, d.Pos, "Write"+name)
			addRust("read_"+ir.RustSnake(name), whyRustU, d.Pos, "Read"+name)
			// the Elixir BITS-CONSUMED entry beside it (SPEC §5, §6.1): a union
			// named Frame claims read_frame_bits, so a second union named
			// FrameBits cannot take the same binding through read_frame_bits.
			addRust("read_"+ir.RustSnake(name)+"_bits", whyRustU, d.Pos, "Read"+name)
			addRust(ir.RustConstName(name+"MaxBits"), whyRustU, d.Pos, name+"MaxBits")
			addRust(ir.RustConstName(name+"MaxBytes"), whyRustU, d.Pos, name+"MaxBytes")
			whyCTag := fmt.Sprintf("union %s's generated tag constants (C form)", name)
			addRust(ir.RustConstName(name+"Type")+"_NONE", whyCTag, d.Pos, name+"TypeNone")
			addRust(ir.RustConstName(name+"Type")+"_MAX", whyCTag, d.Pos, name+"TypeMax")
			for _, v := range d.Variants {
				addRust(ir.RustConstName(name+"Type")+"_"+ir.RustConstName(v.Name), whyCTag, v.Pos, name+"Type"+ir.GoExportName(v.Name))
			}
			addRust("enum_name_"+ir.RustSnake(name+"Type"), fmt.Sprintf("union %s's generated tag debug-name function (C form)", name), d.Pos)
			// the C per-arm selectors (#449): <snake(union)>_select_<arm>,
			// one static function per arm in the data header. The spelling is
			// MANY-TO-ONE across legal declarations — Foo's arm select_bar and
			// FooSelect's arm bar both become foo_select_select_bar — and an
			// unclaimed pair was a redefinition in the C header while the
			// schema checked clean. Spelled exactly as internal/codegen/c's
			// emitUnionSelectors spells it; TestUnionArmSetterSetsTagAndArmC
			// holds the two together.
			for _, v := range d.Variants {
				addRust(ir.RustSnake(name)+"_select_"+v.Name,
					fmt.Sprintf("union %s's generated arm %s selector (C form)", name, v.Name), v.Pos)
			}
			// THE UNION TWIN (docs/SPEC-TABLES.md §7.2, §15): the blittable
			// `<Name>Row` a union takes in the Rust table surface, and the
			// `#[repr(C)]` overlay of its arms beside it. C++ spells the
			// overlay as an ANONYMOUS union inside the struct and claims
			// nothing for it; Rust has no anonymous union, so the overlay is a
			// real type with a real name and the name is claimed like any
			// other. Both are claimed for EVERY union of a unit that declares
			// a table, on this list's standing rule: a name free today must
			// not become a collision the day a table gains a field of this
			// type. `<Name>Row`'s pair for a `type` and a `table` is claimed
			// through tableGeneratedVerbs; a union is not a closure member
			// there, so its two are claimed here.
			if len(c.tables) > 0 {
				whyRow := fmt.Sprintf("union %s's generated blittable twin (docs/SPEC-TABLES.md §7.2, §15)", name)
				add(name+"Row", whyRow, d.Pos)
				add(name+"RowArms", whyRow, d.Pos)
			}
		case *ast.FlagsDecl:
			add(name+"Count", fmt.Sprintf("flags %s's generated Count constant", name), d.Pos)
			addRust(ir.RustConstName(name+"Count"), fmt.Sprintf("flags %s's generated Count constant (Rust/C form)", name), d.Pos, name+"Count")
			whyName := fmt.Sprintf("flags %s's generated name functions", name)
			add("FlagName"+name, whyName, d.Pos)
			add("FlagNames"+name, whyName, d.Pos)
			addRust("flag_name_"+ir.RustSnake(name), whyName+" (Rust/C form)", d.Pos)
			addRust("flag_names_"+ir.RustSnake(name), whyName+" (Rust/C form)", d.Pos)
			for _, v := range d.Variants {
				add(name+v.Text, fmt.Sprintf("flags %s's generated mask constant (Go form)", name), v.Pos)
				add(name+"_"+v.Text, fmt.Sprintf("flags %s's generated mask constant (C++ form)", name), v.Pos)
				addRust(ir.RustConstName(name)+"_"+ir.RustConstName(v.Text),
					fmt.Sprintf("flags %s's generated mask constant (Rust/C form)", name), v.Pos,
					name+v.Text, name+"_"+v.Text)
				addDart(name+v.Text, fmt.Sprintf("flags %s's generated mask constant (Dart form)", name), v.Pos,
					name+v.Text, name+"_"+v.Text, ir.RustConstName(name)+"_"+ir.RustConstName(v.Text))
			}
		case *ast.TypeDecl:
			c.addStructSymbols(add, addRust, name, d.DeclPos())
			switch {
			case c.tableClosure[name]:
				c.addTableSymbols(add, name, d.DeclPos())
			case len(c.tables) > 0:
				// EVERY TYPE IN THE UNIT HAS A VIEW (docs/SPEC-TABLES.md
				// §8.2), and a `type` no table reaches carries its descriptor
				// and its prefill in the view file rather than beside the
				// table runtime (§8.5). The four spellings that emission
				// takes are claimed together: widening one of them would
				// leave the others open (§11).
				why := fmt.Sprintf("%s's generated view descriptor (docs/SPEC-TABLES.md §8.2, §8.5)", name)
				for _, verb := range []string{"Reset", "TableType", "TableFields", "TableInfo"} {
					add(name+verb, why, d.DeclPos())
				}
			}
		case *ast.TableDecl:
			// a table generates its storage struct plus the Table codec and
			// descriptor family — no packet-wire symbols (docs/SPEC-TABLES.md)
			c.addTableSymbols(add, name, d.DeclPos())
			// Init IS NOT A SUFFIX, and it is the one generated spelling on
			// this surface that goes in FRONT of the name. addStructSymbols
			// has claimed it for a `type` since there were types —
			// construction defaults applied to existing managed storage — and
			// a TABLE in a managed language needs the same helper for the same
			// reason: a fixed-form read resets a value in place rather than
			// allocating one per record (internal/codegen/jstable). It is
			// claimed HERE and not in addTableSymbols because a `type` inside
			// a table's closure goes through both that function and
			// addStructSymbols, and a name claimed twice collides with itself.
			add("Init"+name, fmt.Sprintf("table %s's generated in-place reset (docs/SPEC-TABLES.md §11)", name), d.DeclPos())
			// A BLOCK-FORM table claims two more per out-of-line array,
			// because its row accessors are named after its fields: <Table>
			// followed by the PascalCase of the field's name hands back that
			// field's rows, and the same name with `Span` appended is the
			// contiguous view (§11, §19.2). This part of the set moves with
			// the declaration, which is why §11 states it as a rule.
			if st := c.tables[name]; st != nil {
				why := fmt.Sprintf("%s's generated block row accessors (docs/SPEC-TABLES.md §11, §19.2)", name)
				for _, f := range st.Fields {
					if !ir.BlockOutOfLine(f) {
						continue
					}
					accessor := name + ir.GoExportName(f.Name)
					add(accessor, why, d.DeclPos())
					add(accessor+"Span", why, d.DeclPos())
					add(accessor+"Rows", why, d.DeclPos())
					add(accessor+"RowsConst", why, d.DeclPos())
					add(accessor+"SpanConst", why, d.DeclPos())
				}
				// AND A MAP claims its whole lookup surface on the table
				// that declares it: <Table><Field> followed by Entry and
				// each of the calls a map is (docs/SPEC-TABLES.md §2.8,
				// §11). Like the block accessors, this part of the set moves
				// with the declaration rather than with the unit, which is
				// why §11 states it as a rule.
				whyMap := fmt.Sprintf("%s's generated map surface (docs/SPEC-TABLES.md §2.8, §11)", name)
				for _, f := range st.Fields {
					if !f.IsMap() {
						continue
					}
					base := name + ir.GoExportName(f.Name)
					for verb := range ir.AllMapFieldVerbs() {
						add(base+verb, whyMap, d.DeclPos())
					}
					add(base+"FindMut", whyMap, d.DeclPos())
				}
				// AND AN UNBOUNDED ARRAY claims four names on the table
				// that declares it: <Table><Field> followed by Add, Each,
				// Erase and At (docs/SPEC-TABLES.md §2.9, §11). Four where a map
				// claims eight, and the difference is the key on both sides:
				// an append needs none, so there is no entry to name, no
				// insert, no find and no index to accelerate.
				whyList := fmt.Sprintf("%s's generated unbounded-array surface (docs/SPEC-TABLES.md §2.9, §11)", name)
				for _, f := range st.Fields {
					if !f.IsList() {
						continue
					}
					base := name + ir.GoExportName(f.Name)
					for verb := range ir.AllListFieldVerbs() {
						add(base+verb, whyList, d.DeclPos())
					}
					add(base+"At", whyList, d.DeclPos())
				}
				// AND A TEXT LIST claims its element record and its three
				// accessors (docs/SPEC-TABLES.md §2.13, §11)
				whyText := fmt.Sprintf("%s's generated text-list surface (docs/SPEC-TABLES.md §2.13, §11)", name)
				for _, f := range st.Fields {
					if !f.IsTextList() {
						continue
					}
					base := name + ir.GoExportName(f.Name)
					for verb := range ir.AllTextListVerbs() {
						if verb == "Text" {
							continue // the element record, claimed as a closure member
						}
						add(base+verb, whyText, d.DeclPos())
					}
				}
			}
		}
	}
}

// addTableSymbols registers the TABLE-wire generated names of one closure
// member. The table surface is NAME-FIRST — <Name>Measure, <Name>Save,
// <Name>Load, <Name>Builder — so a table's whole surface autocompletes under
// its own name, while the TYPE wire stays verb-first (WriteX/ReadX): the verb
// position tells a reader which wire the call site is on (docs/SPEC-TABLES.md).
// Tables and types share ONE symbol table, and that is exactly what makes the
// unprefixed surface collision-free: a declaration colliding with any of
// these spellings is refused at the source.
// The C++ and C# table backends both spell this surface CamelCase, so one set
// of claims covers both; a port that spells it otherwise adds its spellings to
// the unit-level list in checkClaimedNames, which is where target-specific
// runtime names are reconciled.
func (c *checker) addTableSymbols(add func(name, what string, pos ast.Pos), name string, pos ast.Pos) {
	why := fmt.Sprintf("%s's generated TABLE-wire functions", name)
	// The runtime registry (internal/tablenames) claims one spelled per-table
	// literal at unit scope — <T>FixedPlanMax, the §5.2 template spelling
	// (docs/FIXED-FORM-ALGORITHM.md §5.2). A table whose own name spells that
	// same literal (a fixed table named T) would otherwise collide with its
	// own generated symbol — the same symbol claimed from two places — so a
	// spelling the runtime already claims is not re-added here; the runtime
	// claim still refuses a user declaration of the same name.
	claimedRuntime := make(map[string]bool)
	for _, gen := range tablenames.Claimed() {
		claimedRuntime[gen] = true
	}
	for _, verb := range tableGeneratedVerbs {
		if claimedRuntime[name+verb] {
			continue
		}
		add(name+verb, why, pos)
	}
	// BlockMaxBytes is the one name-first verb the RUST backend spells as a
	// crate-scope CONSTANT (<NAME>_BLOCK_MAX_BYTES), and Rust's constant
	// spelling is many-to-one — so the mapped spelling is claimed beside the
	// literal one, exactly as the unit-level runtime constants are.
	add(ir.RustConstName(name+"BlockMaxBytes"),
		fmt.Sprintf("%s's generated block extent constant (Rust form, docs/SPEC-TABLES.md §11)", name), pos)
}

// checkGoEscapeClaims claims the Go escape's spelling (SPEC §4.6, the Go
// escape), whatever target is generated: a table named with a Go word is the Go
// type ir.GoEscape(word), and every Go name generated from it begins with that
// spelling (the codecs are name-first: func_Reset, func_Load). Every other
// generated name begins with its own declaration's name or with a capitalised
// prefix, and a Go word is lowercase letters only, so a declaration whose name
// begins with the escaped spelling is the one way to collide with it, and it
// is refused by name.
func (c *checker) checkGoEscapeClaims(declNames []string) {
	for _, name := range declNames {
		if _, table := c.astDecls[name].(*ast.TableDecl); !table || !slices.Contains(targetReserved[name], "Go") {
			continue
		}
		esc := ir.GoEscape(name)
		for _, other := range declNames {
			if strings.HasPrefix(other, esc) {
				c.errf(c.astDecls[other].DeclPos(), "declaration %s collides with table %s's Go spelling: under the Go escape table %s is the Go type %s, and every Go name generated from it begins with %s — rename at the source (SPEC §4.6, the Go escape)",
					other, name, name, esc, esc)
			}
		}
	}
}

// tableGeneratedVerbs is the full name-first suffix set a closure member
// claims. The mutable-life suffixes (Builder, LoadMeasure, At) are
// claimed for EVERY closure member, not only pointer-bearing ones: a table
// gains or loses pointers as an edit, and a name that was free yesterday must
// not become a collision tomorrow (docs/SPEC-TABLES.md).
// The BLOCK spellings are claimed on the same terms: nothing declares the
// block form, every fixed table has one, and a table gains and loses the form
// as its closure gains and loses a pointer — so a name that was free yesterday
// must not become a collision tomorrow (§11).
// Open is the COOK's read side and the C++ table backend emits it, for every
// TABLE, because every table cooks and any table may be a cook's root
// (docs/SPEC-TABLES.md §7). Cook and CookMeasure are the WRITE side and no backend
// emits one — a build that writes a cook runs `schema cook` — and the claim is
// held while that emitter is absent, on the same rule: freeing a name now is a
// collision the day it lands. OpenWalk is NOT claimed: it named wire v1's
// validating walk, and §7's Open is a header match with no walk in it, so the
// name went with the design.
var tableGeneratedVerbs = []string{
	"Measure", "MeasureBody", "Save", "SaveInto", "SaveBody", "SaveBodyFields", "Load", "LoadBody", "LoadInto",
	// the MESSAGE FORM's three suffixes (docs/SPEC-TABLES.md §3.3), beside the
	// variable form's own. They are PLURAL because the form's primitive is a BATCH
	// of bodies of one root and a single message is the batch of one, and the
	// singular verbs are not claimed beside them: a surface with both would let
	// a caller write one message a call and never learn where the bandwidth is
	"MeasureMessages", "SaveMessages", "LoadMessages", "LoadMessagesMeasure", "SaveMessageBody", "LoadMessageBody",
	// and the JavaScript message body's write preflight, a module-scope
	// function per root that refuses in every build (docs/SPEC.md §5.1)
	"MessageBodyOk",
	"Reset", "LoadMeasure", "LoadMeasureParts", "LoadMeasureReason", "LoadMeasureWalk", "MeasureReason", "CookMeasureReason", "LoadBuilder", "TableType", "Builder",
	// the read's two entries over a caller's region and a builder, which the
	// plain Load and LoadBuilder and the integrity form call (docs/SPEC-TABLES.md §6.5)
	"LoadRegion", "LoadBuilderRead",
	"At", "Emplace", "Pack", "PackMeasure",
	// the FLAT NODE TABLE's own spellings (docs/SPEC-TABLES.md §3.1): the
	// numbering walk, the two wire entries it feeds, and the four answers a
	// LOAD needs about a wire type id
	"Number", "NumberFrom", "MeasureWire", "SaveWire",
	"NodeStorage", "NodePlace", "NodeAlloc", "NodeBody",
	// the cook's WRITE side (docs/SPEC-TABLES.md §7.6): the record writer every
	// closure member gets, and the pointered root's layout pass and its two
	// context-templated entries
	"Cook", "CookMeasure", "CookBody", "CookLayout", "CookMeasureFrom", "CookFrom",
	"Open", "TableFields", "TableInfo",
	// RETAIN-UNKNOWN's own spellings (docs/SPEC-TABLES.md §6.6). Three are the
	// SURFACE the page owes §11, which is LoadRetain, MeasureRetain and
	// SaveRetain, and the rest are what carries them: the second family of
	// body functions,
	// the wire pair over a pointered root, the node dispatch that reaches each
	// record's body, and the MESSAGE form's two: the form 2 READ, which
	// retains against the connection's vocabulary, and the form 2 WRITE, which
	// is refused by name (§3.3).
	// Every one is emitted, so every one is claimed on this list's own rule.
	"LoadRetain", "LoadRetainBuilder", "MeasureRetain", "SaveRetain", "LoadRetainMessages", "SaveRetainMessages",
	"LoadBodyRetain", "LoadMessageBodyRetain", "MeasureBodyRetain", "SaveBodyRetain", "SaveBodyFieldsRetain",
	"MeasureWireRetain", "SaveWireRetain", "NodeBodyRetain",
	"FromJson", "ToJson", "ToJsonMeasure", "ToJsonMeasureReason",
	// The variable-form JavaScript module also carries the bytes entry beside
	// the string entry (docs/SPEC-TABLES.md §16.2), so its suffix is claimed
	// on this list's own rule.
	"FromJsonBytes", "FromJsonInto", "FromJsonBytesInto",
	// docs/SPEC-TABLES.md §16.2's three options ride in the Go backend's With
	// calls beside the plain three, so their suffixes are claimed on the same rule
	"FromJsonWith", "ToJsonWith", "ToJsonMeasureWith",
	// the TEXT TRANSPORT helpers (docs/SPEC-TABLES.md §16.8): the Go backend
	// emits <Name>SaveText and <Name>LoadText beside the JSON functions, for
	// base64 of the binary wire, so both suffixes are claimed on this list's own
	// rule: a schema declaring Root and RootSaveText would otherwise pass
	// checking and redeclare the function in the generated package.
	"SaveText", "LoadText",
	// the TEXT FORM's three package-level helpers (docs/SPEC-TABLES.md §16.4):
	// <Name>LoadTextForm reads the document strictly, <Name>SaveTextForm writes
	// it back, and <Name>EditTextForm replaces scalars by their token spans, and
	// each is a package-level function Go emits beside the JSON functions, so
	// each is claimed on this list's own rule.
	"LoadTextForm", "SaveTextForm", "EditTextForm",
	// and the STRICT read itself (docs/SPEC-TABLES.md §6.5): one call, its own
	// builder, one typed reason, emitted beside the plain reads.
	"ReadStrict",
	"Block", "BlockStorage", "BlockBegin", "BlockBytes", "BlockMaxBytes", "BlockOpen", "Counts",
	// THE FIXED FORM's spellings (docs/SPEC-TABLES.md §3.4). Nothing declares
	// the form and every fixed table whose closure §3.4 lays out has one, so a
	// name that is free today becomes a collision the day a field of the type
	// changes — which is this list's own rule. The C backend spells the same
	// set in snake_case (<name>_fixed_save) and the two are one claim.
	"FixedMeasure", "FixedSave", "FixedSaveReason", "FixedLoad", "FixedWriteBody", "FixedLeaves",
	"FixedBodyBytes", "FixedRecordBytes", "FixedHash", "FixedLayout", "FixedLayoutBytes",
	"FixedDst", "FixedPlan", "FixedPlanCount", "FixedPlanGuarded", "FixedCover",
	// and §3.4's READ-SIDE BOUNDS: the straight-line pass a read makes after
	// the copy, and the per-type body it calls. Claimed for EVERY closure
	// member and not only the ones that declare a bound today — a field gains
	// a `min` or a `max`, or a union or an enum, as an ordinary edit, and the
	// name has to already be taken when it does.
	"FixedBounds", "FixedBoundsBody",
	// the FIXED FORM's WRITE-SIDE CHECK (docs/SPEC-TABLES.md §3.4): the fast
	// per-value pass and its exact twin, each a package-level function Go emits
	// for every fixed table, claimed on this list's own rule.
	"FixedCheckBody", "FixedCheckBodyExact",
	// and the batch save's refusal path, which the JavaScript backend emits as
	// a module-scope function for every fixed table, claimed on the same rule.
	"FixedRefuseBatch",
	// and the read's dead-byte check (docs/FIXED-FORM-ALGORITHM.md §4.1), which
	// the JavaScript backend emits as a module-scope function for every fixed
	// table, claimed on the same rule.
	"FixedCheckDead", "FixedCheckRead",
	// and the fixed root's TEXT BRIDGE (op 7): the JavaScript backend emits
	// <T>FixedFromText at module scope for every fixed type, claimed on the
	// same rule (an enum's name lookup is claimed with its identity pair).
	"FixedFromText",
	// and the read's FINITE PASS (docs/SPEC-TABLES.md §3.3), run before the
	// bounds pass: emitted for every fixed type that holds a float, and a
	// field gains a float as an ordinary edit, so it is claimed on the same rule.
	"FixedFiniteBody",
	// Go emits these package-level fixed-form image and hole data and the
	// maximum plan capacity for each root table (docs/SPEC-TABLES.md §3.4).
	// The bound probe is also an exported package-level helper emitted for
	// each root (docs/SPEC-TABLES.md, “The bound probes”, §4).
	"FixedResetImage", "FixedHoles", "FixedLineageHoles", "FixedPlanMax", "GenPastBound",
	// and the plain load's package plan buffer, which the form-3 read passes
	// to <Name>FixedLoad (docs/SPEC-TABLES.md §3.4)
	"FixedReadPlan", "FixedLoadWalk",
	// THE READING TIER'S OWN SIX (internal/codegen/jstable). A language with no
	// struct layout cannot land a plan at `offsetof( T, member )`, so it lands
	// it in a canonical body image and then PROJECTS that image into the
	// language's own objects — which is a per-declaration decode function C++
	// gets for free, because there a struct IS its bytes. The prefill, the
	// identity plan and the plan constructor are the same story: storage the
	// reference holds in the type system, a reading tier holds in named module
	// data. The two hash halves are one more: a sixty-four-bit constant is two
	// uint32 lanes wherever a BigInt on a per-record compare would be an
	// allocation per record, and the pair is claimed beside FixedHash rather
	// than instead of it, because both spellings are emitted somewhere.
	"FixedDecode", "FixedPrefill", "FixedIdentity", "FixedNewPlan", "FixedHashLo", "FixedHashHi",
	// The fixed tables are module-private and frozen on the JS leg, and each
	// is handed out by a copying accessor instead: four more per declaration.
	"FixedDstCopy", "FixedIdentityCopy", "FixedLayoutCopy", "FixedPrefillCopy",
	// AND §5'S THREE (docs/FIXED-FORM-ALGORITHM.md §5.2): a fixed table reads
	// BACKWARD and never forward, so every root carries its LINEAGE as static
	// data — the known layouts oldest first, the floor as one number, and one
	// plan per entry laid down at module load from the lock's bytes. They are
	// per-declaration for the same reason the identity plan is: a lineage
	// belongs to one table and a unit can declare several.
	"FixedKnown", "FixedFloor", "FixedLineagePlans",
	// and the JS leg's lock-byte views beside FixedKnown: the DataView each
	// known layout's compare reads through rides in <Name>FixedKnownViews, a
	// module-scope binding per declaration (internal/codegen/jstable)
	"FixedKnownViews",
	// THE C BACKEND's own name-first spellings (internal/codegen/ctable). C++
	// and C# put these on a class — a builder's Lock, a storage's Create, a
	// block type's Type — and a member function claims nothing. C has no
	// members, so each is a free function under its owner's name, and the
	// comment above this list is the rule they are added under: a port that
	// spells the surface otherwise adds its spellings here.
	"BuilderInit", "BuilderInitWithAllocator", "BuilderShutdown", "BuilderLock", "BuilderRoot",
	"OpenEx", "BlockOpenEx", "BlockOpenConst", "BlockOpenConstEx", "BlockOpenCheck", "BlockConst", "BlockBytesConst",
	"CookWithAllocator", "CookMeasureWithAllocator", "CookExtent",
	"MeasureRetainWithAllocator", "SaveRetainWithAllocator",
	"LoadMeasureMessages", "LoadMeasureMessagesEx", "MeasureMessagesWithAllocator", "SaveMessagesWithAllocator",
	"LoadMeasureEx", "MeasureWithAllocator", "SaveWithAllocator", "ToJsonWithAllocator", "ToJsonMeasureWithAllocator",
	"BlockStorageCreate", "BlockStorageDestroy", "BlockType",
	// the C# BLITTABLE records take claimed suffixes in the package namespace
	// rather than a nested namespace of their own: a generated namespace named
	// by a common noun is a collision class no refusal can close, because it
	// collides with declarations in OTHER units of the same assembly and this
	// compiler sees one unit (docs/SPEC-TABLES.md §19.2).
	"Row", "BlockProjection",
	// the DART extension that carries a closure member's table verbs
	// (internal/codegen/darttable): a `type`'s class belongs to the packet
	// emitter, so Dart adds the verbs through `extension <Name>Table on
	// <Name>` — and an extension is applicable only where its NAME is in
	// scope, so the name is real and is claimed like any other.
	"Table",
}

// dartTableMembers are the TABLE VERBS the Dart backend puts on the VALUE:
// methods on a generated table class, extension methods on a `type`'s
// packet-emitted class (docs/SPEC-TABLES.md §11). A FIELD whose Dart spelling is
// one of them either collides with the method outright (on a class, a static
// and an instance member cannot share a name and neither can two instance
// members) or SILENTLY HIDES it (on an extension, an instance member always
// beats an extension member) — and a silently hidden verb is the worse of the
// two, so both are refused here.
//
// The list is the whole per-member surface and nothing else: the descriptors
// stay library-scope constants and the accessors stay on <Name>TableFields,
// precisely so this list is twelve names rather than twenty-five.
var dartTableMembers = []string{
	"reset", "measure", "save", "saveBody", "load", "loadBody",
	"fromJson", "toJson", "toJsonMeasure",
	// RETAIN-UNKNOWN's three (docs/SPEC-TABLES.md §6.6), which take this
	// backend's claimed verbs from nine to twelve. They are claimed with the
	// feature and not with the port: a claim the page states and the checker
	// does not make is a name a user may still take.
	"loadRetain", "measureRetain", "saveRetain",
}

// tableBuilderMembers are the member names of a generated <Name>Builder. A
// member function hides a type name it shares, so a table whose NAME is one of
// these produces a header that cannot compile — silently, at the user's build
// rather than ours. The two accessors that a real schema would plausibly hit
// were renamed instead (Root -> GetRoot, Const -> AsConst, because `table Root`
// is this spec's own canonical example); the rest are refused here, so no
// legal schema can reach a non-compiling header through this door.
var tableBuilderMembers = []string{
	"Alloc", "AllocBytes", "AllocString", "AsConst", "GetRoot", "Lock", "Locked", "Region", "RegionBytes",
	"Worker", "arena", "main", "region", "region_bytes", "root_ref",
}

// addStructSymbols registers the per-type generated names: the split
// functions, the constructor, and the size constants — plus their flat Rust
// spellings (new() is associated and claims nothing).
func (c *checker) addStructSymbols(add func(name, what string, pos ast.Pos), addRust func(name, what string, pos ast.Pos, siblings ...string), name string, pos ast.Pos) {
	why := fmt.Sprintf("type %s's generated functions and constants", name)
	add("Write"+name, why, pos)
	add("Read"+name, why, pos)
	add("New"+name, why, pos)
	add("Zero"+name, why, pos) // the C# §5 zero-form helper (branch zeroing, storage reset)
	add("Init"+name, why, pos) // construction defaults applied to existing managed storage
	add("init"+name, why+" (Dart form)", pos)
	add(name+"MaxBits", why, pos)
	add(name+"MaxBytes", why, pos)
	whyRust := fmt.Sprintf("type %s's generated functions and constants (Rust/C form)", name)
	addRust("write_"+ir.RustSnake(name), whyRust, pos, "Write"+name)
	addRust("read_"+ir.RustSnake(name), whyRust, pos, "Read"+name)
	// the Elixir BITS-CONSUMED entry beside it (SPEC §5, §6.1): `type Frame`
	// claims read_frame_bits, so a `type FrameBits` cannot take the same
	// module binding through its own read_frame_bits.
	addRust("read_"+ir.RustSnake(name)+"_bits", whyRust, pos, "Read"+name)
	addRust(ir.RustConstName(name+"MaxBits"), whyRust, pos, name+"MaxBits")
	addRust(ir.RustConstName(name+"MaxBytes"), whyRust, pos, name+"MaxBytes")
}

// ---- assembly ----

func (c *checker) assemble() {
	u := c.unit
	for _, f := range c.files {
		irf := &ir.File{Base: f.Base, Path: f.Path}
		for _, d := range f.AST.Decls {
			switch d := d.(type) {
			case *ast.ConstDecl:
				if e := c.constant[d.Name]; e != nil && e.state == 2 {
					irf.Decls = append(irf.Decls, e.out)
					u.Consts[d.Name] = e.out
				}
			case *ast.EnumDecl:
				if en := c.enums[d.Name]; en != nil {
					irf.Decls = append(irf.Decls, en)
					u.Enums[d.Name] = en
				}
			case *ast.FlagsDecl:
				if fl := c.flagsD[d.Name]; fl != nil {
					irf.Decls = append(irf.Decls, fl)
					u.Flags[d.Name] = fl
				}
			case *ast.TypeDecl:
				st := c.structs[d.Name]
				irf.Decls = append(irf.Decls, st)
				u.Structs[d.Name] = st
			case *ast.TableDecl:
				// tables assemble BESIDE the decl stream, never into it
				// (docs/SPEC-TABLES.md): File.Decls and Unit.Structs feed the
				// packet backends and the wire projection, and a table must
				// move neither a generated packet byte nor the protocol id
				// a map's GENERATED ENTRY assembles as a table of the closure
				// (docs/SPEC-TABLES.md §2.8), BEFORE the table that declares
				// the map: a header emits in this order, and an entry's record
				// must be declared before the record that holds its array
				for _, entry := range c.mapEntriesFor[d.Name] {
					irf.Tables = append(irf.Tables, entry)
					u.Tables[entry.Name] = entry
				}
				tbl := c.tables[d.Name]
				irf.Tables = append(irf.Tables, tbl)
				u.Tables[d.Name] = tbl
			case *ast.UnionDecl:
				un := c.unions[d.Name]
				if un.TableClosureOnly() {
					// a TABLE-CLOSURE union assembles BESIDE the decl stream,
					// as a table does (docs/SPEC-TABLES.md §2.6): it has no packet
					// wire, so the packet backends and the projection never meet
					// it, and adding such an arm moves no protocol id
					irf.TableUnions = append(irf.TableUnions, un)
					u.TableUnions[d.Name] = un
					continue
				}
				irf.Decls = append(irf.Decls, un)
				u.Unions[d.Name] = un
			}
		}
		u.Files = append(u.Files, irf)
	}
	maps.Copy(u.DeclFile, c.declFile)
}

// checkZeroBitPacketArrays refuses a packet counted array whose ELEMENT
// encodes in zero bits (SPEC §4.6): an empty type, a ranged integer or fixed
// value with min = max, or a type all of whose fields cost nothing. The count
// is the only thing that varies on such a field, so a hostile count would be
// almost the whole wire cost while the reader still materializes the declared
// bound in memory. A fixed [N]T is not refused: its extent is a compile-time
// constant, so no value read from the wire chooses its size.
func (c *checker) checkZeroBitPacketArrays() {
	refuse := func(owner, arm string, f *ir.Field) {
		if f.Array != ir.ArrayCounted {
			return
		}
		elem := *f
		elem.Array = ir.ArrayNone
		if ir.MaxBitsField(&elem) != 0 {
			return
		}
		pos := ast.Pos{}
		if d, ok := c.astDecls[owner]; ok {
			pos = d.DeclPos()
		}
		where := fmt.Sprintf("field %s", f.Name)
		if arm != "" {
			where = fmt.Sprintf("union %s: arm %s", owner, arm)
		}
		c.errf(pos, "%s: a counted array whose element encodes in zero bits is refused — its count would be almost the whole cost on the wire while the reader still materializes the declared bound in memory; give the element a wire bit (an empty type, a min = max range and a type of zero-bit fields all cost none) (SPEC §4.6)", where)
	}

	names := make([]string, 0, len(c.unit.Structs))
	for name := range c.unit.Structs {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		for _, f := range c.unit.Structs[name].Fields {
			refuse(name, "", f)
		}
	}

	unions := make([]string, 0, len(c.unit.Unions))
	for name := range c.unit.Unions {
		unions = append(unions, name)
	}
	sort.Strings(unions)
	for _, name := range unions {
		for _, v := range c.unit.Unions[name].Variants {
			if v.F != nil {
				refuse(name, v.Name, v.F)
			}
		}
	}
}

// checkSizes refuses a unit whose derived sizes pass the caps [ir.CheckSizes]
// holds: a wire width, a record's storage, an array's whole storage, a block
// form's extent. Individual bounds are capped at int32 (SPEC §4.3) and their
// PRODUCT was not, so a schema of legal bounds could reach a backend carrying
// arithmetic that no longer fit, and a generated file could carry a negative
// stride or a wrapped buffer bound (SPEC §4.6, docs/SPEC-TABLES.md §11).
//
// It runs over the ASSEMBLED unit, because the sizes are derived from resolved
// bounds, and only when the unit is otherwise clean: a size computed from a
// field the checker already refused describes nothing.
func (c *checker) checkSizes() {
	if len(c.errs) > 0 {
		return
	}
	for _, e := range append(ir.CheckSizes(c.unit), ir.CheckBinaryDepth(c.unit)...) {
		// a generated map entry has no declaration: walk its MapEntryOf
		// ("<owner>.<field>") up to the table that declares the map
		owner := e.Owner
		for c.astDecls[owner] == nil && c.tables[owner] != nil && c.tables[owner].MapEntryOf != "" {
			owner, _, _ = strings.Cut(c.tables[owner].MapEntryOf, ".")
		}
		pos := ast.Pos{}
		if d, ok := c.astDecls[owner]; ok {
			pos = d.DeclPos()
		}
		c.errf(pos, "%s", e.Error())
	}
}

// ---- the protocol id (SPEC §3.1) ----

// protocolIdFromProjection is the unit's identity: the low 64 bits of SHA-256
// over the WIRE SHAPE PROJECTION (ir.WireProjection), not over the schema
// source.
//
// The source hash it replaced was safe in the direction that matters — it
// could produce a spurious mismatch but never a spurious match — and it moved
// the id for a comment, a blank line, a renamed file, or a field that costs
// zero wire bits. Each of those bought a coordinated redeploy for nothing.
//
// The projection is text, so what the id depends on can be printed and read
// (`schema projection`). A wire-affecting fact missing from it would be the
// dangerous kind of bug, which is why it is a reviewable artifact rather than
// a walk over the IR structs.
func protocolIdFromProjection(u *ir.Unit) uint64 {
	h := sha256.New()
	h.Write([]byte(ir.WireProjection(u)))
	sum := h.Sum(nil)
	return binary.BigEndian.Uint64(sum[24:32])
}

// ---- what the C target reserves in the PREPROCESSOR namespace ----
//
// C's preprocessor is the one place a generated name and a DECLARED name meet
// with no compiler between them. In the C target a schema's constants, enum
// variants and flag masks are all `#define`s (SPEC §6.1's C column, by ruling:
// a macro carries no storage and works in every context C has), and the
// generated sources define macros of their own beside them — the include
// guards, the packet emitter's SCHEMA_UNUSED and its inlining demand, the table
// backend's per-package guards and its force-inline qualifier.
//
// A collision between the two is NOT a redeclaration error the way two typedefs
// would be. It is a SILENT REWRITE: the generator's `#ifndef` sees the user's
// definition already standing, skips its own, and every later use expands to
// something else entirely. Nothing in the build says so.
//
// So the set is enumerated and refused. It is a SET rather than a prefix on
// purpose: `enum SchemaKind` folds to SCHEMA_KIND_ALPHA, which collides with
// nothing, and refusing it would take a name away from every schema for free.
// What is refused is what the generator actually defines.
//
// The lowercase half is a prefix, and that one is honest as a prefix: a C
// declaration keeps its schema spelling verbatim, the emitters' own helpers all
// carry `schema_` with a trailing underscore (schema_utf8_valid_, and the table
// backend's schema_<package>_..._ externals), and those are derived from
// declaration names so no finite list can cover them.

// cReservedMacros is every UPPERCASE macro the C target defines for this unit:
// the fixed ones the two emitters carry, the per-package ones, and the include
// guard of every file. It is computed rather than listed because the last two
// families embed the package and the file base.
func (c *checker) cReservedMacros() map[string]bool {
	out := map[string]bool{}
	for _, fixed := range []string{
		// the packet emitter's own (internal/codegen/c)
		"SCHEMA_UNUSED", "SCHEMA_C_READ_INLINE", "SCHEMA_C_WRITE_INLINE",
		"SCHEMA_C_SPINE_INLINE_DEFINED", "SCHEMA_UTF8_VALID_DEFINED", "SCHEMA_FLAG_APPEND_DEFINED",
		// the table backend's (internal/codegen/ctable)
		"SCHEMA_C_ALIGN16", "SCHEMA_TABLE_ALIGNOF", "SCHEMA_TABLE_ATOMIC", "SCHEMA_TABLE_STATIC_ASSERT",
		"SCHEMA_TABLE_KEYED_AT",
		// the FIXED FORM's two (docs/SPEC-TABLES.md §3.4): a guard sentinel that
		// does not fit an int enum, and the restrict spelling the read loop needs
		"SCHEMA_TABLE_FIXED_NO_GUARD", "SCHEMA_TABLE_RESTRICT",
	} {
		out[fixed] = true
	}
	pkg := strings.ToUpper(c.unit.Package)
	if pkg == "" {
		return out
	}
	for _, per := range []string{
		"_TABLE_PRIMITIVES", "_TABLE_ARENA", "_TABLE_COOK", "_BLOCK_PRIMITIVES",
		"_BUILD_VERSION", "_BUILD_VERSION_VALUE", "_TABLE_INLINE",
	} {
		out["SCHEMA_"+pkg+per] = true
	}
	for _, f := range c.files {
		for _, part := range []string{"", "wire", "table", "block"} {
			out[ccommon.HeaderGuard(c.unit.Package, f.Base, part)] = true
		}
	}
	return out
}

// refuseDartMain refuses a declaration whose top-level Dart spelling is
// main (SPEC §4.6): Dart reserves main to the entry point, and a library that
// declares main as anything but a function does not compile. Dart spells a
// type, table, enum or union verbatim and a const or flags mask through the
// member mapping (ir.DartMemberName), so both are tested. No emitter rename
// can carry the name: an enum's type IS its schema name, so it is refused at
// check for every target, naming Dart.
func refuseDartMain(c *checker, spelled, what string, pos ast.Pos) {
	if spelled != "main" {
		return
	}
	c.errf(pos, "%s is spelled main in the generated Dart, and Dart reserves a library's main for the entry point, a function; rename at the source (SPEC §4.6)", what)
}

// reserveCPrefix refuses one generated C spelling that the generator already
// owns. It is called with the DECLARED name and with every derived C spelling
// beside it, because either can be the one that collides: `type schema_thing`
// emits that typedef verbatim, and `enum Schema { Unused }` emits
// `#define SCHEMA_UNUSED`, which is the packet emitter's own macro.
func (c *checker) reserveCPrefix(name string, pos ast.Pos) {
	if strings.HasPrefix(name, "schema_") {
		c.errf(pos, "%s carries the schema_ prefix, which the C target reserves for the names the "+
			"generator emits itself (SPEC §6.1) — rename at the source", name)
		return
	}
	if c.cReserved == nil {
		c.cReserved = c.cReservedMacros()
	}
	if c.cReserved[name] {
		c.errf(pos, "%s is a macro the generated C defines (SPEC §6.1's C column). A schema's constants, "+
			"enum variants and flag masks are #defines in that target, and a collision with a generated "+
			"macro is a SILENT REWRITE rather than a redeclaration error — the generator's #ifndef sees "+
			"yours and skips its own. Rename at the source", name)
	}
}

// checkTableArmsReached refuses a union with a TABLE arm that no table closure
// reaches (docs/SPEC-TABLES.md §2.6, §11): a table arm is a table-closure
// construct, and a union outside one is declared for the type wire, where a
// payload is a `type`. Sorted, so the diagnostics never shuffle run to run.
func (c *checker) checkTableArmsReached(closure map[string]bool) {
	reached := map[string]bool{}
	// An arm reaches its named union transitively, including when the name
	// is the element of a bounded array (§2.6). Mark before descending so
	// shared subgraphs are visited once and rejected cycles cannot loop here.
	var reach func(*ir.Union)
	reach = func(un *ir.Union) {
		if un == nil || reached[un.Name] {
			return
		}
		reached[un.Name] = true
		for _, v := range un.Variants {
			if v.F == nil || v.F.Type.Kind != ir.TNamed {
				continue
			}
			if nested, ok := v.F.Type.Ref.(*ir.Union); ok {
				reach(nested)
			}
		}
	}
	for name := range closure {
		st := c.closureMember(name)
		if st == nil {
			continue
		}
		for _, f := range st.Fields {
			if un, ok := f.Type.Ref.(*ir.Union); ok && f.Type.Kind == ir.TNamed {
				reach(un)
			}
		}
	}
	// and every union a closure member's body NAMED, including in a field
	// that some other rule then refused: the author held it where the
	// refusal here would tell them to hold it, so restating that would be a
	// second error prescribing what the source already does (#521 G-09).
	for union, owners := range c.unionNamedBy {
		for _, owner := range owners {
			if closure[owner] {
				reach(c.unions[union])
			}
		}
	}
	names := make([]string, 0, len(c.unions))
	for name := range c.unions {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		un := c.unions[name]
		if !un.TableClosureOnly() || reached[name] {
			continue
		}
		pos := ast.Pos{}
		if d, ok := c.astDecls[name]; ok {
			pos = d.DeclPos()
		}
		c.errf(pos, "union %s: the arm %s is not a declared type, and no table reaches %s — such an arm is a table-closure construct, and a union outside one takes `type` payloads only; hold the union in a table body, or make the arm a type (docs/SPEC-TABLES.md §2.6, §11, §15)",
			name, un.GeneralArm(), name)
	}
}

// reservedEnumVariant reports whether a variant name is one of the two every
// enum generates for itself (SPEC §4.2): the implicit None = 0 and the exported
// Max extent. Count is NOT reserved: an enum has no Count, so it is an ordinary
// variant name. resolveEnum refuses each reserved name by name, with the
// sentence that says what the enum already carries; checkClaimedNames reads
// this same predicate and registers no generated symbol for such a variant, so
// the reserved-word refusal is not restated once per target as a collision.
//
// A name that merely COLLIDES with a generated one — `none`, `NONE`, `max` —
// is not in this set: nothing else explains those, so their per-target
// collision diagnostics are the whole answer and stay live.
func reservedEnumVariant(text string) bool {
	switch text {
	case "None", "Max":
		return true
	}
	return false
}

// resolveFlagsDefault resolves a FLAGS default, `= { Jump, Crouch }` (SPEC
// §4.2): every name is a variant of the field's own flags declaration, none
// repeats, and the fresh value is the mask those bits spell, held in DefInt
// exactly as an integer default is.
func (c *checker) resolveFlagsDefault(f *ast.Field, out *ir.Field, fl *ir.Flags, lit *ast.SetLit) {
	mask := new(big.Int)
	seen := map[string]bool{}
	for _, n := range lit.Names {
		bit := -1
		for i, v := range fl.Variants {
			if v == n.Text {
				bit = i
				break
			}
		}
		if bit < 0 {
			c.errf(n.Pos, "field %s: %s is not a variant of flags %s (SPEC §4.2)", f.Name, n.Text, fl.Name)
			return
		}
		if seen[n.Text] {
			c.errf(n.Pos, "field %s: %s repeats in the default — a mask holds a bit once (SPEC §4.2)", f.Name, n.Text)
			return
		}
		seen[n.Text] = true
		mask.SetBit(mask, bit, 1)
	}
	out.HasDefault = true
	out.DefInt = mask
}

// variantQualification resolves one variant's or arm's qualification section
// (SPEC §4.2, docs/SPEC-TABLES.md §5) through the shared routine: the
// valueless entries are the item's TAGS, in declared order, and takes names
// the valued keys this item kind reads. `was = "OldName"` is the item's
// rename, held to the field rule (a quoted string, not empty, not its own
// name). A FLAGS variant reads none, and its bit-positional refusal is drawn
// here by name. It returns the alias, "" when none is declared, and the tags.
func (c *checker) variantQualification(what, decl string, v ast.Name, takes map[string]bool) (string, []string) {
	where := fmt.Sprintf("%s %s: variant %s", what, decl, v.Text)
	tags, valued := c.qualification(where, "a variant", v.Attrs, takes, "was")
	was := ""
	for _, a := range valued {
		if a.Key != "was" {
			continue
		}
		if !takes["was"] {
			// a mask is POSITIONAL (docs/SPEC-TABLES.md §5): a flags
			// variant's identity is its bit, no name rides, and a rename in
			// place is the baseline's to judge (§18.2)
			c.errf(a.Pos, "%s %s: variant %s takes no was. A mask is positional, a variant's identity is its bit and no name rides the wire, so a rename keeps every stored bit. The baseline judges a rename in place (docs/SPEC-TABLES.md §5, §18.2)", what, decl, v.Text)
			continue
		}
		lit, ok := a.Value.(*ast.StringLit)
		switch {
		case !ok:
			c.errf(a.Pos, `was takes the variant's old name as a quoted string, e.g. was = "Argent" (docs/SPEC-TABLES.md §5)`)
		case lit.Value == "":
			c.errf(a.Pos, "was = \"\" names nothing — was records the variant's old name after a rename (docs/SPEC-TABLES.md §5)")
		case lit.Value == v.Text:
			c.errf(a.Pos, "%s: was = %q names the variant's own current name. was records the OLD name after a rename. Drop the attribute until one happens (docs/SPEC-TABLES.md §5)", where, lit.Value)
		default:
			was = lit.Value
		}
	}
	return was, tags
}

// describeVariant names a variant or an arm for the id-collision diagnostic,
// showing the was alias when that is where the colliding id comes from.
func describeVariant(name, was string) string {
	if was != "" {
		return fmt.Sprintf("%s (was %q)", name, was)
	}
	return name
}

// checkWasInClosure is §5's closure rule for a `type`'s fields: a field of a
// type no table reaches has no table-wire id, so its `was` preserves nothing
// and is refused naming the type. A type a table reaches by value has
// table-wire field ids, and the alias is what its stored bodies ride under.
func (c *checker) checkWasInClosure() {
	for _, name := range sortedKeys(c.structs) {
		if c.tableClosure[name] {
			continue
		}
		st := c.structs[name]
		pos := ast.Pos{}
		if d, ok := c.astDecls[name]; ok {
			pos = d.DeclPos()
		}
		for _, f := range st.Fields {
			if f.WasName != "" {
				c.errf(pos, "type %s: field %s carries was = %q, but no table reaches %s — was is a table-wire concept, and a field of a type outside a table closure has no wire id for it to keep; the packet wire is positional, so a rename there orphans nothing (docs/SPEC-TABLES.md §5)",
					name, f.Name, f.WasName, name)
			}
		}
	}
}
