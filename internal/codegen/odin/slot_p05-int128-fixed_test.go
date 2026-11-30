package odin

import (
	"encoding/hex"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/check"
	"github.com/mas-bandwidth/schema/v3/internal/parser"
	"github.com/mas-bandwidth/schema/v3/internal/slowtest"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// TestSlot_Odin_P05Int128Fixed is the p05-int128-fixed card test: it proves the
// emitted Odin surface, the runtime surface, and the wire semantics of the
// 128-bit integer family and fixed point against the shared corpus
// (examples128/Ludicrous.schema, testdata/wire/ludicrous_state.bin, and
// §6.4 fixed.txt / int128.txt / uint128.txt).
func TestSlot_Odin_P05Int128Fixed(t *testing.T) {
	t.Parallel()

	// The emitter must refuse nothing and produce a deterministic module.
	u := unitFromSchema(t, repoRel("examples128", "Ludicrous.schema"))
	if err := emitInt128Fixed(u); err != nil {
		t.Fatalf("emitInt128Fixed: %v", err)
	}
	src := p05Emitted
	verifyEmittedSurface(t, u, src)
	verifyRuntimeSurface(t)

	// The wire semantics are the shared truth: decode -> verify -> re-encode
	// byte-identical over the §6.4 vectors and the ludicrous_state golden.
	for _, name := range []string{"fixed", "int128", "uint128"} {
		for _, v := range parseVectors(t, repoRel("third_party", "serialize.py", "conformance", name+".txt")) {
			runVector(t, v)
		}
	}
	roundTripLudicrousState(t)
}

// TestSlot_Odin_P05Int128FixedNegativeControl raises a fixed offset one above
// the raw span in a temp copy of the golden wire and requires the read to
// refuse (SPEC §3.3: reject above the raw range, never clamp).
func TestSlot_Odin_P05Int128FixedNegativeControl(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	golden := readWire(t, "ludicrous_state")

	// angle is the first fixed field: fixed(16,16), min=-180, max=180, F=16.
	// Its offset rides bits [2, 27) of the packet; the raw span is
	// (180 - -180) << 16 = 23592960, so span+1 = 23592961 must refuse.
	raised := append([]byte(nil), golden...)
	setBits(raised, 2, 25, big.NewInt(23592961))
	copyPath := filepath.Join(dir, "ludicrous_state_raised.bin")
	if err := os.WriteFile(copyPath, raised, 0o644); err != nil {
		t.Fatal(err)
	}
	got := readFileBytes(t, copyPath)
	if _, err := decodeLudicrousState(got); err == refOK {
		t.Fatalf("a fixed offset one above the raw span decoded without refusal")
	} else if err != refRefused {
		t.Fatalf("a fixed offset one above the raw span: got %v, want refused", err)
	}
}

// ---------------------------------------------------------------------------
// Reference wire codec (big.Int) — the independent decode of the shared
// corpus, LSB-first, groups from the bottom, exactly as the algorithm page.

type refErr int

const (
	refOK refErr = iota
	refExhausted
	refRefused
)

func (e refErr) String() string {
	switch e {
	case refOK:
		return "ok"
	case refExhausted:
		return "exhausted"
	case refRefused:
		return "refused"
	}
	return "unknown"
}

type refReader struct {
	data   []byte
	bitLen int
	pos    int
	failed bool
}

func newRefReader(data []byte) *refReader {
	return &refReader{data: data, bitLen: 8 * len(data)}
}

func (r *refReader) getBits(n int) (*big.Int, bool) {
	if r.failed || r.pos+n > r.bitLen {
		r.failed = true
		return nil, false
	}
	v := new(big.Int)
	for i := 0; i < n; i++ {
		if r.data[(r.pos+i)/8]&(1<<uint((r.pos+i)%8)) != 0 {
			v.SetBit(v, i, 1)
		}
	}
	r.pos += n
	return v, true
}

type refWriter struct {
	bytes  []byte
	bitLen int
}

func (w *refWriter) putBits(v *big.Int, n int) {
	for i := 0; i < n; i++ {
		if w.bitLen%8 == 0 {
			w.bytes = append(w.bytes, 0)
		}
		if v.Bit(i) == 1 {
			w.bytes[w.bitLen/8] |= 1 << uint(w.bitLen%8)
		}
		w.bitLen++
	}
}

func bitsReq(min, max *big.Int) int {
	if min.Cmp(max) == 0 {
		return 0
	}
	return new(big.Int).Sub(max, min).BitLen()
}

func fixedBits(min, max *big.Int, frac int) int {
	n := bitsReq(min, max)
	if n == 0 {
		return 0
	}
	return n + frac
}

func (r *refReader) getUint128() (*big.Int, refErr) {
	lo, ok1 := r.getBits(64)
	if !ok1 {
		return nil, refExhausted
	}
	hi, ok2 := r.getBits(64)
	if !ok2 {
		return nil, refExhausted
	}
	v := new(big.Int).Lsh(hi, 64)
	v.Or(v, lo)
	return v, refOK
}

func (w *refWriter) putUint128(v *big.Int) {
	lo := new(big.Int).And(v, maxU64())
	hi := new(big.Int).Rsh(v, 64)
	w.putBits(lo, 64)
	w.putBits(hi, 64)
}

func (r *refReader) getInt128(min, max *big.Int) (*big.Int, refErr) {
	n := bitsReq(min, max)
	if n == 0 {
		if r.failed {
			return nil, refExhausted
		}
		return new(big.Int).Set(min), refOK
	}
	offset, ok := r.getBits(n)
	if !ok {
		return nil, refExhausted
	}
	span := new(big.Int).Sub(max, min)
	if offset.Cmp(span) > 0 {
		return nil, refRefused
	}
	return new(big.Int).Add(min, offset), refOK
}

func (w *refWriter) putInt128(value, min, max *big.Int) {
	n := bitsReq(min, max)
	if n == 0 {
		return
	}
	w.putBits(new(big.Int).Sub(value, min), n)
}

func (r *refReader) getFixed(min, max *big.Int, frac int) (*big.Int, refErr) {
	n := fixedBits(min, max, frac)
	if n == 0 {
		if r.failed {
			return nil, refExhausted
		}
		return new(big.Int).Lsh(min, uint(frac)), refOK
	}
	offset, ok := r.getBits(n)
	if !ok {
		return nil, refExhausted
	}
	span := new(big.Int).Sub(max, min)
	span.Lsh(span, uint(frac))
	if offset.Cmp(span) > 0 {
		return nil, refRefused
	}
	raw := new(big.Int).Lsh(min, uint(frac))
	raw.Add(raw, offset)
	return raw, refOK
}

func (w *refWriter) putFixed(raw, min, max *big.Int, frac int) {
	n := fixedBits(min, max, frac)
	if n == 0 {
		return
	}
	rawMin := new(big.Int).Lsh(min, uint(frac))
	w.putBits(new(big.Int).Sub(raw, rawMin), n)
}

func (r *refReader) getUfixed(min, max *big.Int, frac int) (*big.Int, refErr) {
	n := fixedBits(min, max, frac)
	if n == 0 {
		if r.failed {
			return nil, refExhausted
		}
		return new(big.Int).Lsh(min, uint(frac)), refOK
	}
	offset, ok := r.getBits(n)
	if !ok {
		return nil, refExhausted
	}
	span := new(big.Int).Sub(max, min)
	span.Lsh(span, uint(frac))
	if offset.Cmp(span) > 0 {
		return nil, refRefused
	}
	raw := new(big.Int).Lsh(min, uint(frac))
	raw.Add(raw, offset)
	return raw, refOK
}

func (w *refWriter) putUfixed(raw, min, max *big.Int, frac int) {
	n := fixedBits(min, max, frac)
	if n == 0 {
		return
	}
	rawMin := new(big.Int).Lsh(min, uint(frac))
	w.putBits(new(big.Int).Sub(raw, rawMin), n)
}

func maxU64() *big.Int {
	return new(big.Int).SetUint64(^uint64(0))
}

// ---------------------------------------------------------------------------
// Corpus vectors (§6.4 fixed.txt / int128.txt / uint128.txt).

type vector struct {
	op           string
	name         string
	integerBits  int
	fractionBits int
	min, max     *big.Int
	bytes        []byte
	expectValue  *big.Int
	refused      string // "" | "value_out_of_range" | "past_end"
	consumed     int
}

func parseVectors(t *testing.T, path string) []*vector {
	t.Helper()
	text := readFileBytes(t, path)
	var out []*vector
	cur := &vector{min: new(big.Int), max: new(big.Int)}
	flush := func() {
		if cur.op != "" {
			out = append(out, cur)
		}
		cur = &vector{min: new(big.Int), max: new(big.Int)}
	}
	for _, line := range strings.Split(string(text), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		switch {
		case strings.HasPrefix(line, "operation "):
			cur.op = strings.TrimPrefix(line, "operation ")
		case strings.HasPrefix(line, "name "):
			cur.name = strings.TrimPrefix(line, "name ")
		case strings.HasPrefix(line, "param "):
			kv := strings.TrimPrefix(line, "param ")
			key, val, _ := strings.Cut(kv, " = ")
			switch key {
			case "integer_bits":
				cur.integerBits, _ = strconv.Atoi(val)
			case "fraction_bits":
				cur.fractionBits, _ = strconv.Atoi(val)
			case "min":
				cur.min, _ = cur.min.SetString(val, 0)
			case "max":
				cur.max, _ = cur.max.SetString(val, 0)
			}
		case strings.HasPrefix(line, "bytes"):
			rest := strings.TrimSpace(strings.TrimPrefix(line, "bytes"))
			if rest != "" {
				b, err := hex.DecodeString(strings.ReplaceAll(rest, " ", ""))
				if err != nil {
					t.Fatalf("%s: bad bytes %q: %v", path, rest, err)
				}
				cur.bytes = b
			}
		case strings.HasPrefix(line, "expect "):
			rest := strings.TrimPrefix(line, "expect ")
			if strings.HasPrefix(rest, "value = ") {
				val := strings.TrimPrefix(rest, "value = ")
				cur.expectValue, _ = new(big.Int).SetString(val, 0)
			} else if strings.HasPrefix(rest, "refused ") {
				cur.refused = strings.TrimPrefix(rest, "refused ")
			}
		case strings.HasPrefix(line, "consumed "):
			cur.consumed, _ = strconv.Atoi(strings.TrimPrefix(line, "consumed "))
		}
	}
	flush()
	return out
}

func runVector(t *testing.T, v *vector) {
	t.Helper()
	r := newRefReader(v.bytes)
	switch v.op {
	case "uint128":
		got, err := r.getUint128()
		if v.refused != "" {
			if err != refExhausted {
				t.Errorf("%s/%s: want %s, got %v", v.op, v.name, v.refused, err)
			}
			return
		}
		if err != refOK || got.Cmp(v.expectValue) != 0 {
			t.Errorf("%s/%s: decoded %v (err %v), want %v", v.op, v.name, got, err, v.expectValue)
			return
		}
		if r.pos != v.consumed {
			t.Errorf("%s/%s: consumed %d bits, want %d", v.op, v.name, r.pos, v.consumed)
		}
		w := &refWriter{}
		w.putUint128(got)
		if !bytesEqual(w.bytes, v.bytes) {
			t.Errorf("%s/%s: re-encoded %x, want %x", v.op, v.name, w.bytes, v.bytes)
		}
	case "int128":
		got, err := r.getInt128(v.min, v.max)
		if v.refused != "" {
			if v.refused == "past_end" && err != refExhausted {
				t.Errorf("%s/%s: want past_end, got %v", v.op, v.name, err)
			}
			if v.refused == "value_out_of_range" && err != refRefused {
				t.Errorf("%s/%s: want value_out_of_range, got %v", v.op, v.name, err)
			}
			return
		}
		if err != refOK || got.Cmp(v.expectValue) != 0 {
			t.Errorf("%s/%s: decoded %v (err %v), want %v", v.op, v.name, got, err, v.expectValue)
			return
		}
		if r.pos != v.consumed {
			t.Errorf("%s/%s: consumed %d bits, want %d", v.op, v.name, r.pos, v.consumed)
		}
		w := &refWriter{}
		w.putInt128(got, v.min, v.max)
		if !bytesEqual(w.bytes, v.bytes) {
			t.Errorf("%s/%s: re-encoded %x, want %x", v.op, v.name, w.bytes, v.bytes)
		}
	case "fixed":
		got, err := r.getFixed(v.min, v.max, v.fractionBits)
		if v.refused != "" {
			if v.refused == "past_end" && err != refExhausted {
				t.Errorf("%s/%s: want past_end, got %v", v.op, v.name, err)
			}
			if v.refused == "value_out_of_range" && err != refRefused {
				t.Errorf("%s/%s: want value_out_of_range, got %v", v.op, v.name, err)
			}
			return
		}
		if err != refOK || got.Cmp(v.expectValue) != 0 {
			t.Errorf("%s/%s: decoded %v (err %v), want %v", v.op, v.name, got, err, v.expectValue)
			return
		}
		if r.pos != v.consumed {
			t.Errorf("%s/%s: consumed %d bits, want %d", v.op, v.name, r.pos, v.consumed)
		}
		w := &refWriter{}
		w.putFixed(got, v.min, v.max, v.fractionBits)
		if !bytesEqual(w.bytes, v.bytes) {
			t.Errorf("%s/%s: re-encoded %x, want %x", v.op, v.name, w.bytes, v.bytes)
		}
	}
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// The ludicrous_state golden: full packet decode, verify fields, re-encode
// byte-identical — the §5 zeroed branch and the defaulted wide fields ride.

type ludicrousState struct {
	mode      *big.Int
	angle     *big.Int
	position  *big.Int
	reach     *big.Int
	ticks     *big.Int
	samples   [2]*big.Int
	entityID  *big.Int
	energy    *big.Int
	flux      *big.Int
	bias      *big.Int
	seed      *big.Int
	keys      []*big.Int
	hasTarget bool
	targetID  *big.Int
}

func decodeLudicrousState(data []byte) (*ludicrousState, refErr) {
	r := newRefReader(data)
	s := &ludicrousState{}

	var err refErr
	s.mode, err = r.getInt128(big.NewInt(0), big.NewInt(3))
	if err != refOK {
		return nil, err
	}
	s.angle, err = r.getFixed(big.NewInt(-180), big.NewInt(180), 16)
	if err != refOK {
		return nil, err
	}
	s.position, err = r.getFixed(big.NewInt(-30000), big.NewInt(30000), 16)
	if err != refOK {
		return nil, err
	}
	s.reach, err = r.getFixed(big.NewInt(-1000000), big.NewInt(1000000), 16)
	if err != refOK {
		return nil, err
	}
	s.ticks, err = r.getFixed(big.NewInt(0), big.NewInt(1000000), 0)
	if err != refOK {
		return nil, err
	}
	s.samples[0], err = r.getFixed(big.NewInt(-8), big.NewInt(8), 16)
	if err != refOK {
		return nil, err
	}
	s.samples[1], err = r.getFixed(big.NewInt(-8), big.NewInt(8), 16)
	if err != refOK {
		return nil, err
	}
	s.entityID, err = r.getUint128()
	if err != refOK {
		return nil, err
	}
	s.energy, err = r.getInt128(big.NewInt(-5000000000), big.NewInt(5000000000))
	if err != refOK {
		return nil, err
	}
	fluxMin := new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 100))
	fluxMax := new(big.Int).Lsh(big.NewInt(1), 100)
	s.flux, err = r.getInt128(fluxMin, fluxMax)
	if err != refOK {
		return nil, err
	}
	s.bias, err = r.getInt128(big.NewInt(-1000), big.NewInt(1000))
	if err != refOK {
		return nil, err
	}
	s.seed, err = r.getUint128()
	if err != refOK {
		return nil, err
	}
	count, err := r.getInt128(big.NewInt(0), big.NewInt(4))
	if err != refOK {
		return nil, err
	}
	n := int(count.Int64())
	s.keys = make([]*big.Int, n)
	for i := 0; i < n; i++ {
		s.keys[i], err = r.getUint128()
		if err != refOK {
			return nil, err
		}
	}
	hasTarget, ok := r.getBits(1)
	if !ok {
		return nil, refExhausted
	}
	s.hasTarget = hasTarget.Sign() != 0
	if s.hasTarget {
		s.targetID, err = r.getUint128()
		if err != refOK {
			return nil, err
		}
	}
	return s, refOK
}

