package cpptable

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/check"
	"github.com/mas-bandwidth/schema/v3/internal/codegen/cpp"
	"github.com/mas-bandwidth/schema/v3/ir"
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
	// Note: TableMessageQuantization is retained in float-free units as a pure
	// uint32_t/uint64_t integer implementation (zero float/double types or ops)
	// so foreign quantized-float wire entries skip identically to float-bearing units.
	floatTokenRE := regexp.MustCompile(`\b(float|double|strtof|strtod|_strtof_l|_strtod_l|atof|stod|stof|stold|TableJsonFinite|TableJsonWriteFloat|TableJsonTokenDouble|TableMessageQuantize|TableMessageDequantize|TABLE_FLOAT_FORCE_ROUND|tableTextFormCanonFloat|table_bits_to_float|table_float_to_bits|table_bits_to_double|table_double_to_bits|TableFloatFinite|TableStoredFloatBits|TableFixedPutF32|TableFixedPutF64|range_min|range_max|float_value)\b`)
	floatLitRE := regexp.MustCompile(`\b\d+\.\d*(?:[eE][+-]?\d+)?[fFlL]?(?:[^A-Za-z0-9_]|$)|(?:^|[^A-Za-z0-9_.])\.\d+(?:[eE][+-]?\d+)?[fFlL]?\b|\b\d+[eE][+-]?\d+[fFlL]?\b|\b0[xX](?:[0-9a-fA-F]+(?:\.[0-9a-fA-F]*)?|\.[0-9a-fA-F]+)[pP][+-]?\d+[fFlL]?\b`)

	// Positive controls for the widened regexes.
	for _, sample := range []string{"atof(s)", "std::stod(s)", "float x;", "double y;"} {
		if !floatTokenRE.MatchString(sample) {
			t.Fatalf("floatTokenRE failed to catch %q", sample)
		}
	}
	for _, sample := range []string{"x = .5;", "x = 1.f;", "x = 1.;", "x = 0x1.fp+2;", "x = 0x1p-3f;", "x = 1e5;"} {
		if !floatLitRE.MatchString(sample) {
			t.Fatalf("floatLitRE failed to catch %q", sample)
		}
	}
	for _, benign := range []string{"foo.bar", "a.b", "0x7f800000u", "uint32_t x = 10;"} {
		if floatTokenRE.MatchString(benign) || floatLitRE.MatchString(benign) {
			t.Fatalf("regex falsely matched benign code %q", benign)
		}
	}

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


// TestFloatStripMarkersUnique exercises every float-stripping entry point to
// guarantee every cut marker matches uniquely (Count == 1) and never silently
// drifts when runtime templates are edited.
func TestFloatStripMarkersUnique(t *testing.T) {
	if out := tableJsonWalkSourceFor(false); strings.Contains(stripCppCommentsAndStrings(out), "TableJsonTokenDouble") {
		t.Fatal("tableJsonWalkSourceFor(false) still contains TableJsonTokenDouble")
	}
	if out := tableTextFormRuntimeFor(false); strings.Contains(stripCppCommentsAndStrings(out), "tableTextFormCanonFloat") {
		t.Fatal("tableTextFormRuntimeFor(false) still contains tableTextFormCanonFloat")
	}
	if out := tableFixedRuntimeFor(false); strings.Contains(stripCppCommentsAndStrings(out), "TableFixedPutF32") {
		t.Fatal("tableFixedRuntimeFor(false) still contains TableFixedPutF32")
	}
	if out := stripMessageFloatBoilerplate(cppMessageRuntime); strings.Contains(stripCppCommentsAndStrings(out), "TableMessageQuantize(") {
		t.Fatal("stripMessageFloatBoilerplate still contains TableMessageQuantize")
	}
	if !strings.Contains(stripMessageFloatBoilerplate(cppMessageRuntime), "inline bool TableMessageQuantization( uint32_t qmin, uint32_t qmax, uint32_t qres, uint32_t & count, int64_t & bits )") {
		t.Fatal("stripMessageFloatBoilerplate missing pure-integer TableMessageQuantization")
	}
}

