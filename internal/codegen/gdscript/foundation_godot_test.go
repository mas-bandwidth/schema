//go:build schema_leg_gdscript

package gdscript

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/gdscript/gdscriptrun"
	"github.com/mas-bandwidth/schema/v3/internal/tabletext"
	"github.com/mas-bandwidth/schema/v3/internal/tablewire"
)

// The foundation's Godot tests (docs/PORT-GDSCRIPT.md, THE HARNESS): each
// runs the pinned Godot headless over a project staged in t.TempDir(). Run
// them with
//
//	go test -tags schema_leg_gdscript -count=1 -skip '^TestSlot_' ./internal/codegen/gdscript/...

// TestGDScriptSerializeVectors runs the shared serialize corpus
// (third_party/serialize.py/conformance, STANDARD.md format 2.0) through the
// runtime: every operation the foundation carries must pass every vector, and
// the operations a slot carries report PENDING until it lands.
func TestGDScriptSerializeVectors(t *testing.T) {
	t.Parallel()
	inputs := map[string][]byte{}
	paths, err := filepath.Glob(filepath.Join("..", "..", "..", "third_party", "serialize.py", "conformance", "*.txt"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no vector files: %v", err)
	}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		inputs[filepath.Base(p)] = b
	}
	runner, err := os.ReadFile(filepath.Join("testdata", "vectors.gd"))
	if err != nil {
		t.Fatal(err)
	}
	out := gdscriptrun.Run(t, Runtime(), string(runner), inputs)
	lines := gdscriptrun.Lines(out)
	var pass, pending int
	for _, l := range lines {
		switch {
		case strings.HasPrefix(l, "FAIL"):
			t.Error(l)
		case strings.HasPrefix(l, "PASS"):
			pass++
		case strings.HasPrefix(l, "PENDING"):
			pending++
		}
	}
	if len(lines) == 0 || !strings.HasPrefix(lines[len(lines)-1], "SUMMARY") {
		t.Fatalf("the runner did not finish:\n%s", out)
	}
	if pass < 198 {
		t.Errorf("only %d vectors passed; the foundation's operations hold more", pass)
	}
	t.Logf("%s (pending: the slots' operations)", lines[len(lines)-1])
}

// packetProbe is the probe main.gd for testdata/probe: it writes two Header
// values, reads every golden back and re-writes it, and reads three damaged
// packets, printing one line each.
const packetProbe = `extends SceneTree
const P = preload("res://Probe.gd")
const R = preload("res://schema_bit_reader.gd")

func hexline(tag: String, b: PackedByteArray) -> void:
	print(tag + " " + b.hex_encode())

func _init() -> void:
	var v := P.NewHeader()
	v.live = true
	v.a = 0xC3
	v.b = 0xBEEF
	v.c = 0xDEADBEEF
	v.e = -9223372036854775807
	hexline("live", P.EncodeHeader(v))
	var u := P.NewHeader()
	u.a = 1
	u.d = -2
	u.e = 0
	hexline("idle", P.EncodeHeader(u))
	for name in ["live", "idle"]:
		var b := FileAccess.get_file_as_bytes("res://inputs/" + name + ".bin")
		var got := P.DecodeHeader(b)
		if got == null:
			print(name + "-reread refused")
		else:
			hexline(name + "-reread", P.EncodeHeader(got))
			print("%s-fields %s %d %d %d %d %d" % [name, got.live, got.a, got.b, got.c, got.d, got.e])
		for cut in ["short", "trailing", "const"]:
			var d := b.duplicate()
			if cut == "short":
				d.resize(d.size() - 1)
			elif cut == "trailing":
				d.append(0)
			else:
				d[0] = 0xAC
			var r := R.new(d)
			var x := P.NewHeader()
			if P.ReadHeader(r, x):
				print("%s-%s accepted" % [name, cut])
			else:
				print("%s-%s refused %s" % [name, cut, r.reason])
	var bad := P.NewHeader()
	bad.a = 256
	print("write-overflow " + ("refused" if P.EncodeHeader(bad).is_empty() else "accepted"))
	quit(0)
`

// bitPacker is the test's independent oracle for the packet probe: the
// STANDARD's LSB-first bit packing, written out in Go.
type bitPacker struct {
	out  []byte
	bits int
}

func (p *bitPacker) put(v uint64, n int) {
	if n > 32 {
		p.put(v&0xFFFFFFFF, 32)
		p.put(v>>32, n-32)
		return
	}
	for i := 0; i < n; i++ {
		if p.bits%8 == 0 {
			p.out = append(p.out, 0)
		}
		if v>>uint(i)&1 == 1 {
			p.out[p.bits/8] |= 1 << uint(p.bits%8)
		}
		p.bits++
	}
}

func (p *bitPacker) align() {
	for p.bits%8 != 0 {
		p.put(0, 1)
	}
}

