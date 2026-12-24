// Config.RefuseBounds (--c-bounds refuse): the write-side integer range is
// refused in every build, before the struct's first bit for a direct scalar
// field and in place for a field inside an array. Reads are the same in both
// modes (a refusal latches the stream). The zero Config is the default output
// byte for byte.
package c

import (
	"bytes"
	"strings"
	"testing"
)

const refuseCorpus = `package refusetest

type Point {
    x int16 | min = 0, max = 18
    y int16 | min = 0, max = 18
}

type Lows {
    n  uint8 = 3 | min = 3, max = 255
    xs [4]int16 | min = -5, max = 5
}

type Wide {
    h  int128 | min = -5, max = 5
    d  int128 = 7 | min = 7, max = 7
    u  uint64 = 1 | min = 1, max = 1000
    hs [2]int128 | min = -5, max = 5
}
`

func TestRefuseBoundsDefaultUnchanged(t *testing.T) {
	u := unitFromSource(t, "refusetest.schema", refuseCorpus)
	a, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	b, err := GenerateWith(u, Config{})
	if err != nil {
		t.Fatal(err)
	}
	for name := range a {
		if !bytes.Equal(a[name], b[name]) {
			t.Fatalf("%s: the zero Config changed the output", name)
		}
	}
	wire := string(a["refusetestWire.h"])
	if strings.Contains(wire, "serialize_write_fail") || !strings.Contains(wire, "serialize_assert( (serialize_int64_t) value->x >= 0 && (serialize_int64_t) value->x <= 18 );") {
		t.Fatalf("default output refuses; want the SPEC §5 assert:\n%s", wire)
	}
}

func TestRefuseBoundsRefuses(t *testing.T) {
	u := unitFromSource(t, "refusetest.schema", refuseCorpus)
	files, err := GenerateWith(u, Config{RefuseBounds: true})
	if err != nil {
		t.Fatal(err)
	}
	wire := string(files["refusetestWire.h"])
	for _, want := range []string{
		"    if ( (serialize_int64_t) value->x < 0 || (serialize_int64_t) value->x > 18 ||\n" +
			"         (serialize_int64_t) value->y < 0 || (serialize_int64_t) value->y > 18 )\n" +
			"    {\n        return serialize_write_fail( stream );\n    }\n",
		// uint8 with max 255: only the low half can be false
		"    if ( (serialize_int64_t) value->n < 3 )\n    {\n        return serialize_write_fail( stream );\n    }\n",
		// inside an array: refused where it is written
		"if ( (serialize_int64_t) value->xs[i] < -5 || (serialize_int64_t) value->xs[i] > 5 )",
		// int128: serialize_write_int128's own check is an assert, so the
		// refusal is emitted: at the top for a direct field (a degenerate
		// range included), in place inside an array
		"serialize_int128_compare( value->h, serialize_int128_from_int64( -5 ) ) < 0 || serialize_int128_compare( value->h, serialize_int128_from_int64( 5 ) ) > 0",
		"!serialize_int128_equal( value->d, serialize_int128_from_int64( 7 ) )",
		"(serialize_uint64_t) value->u < 1 || (serialize_uint64_t) value->u > 1000 )",
		"if ( serialize_int128_compare( value->hs[i], serialize_int128_from_int64( -5 ) ) < 0",
	} {
		if !strings.Contains(wire, want) {
			t.Fatalf("missing %q in:\n%s", want, wire)
		}
	}
	if strings.Contains(wire, "serialize_assert( (serialize_int64_t) value->") || strings.Contains(wire, "serialize_assert( serialize_int128_equal(") {
		t.Fatalf("refuse mode still asserts a range:\n%s", wire)
	}
	// the refusal precedes the first write of Point
	at := strings.Index(wire, "int write_point(")
	if at < 0 {
		t.Fatalf("refuse mode writes no write_point:\n%s", wire)
	}
	pt := wire[at:]
	if strings.Index(pt, "serialize_write_fail") > strings.Index(pt, "serialize_write_bits") {
		t.Fatalf("write_point writes before it refuses:\n%s", pt)
	}
}

// The reads are the same in both modes: refuse mode changes the writers only.
func TestRefuseBoundsReadsUnchanged(t *testing.T) {
	u := unitFromSource(t, "refusetest.schema", refuseCorpus)
	a, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	b, err := GenerateWith(u, Config{RefuseBounds: true})
	if err != nil {
		t.Fatal(err)
	}
	reads := func(wire string) string {
		return wire[strings.Index(wire, "/* Reads Point. */"):strings.Index(wire, "/* Writes Lows.")]
	}
	ra, rb := reads(string(a["refusetestWire.h"])), reads(string(b["refusetestWire.h"]))
	if ra != rb {
		t.Fatalf("refuse mode changed a reader:\n%s\nwant:\n%s", rb, ra)
	}
	if !strings.Contains(rb, "return serialize_read_fail( stream, SERIALIZE_REFUSAL_VALUE_OUT_OF_RANGE );") {
		t.Fatalf("the read refusal does not latch:\n%s", rb)
	}
}
