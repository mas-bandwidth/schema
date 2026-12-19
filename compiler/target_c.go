// One built-in target, registered from its own init so a target is one file
// and a new one adds a file (docs/CONTRIBUTING.md, "Adding a language").
package compiler

import (
	"fmt"

	cgen "github.com/mas-bandwidth/schema/v3/internal/codegen/c"
	"github.com/mas-bandwidth/schema/v3/internal/codegen/ccommon"
	"github.com/mas-bandwidth/schema/v3/internal/codegen/cqualify"
	"github.com/mas-bandwidth/schema/v3/internal/codegen/ctable"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// cTarget emits C99 (SPEC §6.1).
type cTarget struct{}

func (cTarget) Names() []string { return []string{"c"} }

// Generate is the NO-LINEAGE case: a unit whose lock the caller did not read,
// or that has none. Every fixed table then carries the single entry it can
// always compute — its own (docs/FIXED-FORM-ALGORITHM.md §5.9 #1).
func (t cTarget) Generate(u *ir.Unit, opts Options) (map[string][]byte, error) {
	return t.GenerateLineage(u, opts, nil)
}

// GenerateLineage is the second entry point of §5.9 #1: the driver read the
// unit's lock once (compiler/lineage.go) and hands the lineage down as DATA, so
// ctable opens no file and a build ships a reader for every layout the lock
// records.
func (cTarget) GenerateLineage(u *ir.Unit, opts Options, lineage *FixedLineage) (map[string][]byte, error) {
	// --c-bounds: how a packet write meets an integer outside its declared
	// range. The default is the SPEC §5 assert; `refuse` is the opt-in for a
	// consumer whose proofs need the range held in every build (SPEC §5).
	var cfg cgen.Config
	switch opts["c-bounds"] {
	case "", "assert":
	case "refuse":
		cfg.RefuseBounds = true
	default:
		return nil, fmt.Errorf("c-bounds %q is not a C bounds mode — assert (the default) or refuse", opts["c-bounds"])
	}
	// every declared type is emitted under its marker (cqualify.Escape), so
	// the qualification below can tell the unit's names from the C library's
	// and the emitters' own: a `type uint8_t`, `type memcpy` or `type NULL`
	// respells the user's declaration and never the platform's name
	esc, table := cqualify.Escape(u, func(string) bool { return true })
	files, err := emitC(esc, lineage, cfg)
	if err != nil {
		return nil, table.Err(err)
	}
	// C has no namespace: every name the unit declares takes its package
	// here, once, across both emitters' files (internal/codegen/cqualify)
	return cqualify.QualifyEscaped(files, u.Package, table)
}

// emitC is both emitters' output in the schema's own spellings, before the
// package qualifies it — valid C on its own, and the form the emitter-shape
// tests read, so a test of WHAT is emitted does not also restate HOW the
// namespace spells it.
func emitC(u *ir.Unit, lineage *FixedLineage, cfg cgen.Config) (map[string][]byte, error) {
	if err := refuseUnported(u, "c"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "c"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "c"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "c"); err != nil {
		return nil, err
	}
	files, err := cgen.GenerateWith(u, cfg)
	if err != nil {
		return nil, err
	}
	// units that declare tables ALSO get <Base>Table.h / <Base>Table.c per
	// file — the TABLE-wire codecs (docs/SPEC-TABLES.md); a table-free unit's
	// output is byte-identical to what the packet emitter alone produces
	tables, err := ctable.GenerateLineage(u, cTableLineage(u, lineage))
	if err != nil {
		return nil, err
	}
	for name, data := range tables {
		if prev, dup := files[name]; dup && name == ccommon.RuntimeHeaderName && string(prev) == string(data) {
			continue
		}
		if _, dup := files[name]; dup {
			return nil, fmt.Errorf("generated file %s is claimed twice — a schema file named <X>.schema beside <X minus Table>.schema with tables collides on the Table header; rename one file (docs/SPEC-TABLES.md)", name)
		}
		files[name] = data
	}
	return files, nil
}

// cTableLineage is the lock's lineage in the C backend's own spelling. Nil in,
// nil out: a unit with no lock hands nothing.
func cTableLineage(u *ir.Unit, lineage *FixedLineage) map[string][]ctable.FixedLineageEntry {
	if lineage == nil {
		return nil
	}
	out := map[string][]ctable.FixedLineageEntry{}
	for _, st := range ir.TableFixedRoots(u) {
		// the lock names a table by its declared name; the emitter keys it by
		// the name it emits (cqualify.Escape's marked spelling)
		entries := lineage.Entries(st.DeclaredName())
		if len(entries) == 0 {
			continue
		}
		for _, e := range entries {
			out[st.Name] = append(out[st.Name], ctable.FixedLineageEntry{
				Wire:    e.Wire,
				Layout:  e.Layout,
				Record:  e.Record,
				Retired: e.Retired,
				Reason:  e.Reason,
				Ranges:  ir.TableFixedWriterRanges(e.Writer),
			})
		}
	}
	return out
}

func init() {
	registerBuiltin(cTarget{}, true, true, true, true)
	registerOptionalArrayCarrier("c")
	registerListCarrier("c")
	registerMapCarrier("c")
	registerPacketValueDefaultCarrier("c")
}
