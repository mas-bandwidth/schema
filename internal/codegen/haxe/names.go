package haxe

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// haxeKeywords are Haxe 4's reserved words: none may be a package component,
// an enum variant or a union arm (a member name is PascalCase and cannot meet
// one).
var haxeKeywords = map[string]bool{}

func init() {
	for _, k := range strings.Fields(`abstract break case cast catch class continue default do dynamic else enum
		extends extern false final for function if implements import in inline interface macro new null
		operator overload override package private public return static super switch this throw true try
		typedef untyped using var while`) {
		haxeKeywords[k] = true
	}
}

// reservedPackages are the top-level packages a unit's package must not take:
// the runtime's, and the Haxe standard library's and its targets', which a
// generated module would otherwise shadow on the class path.
var reservedPackages = map[string]bool{
	RuntimePackage: true, "haxe": true, "sys": true, "js": true, "cpp": true, "hl": true, "eval": true,
	"neko": true, "php": true, "python": true, "lua": true, "java": true, "jvm": true, "cs": true, "flash": true,
}

var (
	packagePart = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	typeName    = regexp.MustCompile(`^[A-Z][A-Za-z0-9_]*$`)
	valueName   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// refuseNames refuses, by name, a unit whose names Haxe cannot spell as this
// surface spells them (docs/PORT-HAXE.md, NAMES): a package component must be
// a lower-case identifier (Haxe packages are directories, and a capitalised
// path is a type); a module (the file base) and every declaration a type, so
// upper-case first; an enum variant or union arm no keyword, and neither
// None nor Max, which the surface declares itself. It refuses rather than
// respells: a respelled name is one the other targets do not share.
func refuseNames(u *ir.Unit) error {
	parts := strings.Split(u.Package, ".")
	for _, p := range parts {
		if !packagePart.MatchString(p) || haxeKeywords[p] {
			return fmt.Errorf("haxe: package %q: every component must be a lower-case Haxe identifier and no keyword (a Haxe package is a directory path)", u.Package)
		}
	}
	if reservedPackages[parts[0]] {
		return fmt.Errorf("haxe: package %q would shadow the Haxe package %s on the class path; rename the package", u.Package, parts[0])
	}
	for _, f := range u.Files {
		if !typeName.MatchString(f.Base) {
			return fmt.Errorf("haxe: %s.schema: a Haxe module name starts with an upper-case letter; rename the file", f.Base)
		}
		for _, d := range f.Decls {
			var name string
			var values []string
			switch d := d.(type) {
			case *ir.Const:
				if !valueName.MatchString(d.Name) || haxeKeywords[d.Name] {
					return fmt.Errorf("haxe: const %s is not a Haxe identifier or is a keyword; rename it", d.Name)
				}
				continue
			case *ir.Enum:
				name, values = d.Name, d.Variants
			case *ir.Flags:
				name, values = d.Name, d.Variants
			case *ir.Struct:
				name = d.Name
			case *ir.Union:
				name = d.Name
				for _, v := range d.Variants {
					values = append(values, ir.GoExportName(v.Name))
				}
			}
			if !typeName.MatchString(name) {
				return fmt.Errorf("haxe: %s: a Haxe type name starts with an upper-case letter; rename the declaration", name)
			}
			for _, v := range values {
				if !valueName.MatchString(v) || haxeKeywords[v] || v == "None" || v == "Max" || v == "WireBits" {
					return fmt.Errorf("haxe: %s.%s: the name is a Haxe keyword or one the surface declares itself (None, Max, WireBits); rename it", name, v)
				}
			}
		}
	}
	return nil
}