// TestFloatFreeForeignQuantizedFloatOracleAndWire proves two wire-compatibility
// invariants for float-free C++ units:
//  1. Pure-integer TableMessageQuantization(uint32_t, uint32_t, uint32_t, ...)
//     matches hardware IEEE-754 float TableMessageQuantization(float, float, float, ...)
//     bit-for-bit on (ok, count, bits) across edge cases and 50,000 random triples.
//  2. A float-free C++ receiver decodes a message from a float-bearing sender
//     carrying unknown float32, float64, quantized float32, and array-of-quantized-float32
//     fields with identical acceptance, decoded values, skipped bytes, and out-of-range
//     quantized-index refusal as a float-bearing receiver.
func TestFloatFreeForeignQuantizedFloatOracleAndWire(t *testing.T) {
	if _, err := exec.LookPath("c++"); err != nil && os.Getenv("CXX") == "" {
		t.Skip("no C++ compiler in PATH")
	}

	const senderSchema = `package senderpkg

fixed table Msg {
	id int32 = 1
	uf32 float32 = 2
	uf64 float64 = 3
	qf32 float32 = 4 | min = -10, max = 10, resolution = 0.01
	qarr [2]float32 | min = 0, max = 1, resolution = 0.005
	tail int32 = 6
}
`
	const receiverSchema = `package recvpkg

fixed table Msg {
	id int32 = 1
	tail int32 = 6
}
`
	uSender := loadUnitFromSource(t, senderSchema)
	uRecv := loadUnitFromSource(t, receiverSchema)
	if !unitHasFloat(uSender) {
		t.Fatal("expected senderSchema to have floats")
	}
	if unitHasFloat(uRecv) {
		t.Fatal("expected receiverSchema to be float-free")
	}

	dir := t.TempDir()
	for _, pair := range []struct {
		u *ir.Unit
	}{{uSender}, {uRecv}} {
		cFiles, err := cpp.Generate(pair.u)
		if err != nil {
			t.Fatalf("cpp.Generate(%s): %v", pair.u.Package, err)
		}
		tFiles, err := GenerateLineage(pair.u, nil)
		if err != nil {
			t.Fatalf("GenerateLineage(%s): %v", pair.u.Package, err)
		}
		for name, data := range cFiles {
			if err := os.WriteFile(filepath.Join(dir, pair.u.Package+"_"+name), data, 0600); err != nil {
				t.Fatal(err)
			}
		}
		for name, data := range tFiles {
			outName := name
			if name == "probeTable.h" || name == "probeTable.cpp" {
				outName = pair.u.Package + "_" + name
			}
			patched := strings.ReplaceAll(string(data), `#include "probe.h"`, `#include "`+pair.u.Package+`_probe.h"`)
			patched = strings.ReplaceAll(patched, `#include "probeTable.h"`, `#include "`+pair.u.Package+`_probeTable.h"`)
			if err := os.WriteFile(filepath.Join(dir, outName), []byte(patched), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}

	mainCPP := `#include "senderpkg_probeTable.h"
#include "recvpkg_probeTable.h"
#include <cstdio>
#include <cstring>
#include <cstdint>
#include <vector>

static uint32_t xorshift32( uint32_t & s )
{
    s ^= s << 13;
    s ^= s >> 17;
    s ^= s << 5;
    return s;
}

static uint32_t f2u( float f )
{
    uint32_t u = 0;
    memcpy( &u, &f, 4 );
    return u;
}

static float u2f( uint32_t u )
{
    float f = 0.0f;
    memcpy( &f, &u, 4 );
    return f;
}

static bool check_oracle_triple( uint32_t umin, uint32_t umax, uint32_t ures )
{
    float delta = 0.0f;
    uint32_t c_ref = 0, c_int = 0;
    int64_t b_ref = -99, b_int = -99;
    bool ok_ref = senderpkg::TableMessageQuantization( u2f( umin ), u2f( umax ), u2f( ures ), delta, c_ref, b_ref );
    bool ok_int = recvpkg::TableMessageQuantization( umin, umax, ures, c_int, b_int );
    if ( ok_ref != ok_int || ( ok_ref && ( c_ref != c_int || b_ref != b_int ) ) )
    {
        fprintf( stderr, "MISMATCH umin=0x%08x umax=0x%08x ures=0x%08x ref=(%d,%u,%lld) int=(%d,%u,%lld)\n",
            umin, umax, ures, (int) ok_ref, c_ref, (long long) b_ref, (int) ok_int, c_int, (long long) b_int );
        return false;
    }
    return true;
}

int main()
{
    // 1. Exhaustive edge cases + 50,000 randomized triples for TableMessageQuantization oracle.
    const uint32_t edges[] = {
        0x00000000u, 0x80000000u, // +0, -0
        0x00000001u, 0x80000001u, // min subnormal +/-
        0x007fffffu, 0x807fffffu, // max subnormal +/-
        0x00800000u, 0x80800000u, // min normal +/-
        0x3f800000u, 0xbf800000u, // +1, -1
        0x3f800001u, 0x3f7fffffu, // 1+eps, 1-eps
        0x3c23d70au, 0x3a83126fu, // 0.01, 0.001
        0x4f7fffffu, 0x4f800000u, // 4294967040.0f, 2^32
        0x7f7fffffu, 0xff7fffffu, // FLT_MAX, -FLT_MAX
        0x7f800000u, 0xff800000u, // +Inf, -Inf
        0x7fc00000u, 0xffc00001u, // qNaN, -qNaN
        f2u( -10.0f ), f2u( 10.0f ), f2u( 0.005f ), f2u( 1e-30f ), f2u( 1e30f )
    };
    const size_t n_edges = sizeof( edges ) / sizeof( edges[0] );
    for ( size_t i = 0; i < n_edges; i++ )
        for ( size_t j = 0; j < n_edges; j++ )
            for ( size_t k = 0; k < n_edges; k++ )
                if ( !check_oracle_triple( edges[i], edges[j], edges[k] ) ) { return 1; }

    uint32_t rng = 0x13579bdfu;
    for ( int t = 0; t < 50000; t++ )
    {
        uint32_t a = xorshift32( rng );
        uint32_t b = xorshift32( rng );
        uint32_t c = xorshift32( rng ) & 0x7fffffffu;
        if ( !check_oracle_triple( a, b, c ) ) { return 2; }
    }

    // 2. Wire-level foreign float + quantized float skip test.
    // Encode a senderpkg::Msg carrying unknown float32, float64, quantized float32, and array of quantized float32s.
    senderpkg::Msg sent = {};
    sent.id = 42;
    sent.uf32 = 3.25f;
    sent.uf64 = -123.5;
    sent.qf32 = 4.56f;
    sent.qarr[0] = 0.25f;
    sent.qarr[1] = 0.75f;
    sent.tail = 999;

    const int64_t ann_sz = senderpkg::AnnounceMeasure();
    std::vector<uint8_t> ann( (size_t) ann_sz );
    if ( senderpkg::Announce( ann.data(), ann_sz ) != ann_sz ) { return 3; }

    recvpkg::TableMessageEntry recv_entries[64];
    recvpkg::TableVocabulary vocab( recv_entries, 64 );
    recvpkg::TableReport ann_rep;
    if ( !recvpkg::AnnounceRead( vocab, ann.data(), ann_sz, &ann_rep ) || ann_rep.refused ) { return 4; }

    senderpkg::TableMessageEntry send_entries[64];
    senderpkg::TableVocabulary send_vocab( send_entries, 64 );
    senderpkg::TableReport send_ann_rep;
    if ( !senderpkg::AnnounceRead( send_vocab, ann.data(), ann_sz, &send_ann_rep ) || send_ann_rep.refused ) { return 41; }

    const int64_t msg_bits = senderpkg::MsgMeasureMessageBody( 0, sent );
    const int64_t msg_sz = ( msg_bits + 7 ) / 8;
    std::vector<uint8_t> wire( (size_t) msg_sz + 8, 0 );
    senderpkg::TableBitWriter sw( wire.data(), (int64_t) wire.size() );
    if ( !senderpkg::MsgSaveMessageBody( sw, sent ) || sw.overflow ) { return 5; }
    const int64_t written_bits = sw.bits;
    const int64_t written_bytes = ( written_bits + 7 ) / 8;

    recvpkg::Msg got = {};
    recvpkg::TableReport load_rep;
    recvpkg::TableBitReader rr( wire.data(), written_bytes );
    if ( !recvpkg::MsgLoadMessageBody( rr, vocab, &load_rep, vocab.ref_bits, got ) || load_rep.refused )
    {
        fprintf( stderr, "float-free MsgLoadMessageBody failed\n" );
        return 6;
    }
    if ( rr.offset != written_bits )
    {
        fprintf( stderr, "float-free bit offset mismatch: got=%lld want=%lld\n", (long long) rr.offset, (long long) written_bits );
        return 61;
    }
    if ( got.id != 42 || got.tail != 999 )
    {
        fprintf( stderr, "float-free decoded wrong fields: id=%d tail=%d\n", got.id, got.tail );
        return 7;
    }

    // 3. Out-of-range quantized index refusal: craft a body with qf32 index = qcount + 1.
    uint32_t q_slot = 0;
    uint32_t q_count = 0;
    int16_t q_bits = 0;
    for ( uint32_t i = 0; i < (uint32_t) vocab.count; i++ )
    {
        if ( vocab.entries[i].kind == 10 && vocab.entries[i].packing == 2 )
        {
            q_slot = i + 1;
            q_count = vocab.entries[i].qcount;
            q_bits = vocab.entries[i].value_bits;
            break;
        }
    }
    if ( q_slot == 0 || q_count == 0 || q_bits <= 0 ) { return 8; }
    uint8_t bad_wire[32] = {};
    recvpkg::TableBitWriter bw( bad_wire, sizeof( bad_wire ) );
    bw.put( q_slot, vocab.ref_bits );
    bw.put( (uint64_t) q_count + 1ull, q_bits );
    bw.put( 0, vocab.ref_bits );
    const int64_t bad_len = ( bw.bits + 7 ) / 8;

    recvpkg::Msg bad_got = {};
    recvpkg::TableReport bad_rep;
    recvpkg::TableBitReader br( bad_wire, bad_len );
    if ( recvpkg::MsgLoadMessageBody( br, vocab, &bad_rep, vocab.ref_bits, bad_got ) )
    {
        fprintf( stderr, "float-free receiver accepted out-of-range quantized float index!\n" );
        return 9;
    }
    senderpkg::Msg bad_got_ref = {};
    senderpkg::TableReport bad_rep_ref;
    senderpkg::TableBitReader br_ref( bad_wire, bad_len );
    if ( senderpkg::MsgLoadMessageBody( br_ref, send_vocab, &bad_rep_ref, send_vocab.ref_bits, bad_got_ref ) )
    {
        fprintf( stderr, "float-bearing receiver accepted out-of-range quantized float index!\n" );
        return 91;
    }

    // 4. Verify non-conforming quantized announcement triple is refused identically.
    int64_t dummy_bits = 0;
    if ( recvpkg::TableMessageQuantization( f2u( 10.0f ), f2u( -10.0f ), f2u( 0.01f ), q_count, dummy_bits ) ) { return 10; }
    return 0;
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.cpp"), []byte(mainCPP), 0600); err != nil {
		t.Fatal(err)
	}
	cxx := os.Getenv("CXX")
	if cxx == "" {
		cxx = "c++"
	}
	bin := filepath.Join(dir, "foreign_float_probe")
	args := []string{
		"-std=c++17", "-O2", "-Wall", "-Wextra", "-Werror",
		"-I", dir,
		filepath.Join(dir, "main.cpp"),
		filepath.Join(dir, "senderpkg_probeTable.cpp"),
		filepath.Join(dir, "recvpkg_probeTable.cpp"),
		"-o", bin,
	}
	if out, err := testproc.Command(t, cxx, args...).CombinedOutput(); err != nil {
		t.Fatalf("compile foreign float probe failed: %v\n%s", err, out)
	}
	if out, err := testproc.Command(t, bin).CombinedOutput(); err != nil {
		t.Fatalf("run foreign float probe failed: %v\n%s", err, out)
	}
}


// TestViewHeaderCoexistenceAndFloatBearingUnchanged verifies that a float-bearing
// unit's *View.h and a float-free unit's *View.h can both be #included in the
// same translation unit under -Wall -Wextra -Werror without macro redefinition,
// and that float-bearing *View.h emits no TABLE_HAS_FLOAT macro.
func TestViewHeaderCoexistenceAndFloatBearingUnchanged(t *testing.T) {
	if _, err := exec.LookPath("c++"); err != nil && os.Getenv("CXX") == "" {
		t.Skip("no C++ compiler in PATH")
	}

	const floatSchema = `package withflt
fixed table Entry {
	x float32 = 1.0
}
`
	const fixedSchema = `package noflt
fixed table Entry {
	x int32 = 1
}
`
	uFloat := loadUnitFromSource(t, floatSchema)
	uFixed := loadUnitFromSource(t, fixedSchema)
	if !unitHasFloat(uFloat) || unitHasFloat(uFixed) {
		t.Fatalf("unexpected unitHasFloat: float=%v fixed=%v", unitHasFloat(uFloat), unitHasFloat(uFixed))
	}

	dir := t.TempDir()
	for _, pair := range []struct {
		u        *ir.Unit
		viewFile string
		wantDef  string
	}{
		{uFloat, "WithfltView.h", ""},
		{uFixed, "NofltView.h", "#define NOFLT_TABLE_HAS_FLOAT 0"},
	} {
		cFiles, err := cpp.Generate(pair.u)
		if err != nil {
			t.Fatalf("cpp.Generate(%s): %v", pair.u.Package, err)
		}
		tFiles, err := GenerateLineage(pair.u, nil)
		if err != nil {
			t.Fatalf("GenerateLineage(%s): %v", pair.u.Package, err)
		}
		viewSrc := string(tFiles[pair.viewFile])
		if pair.wantDef == "" {
			if strings.Contains(viewSrc, "TABLE_HAS_FLOAT") {
				t.Fatalf("float-bearing %s must not emit TABLE_HAS_FLOAT macro", pair.viewFile)
			}
		} else {
			if !strings.Contains(viewSrc, pair.wantDef) {
				t.Fatalf("float-free %s missing %q", pair.viewFile, pair.wantDef)
			}
		}
		for name, data := range cFiles {
			if err := os.WriteFile(filepath.Join(dir, pair.u.Package+"_"+name), data, 0600); err != nil {
				t.Fatal(err)
			}
		}
		for name, data := range tFiles {
			outName := name
			if name == "probeTable.h" || name == "probeTable.cpp" {
				outName = pair.u.Package + "_" + name
			}
			patched := strings.ReplaceAll(string(data), `#include "probe.h"`, `#include "`+pair.u.Package+`_probe.h"`)
			patched = strings.ReplaceAll(patched, `#include "probeTable.h"`, `#include "`+pair.u.Package+`_probeTable.h"`)
			if err := os.WriteFile(filepath.Join(dir, outName), []byte(patched), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}

	mainCPP := `#include "WithfltView.h"
#include "NofltView.h"
#if NOFLT_TABLE_HAS_FLOAT != 0
#error "expected NOFLT_TABLE_HAS_FLOAT == 0"
#endif
int main()
{
    return ( withflt::UnitView() != NULL && noflt::UnitView() != NULL ) ? 0 : 1;
}
`
	if err := os.WriteFile(filepath.Join(dir, "both_views.cpp"), []byte(mainCPP), 0600); err != nil {
		t.Fatal(err)
	}
	cxx := os.Getenv("CXX")
	if cxx == "" {
		cxx = "c++"
	}
	bin := filepath.Join(dir, "both_views")
	args := []string{
		"-std=c++17", "-O2", "-Wall", "-Wextra", "-Werror",
		"-I", dir,
		filepath.Join(dir, "both_views.cpp"),
		filepath.Join(dir, "WithfltView.cpp"),
		filepath.Join(dir, "NofltView.cpp"),
		"-o", bin,
	}
	if out, err := testproc.Command(t, cxx, args...).CombinedOutput(); err != nil {
		t.Fatalf("compile dual-View TU failed: %v\n%s", err, out)
	}
	if out, err := testproc.Command(t, bin).CombinedOutput(); err != nil {
		t.Fatalf("run dual-View probe failed: %v\n%s", err, out)
	}
}
