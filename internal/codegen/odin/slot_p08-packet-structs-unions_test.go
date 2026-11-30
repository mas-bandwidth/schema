package odin

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// TestSlot_Odin_P08PacketStructsUnions is the slot's card test. It emits the
// packet struct/union surface for the shared corpus (Wire.schema's collider
// shape and ArmDefaults.schema's defaulted union), compiles it beside the
// runtime, and drives the round-trip and refusal vectors under Odin's test
// runner.
func TestSlot_Odin_P08PacketStructsUnions(t *testing.T) {
	if !odinAvailable() {
		t.Skip("odin toolchain is not present")
	}
	t.Parallel()

	dir := t.TempDir()
	source, err := packetStructsUnionsSource(corpusUnit())
	if err != nil {
		t.Fatalf("emit: %v", err)
	}
	writeRuntime(t, dir)
	writeFile(t, dir, "generated.odin", source)
	writeFile(t, dir, "corpus_test.odin", corpusTestSource(t))
	Run(t, dir, ".")
}

// TestSlot_Odin_P08PacketStructsUnionsNegativeControl proves the union-tag
// refusal is live: a temp copy with the tag set one above the count refuses,
// and sabotaging the runtime's reject-never-clamp guard turns that refusal
// red, so the read must fail.
func TestSlot_Odin_P08PacketStructsUnionsNegativeControl(t *testing.T) {
	if !odinAvailable() {
		t.Skip("odin toolchain is not present")
	}
	t.Parallel()

	dir := t.TempDir()
	source, err := packetStructsUnionsSource(corpusUnit())
	if err != nil {
		t.Fatalf("emit: %v", err)
	}
	writeRuntime(t, dir)
	writeFile(t, dir, "generated.odin", source)
	writeFile(t, dir, "corpus_test.odin", refusalTestSource(t))

	// The clean read refuses a tag one above the count.
	Run(t, dir, ".")

	// Sabotage the runtime's reject-never-clamp guard: a tag above the count
	// now clamps instead of refusing, so the refusal assertion must fail.
	path := filepath.Join(dir, "packet.odin")
	packet, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const guard = "if offset > max - min do return 0, .Refused"
	if strings.Count(string(packet), guard) != 1 {
		t.Fatalf("get_ranged refusal guard is not unique")
	}
	sabotaged := strings.Replace(string(packet), guard, "if offset > max - min do offset = max - min", 1)
	if err := os.WriteFile(path, []byte(sabotaged), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runOdinRaw(dir, "."); err == nil {
		t.Fatal("sabotaged refusal still accepted a tag above the count")
	}
}

// corpusUnit is the hand-built unit for the p08 corpus: Wire.schema's
// ProbeCollider graph and ArmDefaults.schema's DefaultChoice graph, plus a
// small bool-gated branch for the untaken-side zero rule.
func corpusUnit() *ir.Unit {
	weapon := &ir.Enum{
		Name: "Weapon", Max: 15,
		Variants: []string{"Laser", "Missile", "Railgun", "Flak", "Beam", "Plasma",
			"Torpedo", "Mine", "Drone", "Swarm", "Pulse", "Lance", "Comet", "Quake", "Arc"},
	}

	probeRing := &ir.Struct{Name: "ProbeRing"}
	radius := plainField("radius", tInt(false, 16))
	probeRing.Fields = []*ir.Field{radius}
	probeRing.Items = []ir.Item{&ir.FieldItem{F: radius}}

	probeSlab := &ir.Struct{Name: "ProbeSlab"}
	width := rangedField("width", tInt(false, 8), 0, 100)
	height := plainField("height", tInt(false, 8))
	probeSlab.Fields = []*ir.Field{width, height}
	probeSlab.Items = []ir.Item{&ir.FieldItem{F: width}, &ir.FieldItem{F: height}}

	probeShape := &ir.Union{
		Name: "ProbeShape", Max: 2,
		Variants: []ir.UnionVariant{
			{Name: "ring", Type: "ProbeRing", Ref: probeRing, F: plainField("ring", tNamed("ProbeRing", probeRing))},
			{Name: "slab", Type: "ProbeSlab", Ref: probeSlab, F: plainField("slab", tNamed("ProbeSlab", probeSlab))},
		},
	}

	probeConfig := &ir.Struct{Name: "ProbeConfig"}
	retries := plainField("retries", tInt(true, 32))
	retries.HasDefault = true
	retries.DefInt = big.NewInt(-1)
	preferred := plainField("preferred", tNamed("Weapon", weapon))
	preferred.HasDefault = true
	preferred.DefVariant = "Railgun"
	probeConfig.Fields = []*ir.Field{retries, preferred}
	probeConfig.Items = []ir.Item{&ir.FieldItem{F: retries}, &ir.FieldItem{F: preferred}}

	armor := plainField("armor", tInt(false, 8))
	shapeF := plainField("shape", tNamed("ProbeShape", probeShape))
	backupF := plainField("backup", tNamed("ProbeShape", probeShape))
	extrasF := countedArray("extras", tNamed("ProbeShape", probeShape), 2)
	probeCollider := &ir.Struct{
		Name:   "ProbeCollider",
		Fields: []*ir.Field{armor, shapeF, backupF, extrasF},
		Items:  []ir.Item{&ir.FieldItem{F: armor}, &ir.FieldItem{F: shapeF}, &ir.FieldItem{F: backupF}, &ir.FieldItem{F: extrasF}},
	}

	entriesF := countedArray("entries", tNamed("ProbeConfig", probeConfig), 2)
	markerF := rangedField("marker", tInt(false, 8), 0, 7)
	defaultArm := &ir.Struct{
		Name:   "DefaultArm",
		Fields: []*ir.Field{entriesF, markerF},
		Items:  []ir.Item{&ir.FieldItem{F: entriesF}, &ir.FieldItem{F: markerF}},
	}

	defaultChoice := &ir.Union{
		Name: "DefaultChoice", Max: 2,
		Variants: []ir.UnionVariant{
			{Name: "first", Type: "DefaultArm", Ref: defaultArm, F: plainField("first", tNamed("DefaultArm", defaultArm))},
			{Name: "second", Type: "DefaultArm", Ref: defaultArm, F: plainField("second", tNamed("DefaultArm", defaultArm))},
		},
	}

	choiceF := plainField("choice", tNamed("DefaultChoice", defaultChoice))
	defaultChoicePacket := &ir.Struct{
		Name:   "DefaultChoicePacket",
		Fields: []*ir.Field{choiceF},
		Items:  []ir.Item{&ir.FieldItem{F: choiceF}},
	}

	flagF := plainField("flag", ir.FieldType{Kind: ir.TBool})
	aF := plainField("a", tInt(false, 16))
	bF := plainField("b", tInt(false, 32))
	branch := &ir.Branch{Cond: "flag", Then: []ir.Item{&ir.FieldItem{F: aF}}, Else: []ir.Item{&ir.FieldItem{F: bF}}}
	branchProbe := &ir.Struct{
		Name:   "BranchProbe",
		Fields: []*ir.Field{flagF, aF, bF},
		Items:  []ir.Item{&ir.FieldItem{F: flagF}, branch},
	}

	return &ir.Unit{
		Package: "example",
		Structs: map[string]*ir.Struct{
			"ProbeRing":           probeRing,
			"ProbeSlab":           probeSlab,
			"ProbeConfig":         probeConfig,
			"ProbeCollider":       probeCollider,
			"DefaultArm":          defaultArm,
			"DefaultChoicePacket": defaultChoicePacket,
			"BranchProbe":         branchProbe,
		},
		Unions: map[string]*ir.Union{
			"ProbeShape":    probeShape,
			"DefaultChoice": defaultChoice,
		},
		Enums: map[string]*ir.Enum{"Weapon": weapon},
	}
}

func tInt(signed bool, width int) ir.FieldType {
	return ir.FieldType{Kind: ir.TInt, Signed: signed, Width: width}
}

func tNamed(name string, ref ir.Decl) ir.FieldType {
	return ir.FieldType{Kind: ir.TNamed, Name: name, Ref: ref}
}

func plainField(name string, ft ir.FieldType) *ir.Field {
	return &ir.Field{Name: name, Type: ft}
}

func rangedField(name string, ft ir.FieldType, min, max int64) *ir.Field {
	f := plainField(name, ft)
	f.HasIntRange = true
	f.IntMin = big.NewInt(min)
	f.IntMax = big.NewInt(max)
	return f
}

func countedArray(name string, ft ir.FieldType, bound int64) *ir.Field {
	f := plainField(name, ft)
	f.Array = ir.ArrayCounted
	f.ArrayBound = bound
	f.ArrayMin = 0
	return f
}

// corpusTestSource is the Odin @(test) driver for the positive vectors.
func corpusTestSource(t *testing.T) string {
	t.Helper()
	wire := probecolliderWire(t)
	var b strings.Builder
	b.WriteString("package schema_runtime\n\n")
	b.WriteString("import \"core:testing\"\n\n")
	fmt.Fprintf(&b, "probecollider_wire := [%d]u8{%s}\n\n", len(wire), byteArrayLiteral(wire))

	b.WriteString(`@(test)
p08_runtime_surface :: proc(t: ^testing.T) {
	testing.expect(t, run_p08() == .None)
}

@(test)
p08_probecollider_round_trip :: proc(t: ^testing.T) {
	r := Read_Stream{ data = probecollider_wire[:], num_bytes = len(probecollider_wire) }
	v := new_probe_collider()
	err := read_probe_collider(&r, &v)
	testing.expect(t, err == .None)
	if err != .None do return
	testing.expect(t, v.armor == 7)
	testing.expect(t, v.shape.type == .Slab)
	testing.expect(t, v.shape.slab.width == 42)
	testing.expect(t, v.shape.slab.height == 9)
	testing.expect(t, v.backup.type == .None)
	testing.expect(t, v.extras_count == 1)
	testing.expect(t, v.extras[0].type == .Ring)
	testing.expect(t, v.extras[0].ring.radius == 777)
	testing.expect(t, stream_end(&r) == .None)

	buf: [8]u8
	w := write_stream_init(buf[:])
	write_probe_collider(&w, &v)
	flush_writer(&w)
	testing.expect(t, bytes_written(&w) == len(probecollider_wire))
	for i in 0..<len(probecollider_wire) do testing.expect(t, buf[i] == probecollider_wire[i])
}

@(test)
p08_arm_defaults :: proc(t: ^testing.T) {
	buf: [2]u8
	w := write_stream_init(buf[:])
	v := new_default_choice()
	v.type = .First
	v.first = new_default_arm()
	v.first.marker = 5
	write_default_choice(&w, &v)
	flush_writer(&w)
	testing.expect(t, bytes_written(&w) == 1)
	testing.expect(t, buf[0] == 0x51)

	out := new_default_choice()
	out.type = .Second
	out.second.entries_count = 1
	out.second.marker = 3
	r := Read_Stream{ data = buf[:], num_bytes = bytes_written(&w) }
	err := read_default_choice(&r, &out)
	testing.expect(t, err == .None)
	testing.expect(t, out.type == .First)
	testing.expect(t, out.first.entries_count == 0)
	testing.expect(t, out.first.marker == 5)
	for i in 0..<2 {
		testing.expect(t, out.first.entries[i].retries == -1)
		testing.expect(t, out.first.entries[i].preferred == .Railgun)
	}
	testing.expect(t, out.second.entries_count == 1)
	testing.expect(t, out.second.marker == 3)
}

@(test)
p08_branch_zeroes_untaken_side :: proc(t: ^testing.T) {
	buf: [8]u8
	w := write_stream_init(buf[:])
	v := BranchProbe{ flag = false, b = 0xdead_beef }
	write_branch_probe(&w, &v)
	flush_writer(&w)

	out := BranchProbe{ flag = true, a = 0xffff, b = 0 }
	r := Read_Stream{ data = buf[:], num_bytes = bytes_written(&w) }
	err := read_branch_probe(&r, &out)
	testing.expect(t, err == .None)
	testing.expect(t, out.flag == false)
	testing.expect(t, out.b == 0xdead_beef)
	testing.expect(t, out.a == 0)
}

@(test)
p08_refuse_tag_above_count :: proc(t: ^testing.T) {
	corrupt := probecollider_wire
	corrupt[1] |= 0x03
	v := new_probe_collider()
	r := Read_Stream{ data = corrupt[:], num_bytes = len(corrupt) }
	err := read_probe_collider(&r, &v)
	testing.expect(t, err == .Refused)
}
`)
	return b.String()
}

// refusalTestSource is the minimal Odin driver for the negative control: it
// asserts the tag-above-count read refuses.
func refusalTestSource(t *testing.T) string {
	t.Helper()
	wire := probecolliderWire(t)
	var b strings.Builder
	b.WriteString("package schema_runtime\n\n")
	b.WriteString("import \"core:testing\"\n\n")
	fmt.Fprintf(&b, "probecollider_wire := [%d]u8{%s}\n\n", len(wire), byteArrayLiteral(wire))
	b.WriteString(`@(test)
p08_refuse_tag_above_count :: proc(t: ^testing.T) {
	corrupt := probecollider_wire
	corrupt[1] |= 0x03
	v := new_probe_collider()
	r := Read_Stream{ data = corrupt[:], num_bytes = len(corrupt) }
	err := read_probe_collider(&r, &v)
	testing.expect(t, err == .Refused)
}
`)
	return b.String()
}

func probecolliderWire(t *testing.T) []byte {
	t.Helper()
	path := filepath.Join(repoRoot(t), "testdata", "wire", "probecollider.bin")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read probecollider.bin: %v", err)
	}
	return data
}