// TestGDScriptPacketFoundationProbe: the generated packet codec for the
// foundation's own constructs writes the oracle's bytes, reads them back to
// the same value, and refuses a short packet, a trailing byte and a wrong
// const by name.
func TestGDScriptPacketFoundationProbe(t *testing.T) {
	t.Parallel()
	files, err := Generate(unitFromDir(t, filepath.Join("testdata", "probe")))
	if err != nil {
		t.Fatal(err)
	}
	header := func(live bool, a, b uint64, c, d, e uint64) []byte {
		var p bitPacker
		p.put(0xAB, 8)
		if live {
			p.put(1, 1)
		} else {
			p.put(0, 1)
		}
		p.put(a, 8)
		p.put(0, 3)
		p.put(b, 16)
		if live {
			p.put(c, 32)
		} else {
			p.put(d, 64)
		}
		p.align()
		p.put(e, 64)
		return p.out
	}
	live := header(true, 0xC3, 0xBEEF, 0xDEADBEEF, 0, 0x8000000000000001)
	idle := header(false, 1, 0, 0, 0xFFFFFFFFFFFFFFFE, 0)
	out := gdscriptrun.Run(t, files, packetProbe, map[string][]byte{"live.bin": live, "idle.bin": idle})
	got := map[string]string{}
	for _, l := range gdscriptrun.Lines(out) {
		k, v, _ := strings.Cut(l, " ")
		got[k] = v
	}
	want := map[string]string{
		"live":           hex.EncodeToString(live),
		"idle":           hex.EncodeToString(idle),
		"live-reread":    hex.EncodeToString(live),
		"idle-reread":    hex.EncodeToString(idle),
		"live-fields":    "true 195 48879 3735928559 0 -9223372036854775807",
		"idle-fields":    "false 1 0 0 -2 0",
		"live-short":     "refused past_end",
		"idle-short":     "refused past_end",
		"live-trailing":  "refused trailing_data",
		"idle-trailing":  "refused trailing_data",
		"live-const":     "refused value_out_of_range",
		"idle-const":     "refused value_out_of_range",
		"write-overflow": "refused",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: got %q, want %q", k, got[k], w)
		}
	}
	if t.Failed() {
		t.Logf("probe output:\n%s", out)
	}
}

const tableProbe = `extends SceneTree
const T = preload("res://tprobeTables.gd")

func _init() -> void:
	var v := T.NewGauge()
	v.on = true
	v.level = 7
	v.count = 70000
	v.serial = -1
	var s = T.SaveGauge(v)
	print("save " + (s.value.hex_encode() if s.is_ok() else str(s)))
	print("empty " + T.SaveGauge(T.NewGauge()).value.hex_encode())
	for name in ["oracle", "newer"]:
		var b := FileAccess.get_file_as_bytes("res://inputs/" + name + ".bin")
		var rep := T._SchemaLoadReport.new()
		var l = T.LoadGauge(b, rep)
		if not l.is_ok():
			print(name + " " + str(l))
			continue
		var g = l.value
		print("%s %s %d %d %d unknown=%d resave=%s" % [name, g.on, g.level, g.count, g.serial, rep.unknown, T.SaveGauge(g).value.hex_encode()])
	var o := FileAccess.get_file_as_bytes("res://inputs/oracle.bin")
	var f := o.duplicate()
	f[0] = 2
	print("form2 " + str(T.LoadGauge(f)))
	var cut := o.duplicate()
	cut.resize(cut.size() - 1)
	print("cut " + str(T.LoadGauge(cut)))
	var big := T.NewGauge()
	big.level = 256
	print("overflow " + str(T.SaveGauge(big).status))
	quit(0)
`

// TestGDScriptTableFoundationProbe: the table module's Form-1 frame, over the
// foundation's own shapes, saves the Go engine's bytes (internal/tablewire),
// loads them back, steps over a newer writer's unknown field and counts it,
// and refuses an unknown form byte and a truncated file.
func TestGDScriptTableFoundationProbe(t *testing.T) {
	t.Parallel()
	u := unitFromDir(t, filepath.Join("testdata", "tprobe"))
	files, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	encode := func(dir, text string) []byte {
		uu := unitFromDir(t, filepath.Join("testdata", dir))
		m := tabletext.NewModel(uu)
		inst := m.New(uu.Tables["Gauge"])
		var rep tabletext.Report
		if !m.Read(inst, []byte(text), &rep) {
			t.Fatalf("the oracle refused %s", text)
		}
		b, err := tablewire.Encode(m, inst)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	oracle := encode("tprobe", `{"on": true, "level": 7, "count": 70000, "serial": "18446744073709551615"}`)
	empty := encode("tprobe", `{}`)
	newer := encode("tprobe2", `{"on": true, "level": 7, "extra": 9, "count": 70000, "serial": "18446744073709551615"}`)
	out := gdscriptrun.Run(t, files, tableProbe, map[string][]byte{"oracle.bin": oracle, "newer.bin": newer})
	got := map[string]string{}
	for _, l := range gdscriptrun.Lines(out) {
		k, v, _ := strings.Cut(l, " ")
		got[k] = v
	}
	o := hex.EncodeToString(oracle)
	want := map[string]string{
		"save":     o,
		"empty":    hex.EncodeToString(empty),
		"oracle":   "true 7 70000 -1 unknown=0 resave=" + o,
		"newer":    "true 7 70000 -1 unknown=1 resave=" + o,
		"form2":    "refused: form_unknown",
		"cut":      "refused: wire_damaged",
		"overflow": "2",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: got %q, want %q", k, got[k], w)
		}
	}
	if t.Failed() {
		t.Logf("probe output:\n%s", out)
	}
}