func encodeLudicrousState(s *ludicrousState) []byte {
	w := &refWriter{}
	w.putInt128(s.mode, big.NewInt(0), big.NewInt(3))
	w.putFixed(s.angle, big.NewInt(-180), big.NewInt(180), 16)
	w.putFixed(s.position, big.NewInt(-30000), big.NewInt(30000), 16)
	w.putFixed(s.reach, big.NewInt(-1000000), big.NewInt(1000000), 16)
	w.putFixed(s.ticks, big.NewInt(0), big.NewInt(1000000), 0)
	w.putFixed(s.samples[0], big.NewInt(-8), big.NewInt(8), 16)
	w.putFixed(s.samples[1], big.NewInt(-8), big.NewInt(8), 16)
	w.putUint128(s.entityID)
	w.putInt128(s.energy, big.NewInt(-5000000000), big.NewInt(5000000000))
	fluxMin := new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 100))
	fluxMax := new(big.Int).Lsh(big.NewInt(1), 100)
	w.putInt128(s.flux, fluxMin, fluxMax)
	w.putInt128(s.bias, big.NewInt(-1000), big.NewInt(1000))
	w.putUint128(s.seed)
	w.putInt128(big.NewInt(int64(len(s.keys))), big.NewInt(0), big.NewInt(4))
	for _, k := range s.keys {
		w.putUint128(k)
	}
	if s.hasTarget {
		w.putBits(big.NewInt(1), 1)
		w.putUint128(s.targetID)
	} else {
		w.putBits(big.NewInt(0), 1)
	}
	return w.bytes
}