func byteArrayLiteral(data []byte) string {
	parts := make([]string, len(data))
	for i, b := range data {
		parts[i] = fmt.Sprintf("0x%02x", b)
	}
	return strings.Join(parts, ", ")
}

// writeRuntime copies every Odin runtime file into dir, so the generated
// surface compiles as one schema_runtime package beside the codec.
func writeRuntime(t *testing.T, dir string) {
	t.Helper()
	src := filepath.Join(repoRoot(t), "internal", "codegen", "odin", "runtime")
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatalf("read runtime: %v", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".odin") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			t.Fatalf("read runtime %s: %v", e.Name(), err)
		}
		writeFile(t, dir, e.Name(), string(data))
	}
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

// odinAvailable reports whether the pinned Odin toolchain resolves under the
// SDK environment the Run helper sources.
func odinAvailable() bool {
	cmd := exec.Command("sh", "-c", `. "$HOME/sdk/env.sh" 2>/dev/null; command -v odin`)
	return cmd.Run() == nil
}

// runOdinRaw runs `odin test <args>` in dir and returns the combined output
// and the command's error, without failing the test.
func runOdinRaw(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	script := ". \"$HOME/sdk/env.sh\" 2>/dev/null; exec odin \"$@\""
	full := append([]string{"test"}, args...)
	cmd := exec.CommandContext(ctx, "sh", append([]string{"-c", script, "odin"}, full...)...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod above the working directory")
		}
		dir = parent
	}
}
