package ctable

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/slowtest"
)

// TestCRetainRefusesAMissingRequiredPointer holds holder_load_retain to
// holder_load (docs/SPEC-TABLES.md §2.3, §6.5, §6.6), as cpptable's test of
// the same rule holds C++. surf_holder_null_required is a tblsurf.Holder whose
// `must *Leaf | required` rides as index 0, which both reads accept (FL-16).
// One bit flipped in must's id makes it an unknown field, so the required
// field is absent: both reads must refuse it by missing_required and hand back
// no root. The retaining read accepted it in a unit with no blob pointer
// (found by tables-c-retain's wire fuzz, 2026-12-24).
func TestCRetainRefusesAMissingRequiredPointer(t *testing.T) {
	t.Parallel()
	slowtest.Gate(t, "the C compiler (it compiles and runs the generated reads)")
	root := filepath.Join("..", "..", "..")
	schema, err := os.ReadFile(filepath.Join(root, "test", "tables", "surfaces", "Surfaces.schema"))
	if err != nil {
		t.Fatal(err)
	}
	u := unitFrom(t, string(schema))
	seed, err := os.ReadFile(filepath.Join(root, "testdata", "conformance", "tables", "wire", "surf_holder_null_required.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if len(seed) < 12 || seed[11] != 0xa8 {
		t.Fatal("surf_holder_null_required.bin no longer carries must's id at byte 11: the witness no longer aims at the field")
	}
	absent := append([]byte(nil), seed...)
	absent[11] ^= 1
	spell := func(b []byte) string {
		var s strings.Builder
		for _, v := range b {
			fmt.Fprintf(&s, "0x%02x,", v)
		}
		return s.String()
	}
	out, err := cHeldRun(t, u, fmt.Sprintf(`
    static const uint8_t seed[] = { %s };
    static const uint8_t absent[] = { %s };
    static uint64_t words[8192];
    static uint8_t store[4096];
    static TableRetainId ids[32];
    uint8_t * region = (uint8_t *) ( ( (uintptr_t) words + 63 ) & ~(uintptr_t) 63 );
    const int64_t room = (int64_t) sizeof( words ) - 64;
    TableRetain retain;
    TableReport report;
    memset( &retain, 0, sizeof( retain ) );
    retain.bytes = store; retain.capacity = (int64_t) sizeof( store );
    retain.ids = ids; retain.id_capacity = 32;
    memset( &report, 0, sizeof( report ) );
    if ( holder_load_retain( region, room, seed, (int64_t) sizeof( seed ), &retain, &report ) == NULL ) { printf( "load_retain refused the null pointer FL-16 accepts\n" ); return 1; }
    if ( holder_load( region, room, absent, (int64_t) sizeof( absent ), &report ) != NULL || report.refuse_reason != SCHEMA_TABLE_REFUSE_MISSING_REQUIRED ) { printf( "load: reason %%d\n", (int) report.refuse_reason ); return 1; }
    if ( holder_load_retain( region, room, absent, (int64_t) sizeof( absent ), &retain, &report ) != NULL || !report.refused || report.refuse_reason != SCHEMA_TABLE_REFUSE_MISSING_REQUIRED ) { printf( "load_retain: refused %%d reason %%d missing %%d\n", report.refused, (int) report.refuse_reason, (int) report.missing_required ); return 1; }
`, spell(seed), spell(absent)))
	if err != nil {
		t.Fatalf("a missing required pointer under load_retain: %v\n%s", err, out)
	}
}