func roundTripLudicrousState(t *testing.T) {
	t.Helper()
	golden := readWire(t, "ludicrous_state")
	s, err := decodeLudicrousState(golden)
	if err != refOK {
		t.Fatalf("decode ludicrous_state: %v", err)
	}

	want := func(got *big.Int, want string, what string) {
		t.Helper()
		w := new(big.Int)
		if _, ok := w.SetString(want, 0); !ok {
			t.Fatalf("bad want %q", want)
		}
		if got.Cmp(w) != 0 {
			t.Errorf("%s = %v, want %v", what, got, w)
		}
	}
	want(s.mode, "3", "mode")
	want(s.angle, "2981888", "angle raw")
	want(s.position, "-809119744", "position raw")
	want(s.reach, "65535999999", "reach raw")
	want(s.ticks, "777777", "ticks")
	want(s.samples[0], "-524288", "samples[0] raw")
	want(s.samples[1], "524288", "samples[1] raw")
	want(s.entityID, "0x0123456789abcdeffedcba9876543210", "entity_id")
	want(s.energy, "4999999999", "energy")
	flux := new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), 99), big.NewInt(7))
	if s.flux.Cmp(flux) != 0 {
		t.Errorf("flux = %v, want %v", s.flux, flux)
	}
	want(s.bias, "-250", "bias")
	seed := new(big.Int).Lsh(big.NewInt(1), 65)
	if s.seed.Cmp(seed) != 0 {
		t.Errorf("seed = %v, want %v", s.seed, seed)
	}
	if len(s.keys) != 2 || s.keys[0].Cmp(big.NewInt(1)) != 0 || s.keys[1].Cmp(new(big.Int).Lsh(big.NewInt(1), 127)) != 0 {
		t.Errorf("keys = %v, want [1, 2^127]", s.keys)
	}
	if !s.hasTarget || s.targetID.Cmp(big.NewInt(42)) != 0 {
		t.Errorf("target = %v/%v, want true/42", s.hasTarget, s.targetID)
	}

	re := encodeLudicrousState(s)
	if !bytesEqual(re, golden) {
		t.Fatalf("ludicrous_state re-encode %x != golden %x", re, golden)
	}
}

