package cpptable

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/check"
	"github.com/mas-bandwidth/schema/v3/internal/codegen/cpp"
	"github.com/mas-bandwidth/schema/v3/internal/parser"
	"github.com/mas-bandwidth/schema/v3/internal/slowtest"
	"github.com/mas-bandwidth/schema/v3/internal/testproc"
)

// TestFloatFreeFixedSchemaEmitsZeroFloatBoilerplate verifies that a schema unit
// with fixed-point, integer, enum, string, and constant declarations — and zero
// float32/float64 fields or float constants — automatically omits all float
// runtime boilerplate across every generated C++ file (*Table.h, *Table.cpp,
// *View.h, *View.cpp, and *.h), compiles cleanly with -Wall -Wextra -Werror,
// and round-trips binary, message, JSON, and hand-editable text forms.
func TestFloatFreeFixedSchemaEmitsZeroFloatBoilerplate(t *testing.T) {
	const floatFreeSchema = `package zerofloat

const SCALE = 65536

enum Mode {
	Idle
	Active
}

fixed table Config {
	mode Mode = Active
	tick int32 = 60 | min = 1, max = 240
	speed fixed(48, 16) = 1.5 | min = -100, max = 100
	gain ufixed(16, 16) = 0.25 | min = 0, max = 4
	label string(32) = "sim"
	enabled bool = true
}
`
	u := loadUnitFromSource(t, floatFreeSchema)
	if unitHasFloat(u) {
		t.Fatal("unitHasFloat returned true for float-free fixed-point schema")
	}

	tableFiles, err := GenerateLineage(u, nil)
	if err != nil {
		t.Fatalf("cpptable.GenerateLineage: %v", err)
	}
	cppFiles, err := cpp.Generate(u)
	if err != nil {
		t.Fatalf("cpp.Generate: %v", err)
	}

	allFiles := map[string][]byte{}
	for name, data := range cppFiles {
		allFiles[name] = data
	}
	for name, data := range tableFiles {
		allFiles[name] = data
	}

	// Forbidden float tokens outside comments and string literals.
	floatTokenRE := regexp.MustCompile(`\b(float|double|strtof|strtod|_strtof_l|_strtod_l|TableJsonFinite|TableJsonWriteFloat|TableJsonTokenDouble|TableMessageQuantization|TableMessageQuantize|TableMessageDequantize|TABLE_FLOAT_FORCE_ROUND|tableTextFormCanonFloat|table_bits_to_float|table_float_to_bits|table_bits_to_double|table_double_to_bits|TableFloatFinite|TableStoredFloatBits|TableFixedPutF32|TableFixedPutF64|range_min|range_max|float_value)\b`)
	floatLitRE := regexp.MustCompile(`\b\d+\.\d+[fFlL]?\b|\b\d+[eE][+-]?\d+[fFlL]?\b`)

	names := make([]string, 0, len(allFiles))
	for name := range allFiles {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) == 0 {
		t.Fatal("no files generated")
	}

	for _, name := range names {
		code := stripCppCommentsAndStrings(string(allFiles[name]))
		if m := floatTokenRE.FindString(code); m != "" {
			t.Errorf("%s contains forbidden float token %q", name, m)
		}
		if m := floatLitRE.FindString(code); m != "" {
			t.Errorf("%s contains forbidden float literal %q", name, m)
		}
	}

	// Positive control 1: adding a single float32 field restores float boilerplate.
	const withFloatSchema = floatFreeSchema + `
fixed table WithFloat {
	ratio float32 = 0.5 | min = 0, max = 1, resolution = 0.01
}
`
	uFloat := loadUnitFromSource(t, withFloatSchema)
	if !unitHasFloat(uFloat) {
		t.Fatal("unitHasFloat returned false for schema with float32 field")
	}
	floatFiles, err := GenerateLineage(uFloat, nil)
	if err != nil {
		t.Fatalf("GenerateLineage(withFloat): %v", err)
	}
	joinedFloat := ""
	for _, data := range floatFiles {
		joinedFloat += string(data)
	}
	for _, want := range []string{"double range_min;", "TableMessageQuantize", "TableJsonFinite", "double float_value;"} {
		if !strings.Contains(joinedFloat, want) {
			t.Errorf("positive control missing %q", want)
		}
	}

	// Positive control 2: float field in an imported file makes the whole unit anyFloat=true.
	fMain, perrs := parser.Parse("Primary.schema", []byte("package mix\nfixed table Root { speed fixed(48, 16) = 1 | min = -10, max = 10 }\n"))
	if len(perrs) > 0 {
		t.Fatalf("parse Main: %v", perrs)
	}
	fSub, perrs := parser.Parse("Sub.schema", []byte("package mix\nfixed table Sub { weight float64 = 1.0 }\n"))
	if len(perrs) > 0 {
		t.Fatalf("parse Sub: %v", perrs)
	}
	uImp, cerrs := check.Unit([]check.SourceFile{
		{Path: "Primary.schema", Name: "Primary.schema", Base: "Primary", AST: fMain},
		{Path: "Sub.schema", Name: "Sub.schema", Base: "Sub", AST: fSub},
	})
	if len(cerrs) > 0 {
		t.Fatalf("check imported unit: %v", cerrs)
	}
	if !unitHasFloat(uImp) {
		t.Fatal("unitHasFloat returned false when imported file has float64 field")
	}

	// Compile & run generated float-free C++ (fixed, message, JSON, text form, view).
	slowtest.Gate(t, "the C++ compiler (c++)")
	dir := t.TempDir()
	for name, data := range allFiles {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	serializeStub := "#pragma once\nnamespace serialize {\nusing int128_t = __int128;\nusing uint128_t = unsigned __int128;\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "serialize.h"), []byte(serializeStub), 0o600); err != nil {
		t.Fatalf("write serialize.h: %v", err)
	}
	mainCpp := `#include <stdio.h>
#include <string.h>
#include <string>
#include "probeTable.h"
#include "ZerofloatView.h"

int main() {
    using namespace zerofloat;

    Config a;
    ConfigReset( a );
    a.mode = Mode::Idle;
    a.tick = 120;
    a.speed = (int64_t) ( -12LL * 65536LL + 32768LL ); // -11.5
    a.gain = (uint32_t) ( 2u * 65536u + 16384u );      // 2.25
    strcpy( a.label, "fixed_only" );
    a.label_length = 10;
    a.enabled = false;

    // 1. Variable/fixed binary round-trip
    uint8_t wire[1024];
    int32_t wlen = ConfigSave( a, wire, (int32_t) sizeof( wire ) );
    if ( wlen <= 0 ) { fprintf( stderr, "ConfigSave failed: %d\n", wlen ); return 1; }
    Config b;
    TableReport rep;
    if ( !ConfigLoad( b, wire, wlen, &rep ) || rep.refused ) {
        fprintf( stderr, "ConfigLoad failed\n" );
        return 2;
    }
    if ( b.tick != a.tick || b.speed != a.speed || b.gain != a.gain || b.enabled != a.enabled ) {
        fprintf( stderr, "binary mismatch\n" );
        return 3;
    }

    // 2. JSON round-trip
    char jbuf[1024];
    int32_t jlen = ConfigToJson( a, jbuf, (int32_t) sizeof( jbuf ) );
    if ( jlen <= 0 ) { fprintf( stderr, "ConfigToJson failed: %d\n", jlen ); return 4; }
    Config c;
    TableReport jrep;
    if ( !ConfigFromJson( c, jbuf, jlen, &jrep ) || jrep.refused ) {
        fprintf( stderr, "ConfigFromJson failed\n" );
        return 5;
    }
    if ( c.tick != a.tick || c.speed != a.speed || c.gain != a.gain ) {
        fprintf( stderr, "json mismatch\n" );
        return 6;
    }

    // 3. Hand-editable text form: valid fixed-point passes, out-of-range fails with text_bound, non-exact fails with text_kind_mismatch
    const char * ok_text = "(:mode \"Idle\" :tick 90 :speed 1.5 :gain 0.5 :label \"ok\" :enabled true)";
    Config d;
    const char * refusal = NULL;
    if ( !ConfigLoadTextForm( ok_text, (int64_t) strlen( ok_text ), d, &refusal ) ) {
        fprintf( stderr, "ConfigLoadTextForm valid failed: %s\n", refusal ? refusal : "null" );
        return 7;
    }
    if ( d.speed != (int64_t) ( 65536LL + 32768LL ) || d.gain != 32768u ) {
        fprintf( stderr, "ConfigLoadTextForm value mismatch\n" );
        return 8;
    }

    const char * oob_text = "(:speed 101)";
    Config e;
    refusal = NULL;
    if ( ConfigLoadTextForm( oob_text, (int64_t) strlen( oob_text ), e, &refusal ) || refusal == NULL || strcmp( refusal, "text_bound" ) != 0 ) {
        fprintf( stderr, "ConfigLoadTextForm out-of-range expected text_bound, got: %s\n", refusal ? refusal : "ok" );
        return 9;
    }

    const char * inexact_text = "(:speed 0.1)";
    Config f;
    refusal = NULL;
    if ( ConfigLoadTextForm( inexact_text, (int64_t) strlen( inexact_text ), f, &refusal ) || refusal == NULL || strcmp( refusal, "text_kind_mismatch" ) != 0 ) {
        fprintf( stderr, "ConfigLoadTextForm inexact fixed expected text_kind_mismatch, got: %s\n", refusal ? refusal : "ok" );
        return 10;
    }

    // 4. UnitView reflection
    const UnitViewInfo * view = UnitView();
    if ( view == NULL || view->num_constants != 1 || view->constants[0].int_value != 65536 ) {
        fprintf( stderr, "UnitView constant mismatch\n" );
        return 11;
    }
    return 0;
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.cpp"), []byte(mainCpp), 0o600); err != nil {
		t.Fatalf("write main.cpp: %v", err)
	}

	cxx := os.Getenv("CXX")
	if cxx == "" {
		cxx = "c++"
	}
	bin := filepath.Join(dir, "probe")
	args := []string{
		"-std=c++17", "-O2", "-Wall", "-Wextra", "-Werror",
		"-I", dir,
		filepath.Join(dir, "main.cpp"),
		filepath.Join(dir, "probeTable.cpp"),
		filepath.Join(dir, "ZerofloatView.cpp"),
		"-o", bin,
	}
	if out, err := testproc.Command(t, cxx, args...).CombinedOutput(); err != nil {
		t.Fatalf("compile float-free C++ failed: %v\n%s", err, out)
	}
	if out, err := testproc.Command(t, bin).CombinedOutput(); err != nil {
		t.Fatalf("run float-free C++ probe failed: %v\n%s", err, out)
	}
}

// stripCppCommentsAndStrings replaces C/C++ line comments, block comments, and
// string/char literals with spaces so lexical token scans only see real code.
func stripCppCommentsAndStrings(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	for i := 0; i < len(src); {
		if i+1 < len(src) && src[i] == '/' && src[i+1] == '/' {
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		}
		if i+1 < len(src) && src[i] == '/' && src[i+1] == '*' {
			i += 2
			for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			if i+1 < len(src) {
				i += 2
			}
			b.WriteByte(' ')
			continue
		}
		if src[i] == '"' || src[i] == '\'' {
			q := src[i]
			i++
			for i < len(src) && src[i] != q {
				if src[i] == '\\' && i+1 < len(src) {
					i += 2
					continue
				}
				i++
			}
			if i < len(src) {
				i++
			}
			b.WriteByte(' ')
			continue
		}
		b.WriteByte(src[i])
		i++
	}
	return b.String()
}
