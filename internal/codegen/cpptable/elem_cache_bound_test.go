package cpptable

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/testproc"
)

// The ELEMENT LENGTH CACHE of an array of table elements, in the write loop
// (docs/SPEC-TABLES.md §13.9, the C++ dialect: a generated header compiles
// warning-free under the strict flags a game builds with).
//
// A bounded field whose bound fits the cache has a slot for every element it
// can hold, so the write loop reads the cache and emits no fallback. The
// fallback, `elem_i < N ? elem_cache[elem_i] : ...Measure( value.x[elem_i] )`,
// is dead there, but it indexes the field's N-element storage at N: once
// NDEBUG drops the storage assert, gcc's -Warray-bounds reads it as an access
// one past the end (gcc 15 at -O2 in a game's release build, GlobalConfig's
// `armor_config [..6]ArmorConfig`), and -Werror stops the build. A field
// above the cache, or a list, keeps the fallback: there it is live.

const elemCacheBoundSchema = `package elemcache

table Part
{
    m [6]fixed(48, 16) | min = 0, max = 10000
}

table Inner
{
    counted [..6]Part
    four [4]Part
    wide [..100]Part
}

table Root
{
    inner Inner
}
`

// elemCacheWriteLine is the write loop's length line for field: the first
// elem_len line after the field's own cache declaration.
func elemCacheWriteLine(t *testing.T, header, field string) string {
	t.Helper()
	at := strings.Index(header, "// "+field+": the sizing loop's per-element lengths")
	if at < 0 {
		t.Fatalf("%s: no element length cache was declared", field)
	}
	rest := header[at:]
	for line := range strings.SplitSeq(rest, "\n") {
		if strings.Contains(line, "const int64_t elem_len") {
			return strings.TrimSpace(line)
		}
	}
	t.Fatalf("%s: no write loop length line after its cache", field)
	return ""
}

// TestElemCacheCoveredFieldEmitsNoFallback holds the emission rule: the
// counted [..6] and fixed-size [4] fields read the cache alone, and the [..100]
// field, above the 64-slot cache, keeps its measured fallback.
func TestElemCacheCoveredFieldEmitsNoFallback(t *testing.T) {
	t.Parallel()
	header := cppT07Header(t, elemCacheBoundSchema, "ElemCache")
	for _, c := range []struct {
		field    string
		fallback bool
	}{
		{"counted", false},
		{"four", false},
		{"wide", true},
	} {
		line := elemCacheWriteLine(t, header, c.field)
		has := strings.Contains(line, "?") && strings.Contains(line, "MeasureBody")
		if has != c.fallback {
			t.Errorf("%s: write loop line %q: fallback emitted = %v, want %v", c.field, line, has, c.fallback)
		}
		if !strings.Contains(line, "elem_cache") {
			t.Errorf("%s: write loop line %q does not read the cache", c.field, line)
		}
	}
}

// TestElemCacheCoveredFieldCompilesUnderArrayBounds compiles a probe that
// saves a Root at -O2 -DNDEBUG with -Warray-bounds as an error, which is how
// the dead fallback stopped a game's gcc 15 release build. It is red on the
// emitter that wrote the fallback for a covered field.
//
// Functional (gcc, not clang: only gcc's middle end reads the dead branch):
// run with SCHEMA_SLOW=1.
//
// Not parallel: it names the compiler through CXX, which cppT07Run reads.
func TestElemCacheCoveredFieldCompilesUnderArrayBounds(t *testing.T) {
	cxx := cppReasonCompiler(t, "g++")
	version, err := testproc.Command(t, cxx, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("%s --version: %v", cxx, err)
	}
	if !strings.Contains(string(version), "Free Software Foundation") {
		t.Skipf("%s is not gcc (%s): the warning is gcc's", cxx, strings.SplitN(string(version), "\n", 2)[0])
	}
	t.Setenv("CXX", cxx)
	// fixed(48, 16) elements take the serialize runtime (as the standalone
	// header sweep finds it)
	serialize, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "serialize"))
	if err != nil {
		t.Fatal(err)
	}
	if v := os.Getenv("SERIALIZE"); v != "" {
		serialize = v
	}
	if _, err := os.Stat(filepath.Join(serialize, "serialize.h")); err != nil {
		t.Fatalf("the serialize runtime is not at %s (clone the pinned sibling or set SERIALIZE): %v", serialize, err)
	}
	body := `    static Root root{};
    root.inner.counted_count = 6;
    root.inner.wide_count = 3;
    for ( int i = 0; i < 6; ++i ) { root.inner.counted[i].m[0] = i << 16; }
    for ( int i = 0; i < 4; ++i ) { root.inner.four[i].m[1] = ( 7 * i ) << 16; }
    const int64_t bytes = RootSave( &root, buf, (int64_t) sizeof( buf ) );
    printf( "saved %lld\n", (long long) bytes );
    if ( bytes <= 0 ) return 1;`
	out, err := cppT07Run(t, elemCacheBoundSchema, "ElemCache", body, "-O2", "-DNDEBUG", "-Wall", "-Warray-bounds", "-Werror", "-I"+serialize)
	if err != nil {
		t.Fatalf("%v\n%.3000s", err, out)
	}
	if !strings.Contains(string(out), "saved ") {
		t.Fatalf("the probe did not save:\n%s", out)
	}
}