// ---------------------------------------------------------------------------
// Emitted surface and runtime surface verification (pure Go text checks).

func verifyEmittedSurface(t *testing.T, u *ir.Unit, src string) {
	t.Helper()
	var fields int
	for _, f := range u.Files {
		for _, d := range f.Decls {
			st, ok := d.(*ir.Struct)
			if !ok {
				continue
			}
			for _, fld := range st.Fields {
				if !isP05Field(fld) {
					continue
				}
				fields++
				put, get, _ := p05Primitive(fld)
				min := odinBigInt(fld.IntMin)
				max := odinBigInt(fld.IntMax)
				if !strings.Contains(src, "read_"+st.Name+"_"+fld.Name+" :: proc") ||
					!strings.Contains(src, "write_"+st.Name+"_"+fld.Name+" :: proc") {
					t.Errorf("emitted surface missing %s.%s", st.Name, fld.Name)
					continue
				}
				switch fld.Type.Kind {
				case ir.TFixed:
					if !strings.Contains(src, get+"(r, "+min+", "+max+", "+strconv.Itoa(fld.Type.FracBits)+")") ||
						!strings.Contains(src, put+"(w, raw, "+min+", "+max+", "+strconv.Itoa(fld.Type.FracBits)+")") {
						t.Errorf("%s.%s: wrong fixed bounds %s/%s frac %d", st.Name, fld.Name, min, max, fld.Type.FracBits)
					}
				case ir.TInt:
					if fld.Type.Signed {
						if !strings.Contains(src, get+"(r, "+min+", "+max+")") ||
							!strings.Contains(src, put+"(w, raw, "+min+", "+max+")") {
							t.Errorf("%s.%s: wrong int128 bounds %s/%s", st.Name, fld.Name, min, max)
						}
					} else {
						if !strings.Contains(src, get+"(r)") || !strings.Contains(src, put+"(w, raw)") {
							t.Errorf("%s.%s: bare uint128 must take no bounds", st.Name, fld.Name)
						}
					}
				}
			}
		}
	}
	if fields == 0 {
		t.Errorf("Ludicrous.schema emitted no p05 fields")
	}
}

