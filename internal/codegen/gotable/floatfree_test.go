package gotable

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"go/scanner"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/slowtest"
)

// Tokenization covers leading-dot decimals, decimal exponents and hex floats;
// names cover library conversions as well as built-in types. Comments and
// descriptor string values are data, not floating-point operations.
func floatTokens(source []byte) []string {
	set := token.NewFileSet()
	file := set.AddFile("generated.go", -1, len(source))
	var scan scanner.Scanner
	scan.Init(file, source, nil, 0)
	var found []string
	for {
		_, kind, lit := scan.Scan()
		if kind == token.EOF {
			break
		}
		if kind == token.FLOAT || kind == token.IMAG {
			found = append(found, lit)
		}
		if kind == token.IDENT {
			switch lit {
			case "float", "float32", "float64", "Float", "ParseFloat", "AppendFloat", "FormatFloat",
				"Float32frombits", "Float64frombits", "Float32bits", "Float64bits", "SetFloat64",
				"atof", "strtof", "strtod", "Inf", "NaN", "IsNaN", "IsInf", "Ceil", "Floor",
				"complex", "complex64", "complex128", "real", "imag":
				found = append(found, lit)
			}
		}
	}
	return found
}

func TestFloatTokenScanNegativeControls(t *testing.T) {
	for _, src := range []string{
		".5", "1.f", "0x1.fp2", "1e4", "float32", "float64", "strconv.ParseFloat(x,64)", "atof(x)",
		"math.Inf(1)", "math.NaN()", "math.IsNaN(x)", "math.IsInf(x,0)", "math.Ceil(x)", "math.Floor(x)",
		"complex(1,2)", "complex64", "complex128", "real(x)", "imag(x)", "2i",
	} {
		if len(floatTokens([]byte(src))) == 0 {
			t.Errorf("missed %s", src)
		}
	}
	if got := floatTokens([]byte("// float64 = .5 + 2i\nconst s = \"float32 complex math.Ceil\"\nconst i = math.MaxInt32\n")); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestFloatFreeAllForms(t *testing.T) {
	got := map[string]string{}
	for fixture, schema := range []string{
		"package probe\nconst Answer = 42\nfixed table Root { x int64 | min = -9007199254740993, max = 9007199254740993\n y uint64 }",
		"package probe\nfixed table Root { x fixed(48,16) | min = -100, max = 100 }",
		"package probe\nunion Choice { number int32\n other uint64 }\ntable Root { value Choice\n names [..3]string(8) }",
	} {
		u := unitFrom(t, schema)
		s := DefaultSurfaces()
		s.TextForm = true
		for mode, rt := range map[string]Runtime{"standalone": RuntimeStandalone, "shared": RuntimeShared} {
			files, err := GenerateRuntimeSurface(u, nil, s, rt)
			if err != nil {
				t.Fatal(err)
			}
			for name, src := range files {
				sum := sha256.Sum256(src)
				got[mode+"/"+strconv.Itoa(fixture)+"/"+name] = hex.EncodeToString(sum[:])
				if got := floatTokens(src); len(got) != 0 {
					t.Errorf("%s: float operations %v", name, got)
				}
			}
		}
	}
	raw, err := os.ReadFile("testdata/float-free-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]string
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	if len(want) == 0 || len(want) != len(got) {
		t.Fatalf("float-free source file set: got %d want %d", len(got), len(want))
	}
	for name, hash := range want {
		if got[name] != hash {
			t.Errorf("%s source golden changed: got %s want %s", name, got[name], hash)
		}
	}
}

func TestFloatFreeForeignQuantization(t *testing.T) {
	slowtest.Gate(t, "the Go toolchain (compares integer metadata and foreign skips with base arithmetic)")
	// The reference is the unmodified binary32 metadata arithmetic from the
	// base runtime. Both algorithms are compiled into one isolated test package.
	compileDeclaredFormUnit(t, "package probe\nfixed table Root { x int32 }", `package probe

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"testing"
)

func baseCount(a, b, c uint32) (uint32, bool) {
	lo, hi, res := math.Float32frombits(a), math.Float32frombits(b), math.Float32frombits(c)
	if !(lo < hi) || !(res > 0) {
		return 0, false
	}
	delta := float32(hi - lo)
	values := float32(delta / res)
	if delta-delta != 0 || values-values != 0 {
		return 0, false
	}
	if !(values >= 1) {
		values = 1
	} else if values > 4294967040.0 {
		values = 4294967040.0
	}
	return uint32(math.Ceil(float64(values))), true
}
func TestForeign(t *testing.T) {
	compare := func(a, b, c uint32) {
		got, ok := tableMessageQuantizedCount(a, b, c)
		want, accept := baseCount(a, b, c)
		if ok != accept || ok && got != want {
			t.Fatalf("%08x %08x %08x: got %d/%t want %d/%t", a, b, c, got, ok, want, accept)
		}
		var buf [13]byte
		buf[0] = 2
		binary.LittleEndian.PutUint32(buf[1:], a)
		binary.LittleEndian.PutUint32(buf[5:], b)
		binary.LittleEndian.PutUint32(buf[9:], c)
		r := TableReader{Buffer: buf[:]}
		s, readOK := tableMessageShapeRead(&r, 10)
		if readOK != accept || readOK && s.QCount != want {
			t.Fatalf("announcement differs: %08x %08x %08x", a, b, c)
		}
		if readOK {
			for _, index := range []uint64{0, uint64(want), uint64(want) + 1} {
				var bits [8]byte
				w := TableBitWriter{Buffer: bits[:]}
				w.Put(index, s.Bits)
				reader := TableBitReader{Buffer: bits[:]}
				skipped := tableMessageSkip(&reader, nil, 0, TableMessageEntry{Shape: s}, 0, false)
				encoded := index
				if s.Bits < 64 {
					encoded &= (uint64(1) << uint(s.Bits)) - 1
				}
				if skipped != (encoded <= uint64(want)) {
					t.Fatal("quantized skip/refuse changed")
				}
			}
		}
	}
	edge := []uint32{0, 0x80000000, 1, 2, 0x7fffff, 0x800000, 0x800001, 0x3f000000, 0x3f7fffff, 0x3f800000, 0x3f800001, 0x40000000, 0x4f7ffffe, 0x4f7fffff, 0x4f800000, 0x7f7fffff, 0x7f800000, 0x7fc00000, 0xbf800000, 0xff7fffff, 0xff800000}
	for _, a := range edge {
		for _, b := range edge {
			for _, c := range edge {
				compare(a, b, c)
			}
		}
	}
	rng := rand.New(rand.NewPCG(0x691283, 0x13579))
	for range 200000 {
		compare(rng.Uint32(), rng.Uint32(), rng.Uint32())
	}
	for _, raw := range []uint64{0, 0x8000000000000000, 0x7fefffffffffffff, 0x7ff0000000000000, 0x7ff8000000000000, 0xfff0000000000000} {
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], raw)
		r := TableBitReader{Buffer: b[:]}
		ok := tableMessageSkip(&r, nil, 0, TableMessageEntry{Shape: TableMessageShape{Kind: 11}}, 0, false)
		v := math.Float64frombits(raw)
		if ok != (!math.IsNaN(v) && !math.IsInf(v, 0)) {
			t.Fatal("binary64 skip differs")
		}
	}
	for _, raw := range []uint64{0, 0x80000000, 0x7f7fffff, 0x7f800000, 0x7fc00000, 0xff800000} {
		var b [8]byte
		binary.LittleEndian.PutUint32(b[:], uint32(raw))
		r := TableBitReader{Buffer: b[:]}
		ok := tableMessageSkip(&r, nil, 0, TableMessageEntry{Shape: TableMessageShape{Kind: 10}}, 0, false)
		v := math.Float32frombits(uint32(raw))
		if ok != (!math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)) {
			t.Fatal("binary32 skip differs")
		}
	}
}
`)
}

// Keep the zero-token fixture itself honest: a float field is a positive
// control and must retain the generic float reader and its descriptor columns.
func TestFloatUnitRetainsRuntime(t *testing.T) {
	out := generate(t, "package probe\nfixed table Root { x float32 }")
	joined := joinedSource(out)
	if len(floatTokens([]byte(joined))) == 0 || !strings.Contains(joined, "tableJSONWriteFloat") || !strings.Contains(joined, "RangeMin") {
		t.Fatal("float unit lost its float runtime")
	}
}

// A float elsewhere in the unit must never switch integer bounds to
// binary64, where 2^53+1 rounds down and 2^53+3 rounds up.
func TestTextIntegerRangeColumns(t *testing.T) {
	for _, floats := range []bool{false, true} {
		src := tableTextFormSourceForFloat(floats)
		for _, column := range []string{"RangeIntMin", "RangeIntMax", "RangeUintMin", "RangeUintMax"} {
			if !strings.Contains(src, "f."+column) {
				t.Errorf("float profile %t missing exact column %s", floats, column)
			}
		}
		if strings.Contains(src, "SetFloat64(f.Range") {
			t.Errorf("float profile %t converts integer bounds through binary64", floats)
		}
	}
}

func TestFloatFreeTextIntegerBounds(t *testing.T) {
	slowtest.Gate(t, "the Go toolchain (compiles generated text-form code)")
	for _, tc := range []struct{ name, extra string }{
		{"integers", ""},
		{"mixed", "z float64"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runTextFormUnit(t, `package probe
fixed table Root {
 x int64 | min = -9007199254740993, max = 9007199254740993
 y uint64 | min = 0, max = 9007199254740993
 upper uint64 | min = 0, max = 9007199254740995
 `+tc.extra+`
}
`, map[string]string{"bounds_test.go": `package probe

import "testing"

func TestBounds(t *testing.T) {
	for _, v := range []struct {
		text string
		valid bool
	}{
		{"(:x -9007199254740993 :y 9007199254740993)", true},
		{"(:x 9007199254740993)", true},
		{"(:upper 9007199254740995)", true},
		{"(:x -9007199254740994)", false},
		{"(:x 9007199254740994)", false},
		{"(:y 9007199254740994)", false},
		{"(:upper 9007199254740996)", false},
	} {
		_, _, err := RootLoadTextForm([]byte(v.text), TableTextFormDefaultLimits())
		if (err == nil) != v.valid {
			t.Errorf("%s: valid=%t, err=%v", v.text, v.valid, err)
		}
	}
}
`})
		})
	}
}
