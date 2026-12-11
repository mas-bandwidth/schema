package gotable

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// Captured from the stacking base, except ProbeTableTextForm.go. That
// optional reader was re-pinned for the mixed-unit integer range fix
// after #5098. Default output retains the original parity pins.
// Every emitted byte of every optional form is compared, including view and
// hand-editable text, for fields, constants, and union payloads.
var floatParitySchemas = map[string]string{
	"fields":   "package probe\nfixed table Root { x float32 | min = 0, max = 10, resolution = 0.01\n y float64 }",
	"constant": "package probe\nconst Scale float64 = 1.5\nfixed table Root { x int32 }",
	"union":    "package probe\nunion Choice { number float64\n integer int32 }\nfixed table Root { value Choice }",
}

func floatParityHashes(t *testing.T) map[string]string {
	t.Helper()
	got := map[string]string{}
	for label, schema := range floatParitySchemas {
		u := unitFrom(t, schema)
		s := DefaultSurfaces()
		s.TextForm = true
		for mode, rt := range map[string]Runtime{"standalone": RuntimeStandalone, "shared": RuntimeShared} {
			files, err := GenerateRuntimeSurface(u, nil, s, rt)
			if err != nil {
				t.Fatal(err)
			}
			for name, source := range files {
				sum := sha256.Sum256(source)
				got[mode+"/"+label+"/"+name] = hex.EncodeToString(sum[:])
			}
		}
	}
	return got
}

func TestFloatBearingBytesMatchBase(t *testing.T) {
	raw, err := os.ReadFile("testdata/float-bearing-base.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]string
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	got := floatParityHashes(t)
	if len(want) == 0 || len(want) != len(got) {
		t.Fatalf("file set: got %d want %d", len(got), len(want))
	}
	for name, hash := range want {
		if got[name] != hash {
			t.Errorf("%s changed: got %s want %s", name, got[name], hash)
		}
	}
}
