package c

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/slowtest"
	"github.com/mas-bandwidth/schema/v3/internal/testproc"
)

// refuseProbe holds the refuse mode by behaviour: under -DNDEBUG, where the
// default mode's serialize_assert is gone (serialize_write_int128's own range
// check included), an out-of-range write returns 0,
// latches the stream's error and writes no bit of the struct; an in-range
// write still round-trips. Built with the C corpus flags (-Werror
// -Wtype-limits), so a vacuous half of a guard fails the build here too.
const refuseProbe = `#include <stdio.h>
#include <string.h>
#include "refusetestWire.h"

static int failed = 0;
static void check( int condition, const char * message )
{
    if ( !condition )
    {
        printf( "FAILED: %s\n", message );
        failed = 1;
    }
}

int main( void )
{
    uint8_t buffer[64];
    serialize_write_stream_t w;
    Point p;
    Lows l;

    memset( buffer, 0, sizeof( buffer ) );
    serialize_write_stream_init( &w, buffer, (int) sizeof( buffer ) );
    p.x = 19; p.y = 0;
    check( write_point( &w, &p ) == 0, "x = 19 is refused" );
    check( serialize_write_error( &w ) != 0, "the refusal latches the stream" );
    check( serialize_write_bits_processed( &w ) == 0, "no bit of Point is written before the refusal" );

    serialize_write_stream_init( &w, buffer, (int) sizeof( buffer ) );
    p.x = 3; p.y = -1;
    check( write_point( &w, &p ) == 0, "y = -1 is refused" );
    check( serialize_write_error( &w ) != 0, "the y refusal latches the stream" );

    serialize_write_stream_init( &w, buffer, (int) sizeof( buffer ) );
    memset( &l, 0, sizeof( l ) );
    l.n = 2;
    check( write_lows( &w, &l ) == 0, "n = 2 (below min 3) is refused" );

    serialize_write_stream_init( &w, buffer, (int) sizeof( buffer ) );
    l.n = 3; l.xs[2] = 6;
    check( write_lows( &w, &l ) == 0, "xs[2] = 6 (above max 5) is refused" );
    check( serialize_write_error( &w ) != 0, "the array refusal latches the stream" );

    {
        Wide wd;
        memset( &wd, 0, sizeof( wd ) );
        wd.d = serialize_int128_from_int64( 7 );
        wd.u = 1;
        serialize_write_stream_init( &w, buffer, (int) sizeof( buffer ) );
        wd.h = serialize_int128_from_int64( 6 );
        check( write_wide( &w, &wd ) == 0, "int128 h = 6 (above max 5) is refused" );
        check( serialize_write_error( &w ) != 0 && serialize_write_bits_processed( &w ) == 0, "the int128 refusal latches and writes no bit" );

        serialize_write_stream_init( &w, buffer, (int) sizeof( buffer ) );
        wd.h = serialize_int128_from_int64( -6 );
        check( write_wide( &w, &wd ) == 0, "int128 h = -6 (below min -5) is refused" );

        serialize_write_stream_init( &w, buffer, (int) sizeof( buffer ) );
        wd.h = serialize_int128_from_int64( 0 );
        wd.d = serialize_int128_from_int64( 8 );
        check( write_wide( &w, &wd ) == 0, "a degenerate int128 d = 8 (only 7) is refused" );

        serialize_write_stream_init( &w, buffer, (int) sizeof( buffer ) );
        wd.d = serialize_int128_from_int64( 7 );
        wd.u = 1001;
        check( write_wide( &w, &wd ) == 0, "uint64 u = 1001 (above max 1000) is refused" );

        serialize_write_stream_init( &w, buffer, (int) sizeof( buffer ) );
        wd.u = 1;
        wd.hs[1] = serialize_int128_from_int64( 6 );
        check( write_wide( &w, &wd ) == 0, "int128 hs[1] = 6 (above max 5) is refused in place" );
        check( serialize_write_error( &w ) != 0, "the int128 array refusal latches the stream" );

        serialize_write_stream_init( &w, buffer, (int) sizeof( buffer ) );
        wd.hs[1] = serialize_int128_from_int64( -5 );
        check( write_wide( &w, &wd ) == 1 && serialize_write_error( &w ) == 0, "an in-range Wide is written" );
    }

    {
        serialize_read_stream_t r;
        Point q;
        serialize_write_stream_init( &w, buffer, (int) sizeof( buffer ) );
        p.x = 18; p.y = 7;
        check( write_point( &w, &p ) == 1, "an in-range Point is written" );
        serialize_write_flush( &w );
        check( serialize_write_error( &w ) == 0, "an in-range write leaves the stream clean" );
        serialize_read_stream_init( &r, buffer, (int) serialize_write_bytes_processed( &w ) );
        check( read_point( &r, &q ) == 1 && q.x == 18 && q.y == 7, "the in-range Point round-trips" );
    }

    if ( failed )
    {
        return 1;
    }
    printf( "refuse probe: ok\n" );
    return 0;
}
`

func TestRefuseBoundsProbe(t *testing.T) {
	slowtest.Gate(t, "the c compiler and the serialize.c sibling")
	serialize, ok := setterSerializeDir(t)
	if !ok {
		if os.Getenv("SCHEMA_REQUIRE_CORPUS") != "" {
			t.Fatalf("serialize.h is not staged at %s (SERIALIZE_C, else the sibling checkout); SCHEMA_REQUIRE_CORPUS says this probe must run", serialize)
		}
		t.Skipf("serialize.h is not staged at %s (SERIALIZE_C, else the sibling checkout): the refuse probe cannot compile", serialize)
	}
	u := unitFromSource(t, "refusetest.schema", refuseCorpus)
	files, err := GenerateWith(u, Config{RefuseBounds: true})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, data := range files {
		if strings.Contains(name, "/") || !strings.HasSuffix(name, ".h") {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "probe.c"), []byte(refuseProbe), 0o600); err != nil {
		t.Fatal(err)
	}
	cc := os.Getenv("CC")
	if cc == "" {
		cc = "cc"
	}
	args := []string{"-std=c99", "-Wall", "-Wextra", "-Werror", "-Wtype-limits", "-O2", "-ffp-contract=off", "-DNDEBUG",
		"-I" + dir, "-I" + serialize, filepath.Join(dir, "probe.c"), filepath.Join(serialize, "serialize.c"),
		"-o", filepath.Join(dir, "probe"), "-lm"}
	if out, err := testproc.Command(t, cc, args...).CombinedOutput(); err != nil {
		t.Fatalf("the refuse probe did not compile: %v\n%s", err, out)
	}
	out, err := testproc.Command(t, filepath.Join(dir, "probe")).CombinedOutput()
	if err != nil {
		t.Fatalf("the refuse probe failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "refuse probe: ok") {
		t.Fatalf("the refuse probe did not report: %s", out)
	}
}