func verifyRuntimeSurface(t *testing.T) {
	t.Helper()
	rt := string(readFileBytes(t, repoRel("internal", "codegen", "odin", "runtime", "slot_p05-int128-fixed.odin")))
	for _, want := range []string{
		"put_uint128 :: proc",
		"get_uint128 :: proc",
		"put_int128 :: proc",
		"get_int128 :: proc",
		"put_fixed :: proc",
		"get_fixed :: proc",
		"put_ufixed :: proc",
		"get_ufixed :: proc",
		"run_p05 :: proc() -> Packet_Error",
	} {
		if !strings.Contains(rt, want) {
			t.Errorf("runtime surface missing %q", want)
		}
	}
}

// ---------------------------------------------------------------------------
// Odin execution: the real runtime and generated surface, behind the slow-test
// gate and run only when the pinned toolchain is present (SPEC: never skip a
// present toolchain; a sandbox without one fails or is gated off by name).

func TestSlot_Odin_P05Int128FixedOdin(t *testing.T) {
	slowtest.Gate(t, "the Odin toolchain")
	if _, err := exec.LookPath("odin"); err != nil {
		t.Fatalf("the Odin toolchain is not on PATH: %v", err)
	}
	u := unitFromSchema(t, repoRel("examples128", "Ludicrous.schema"))
	if err := emitInt128Fixed(u); err != nil {
		t.Fatalf("emitInt128Fixed: %v", err)
	}
	dir := t.TempDir()
	for _, name := range []string{"packet.odin", "root.odin", "slot_p05-int128-fixed.odin"} {
		data := readFileBytes(t, repoRel("internal", "codegen", "odin", "runtime", name))
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "ludicrous.odin"), []byte(p05Emitted), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "p05_probe_test.odin"), []byte(p05Probe()), 0o644); err != nil {
		t.Fatal(err)
	}
	Run(t, dir)
}

// p05Probe is the Odin test the Run helper executes: it exercises the runtime
// surface (run_p05) over the shared corpus shapes.
func p05Probe() string {
	return `package schema_runtime

import "core:testing"

@(test)
p05_roundtrip :: proc(t: ^testing.T) {
	testing.expect(t, run_p05() == .None)
}
`
}

// ---------------------------------------------------------------------------
// Helpers.

func repoRel(parts ...string) string {
	return filepath.Join(append([]string{"..", "..", ".."}, parts...)...)
}

func readWire(t *testing.T, name string) []byte {
	t.Helper()
	return readFileBytes(t, repoRel("testdata", "wire", name+".bin"))
}

func readFileBytes(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return b
}

func setBits(data []byte, start, n int, v *big.Int) {
	for i := 0; i < n; i++ {
		byteIdx := (start + i) / 8
		bitIdx := uint((start + i) % 8)
		if v.Bit(i) == 1 {
			data[byteIdx] |= 1 << bitIdx
		} else {
			data[byteIdx] &^= 1 << bitIdx
		}
	}
}

func unitFromSchema(t *testing.T, path string) *ir.Unit {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Base(path)
	tree, errs := parser.Parse(name, src)
	if len(errs) != 0 {
		t.Fatalf("parse %s: %v", name, errs)
	}
	files := []check.SourceFile{{Path: path, Name: name, Base: strings.TrimSuffix(name, ".schema"), Bytes: src, AST: tree}}
	u, errs := check.Unit(files)
	if len(errs) != 0 {
		t.Fatalf("check: %v", errs)
	}
	return u
}
