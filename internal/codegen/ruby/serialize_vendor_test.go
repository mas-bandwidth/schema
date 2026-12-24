package ruby

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/ruby/rubyrun"
)

// checkSerializeRelease holds the pin to a RELEASE of serialize.rb: the tag and
// the commit it names are make/ruby-serialize.mk's SERIALIZE_RB_PIN and
// SERIALIZE_RB_COMMIT, the only ones make vendor-serialize-ruby copies from. It
// returns every breach.
func checkSerializeRelease(pin []byte, tag, commit string) []string {
	var bad []string
	if !strings.HasPrefix(tag, "v") || len(commit) != 40 {
		bad = append(bad, fmt.Sprintf("make/ruby-serialize.mk: SERIALIZE_RB_PIN %q is not a release tag or SERIALIZE_RB_COMMIT %q is not a full commit", tag, commit))
	}
	for _, want := range []string{"# tag " + tag, "# commit " + commit} {
		if !strings.Contains(string(pin), want+"\n") {
			bad = append(bad, fmt.Sprintf("SERIALIZE_PIN does not carry %q from make/ruby-serialize.mk; rewrite it with make vendor-serialize-ruby", want))
		}
	}
	return bad
}

// makeVar reads one `NAME := value` line of make/ruby-serialize.mk.
func makeVar(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "make", "ruby-serialize.mk"))
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		if f := strings.Fields(line); len(f) == 3 && f[0] == name && f[1] == ":=" {
			return f[2]
		}
	}
	t.Fatalf("make/ruby-serialize.mk has no %s := line", name)
	return ""
}

// checkSerializePin holds dir to pin: every sha256 line in pin matches the file
// of that name, and no unlisted serialize .rb
// file is in dir.
func checkSerializePin(pin []byte, dir string) []string {
	var bad []string
	listed := map[string]bool{}
	for line := range strings.SplitSeq(string(pin), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) != 3 || f[0] != "sha256" {
			bad = append(bad, fmt.Sprintf("SERIALIZE_PIN: unrecognized line %q", line))
			continue
		}
		sum, name := f[1], f[2]
		listed[name] = true
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			bad = append(bad, fmt.Sprintf("%s: %v", filepath.Join(dir, name), err))
			continue
		}
		got := sha256.Sum256(b)
		if hex.EncodeToString(got[:]) != sum {
			bad = append(bad, fmt.Sprintf("%s has sha256 %s, the pin says %s", filepath.Join(dir, name), hex.EncodeToString(got[:]), sum))
		}
	}
	if len(listed) == 0 {
		bad = append(bad, "SERIALIZE_PIN lists no files")
	}
	sub := filepath.Join(dir, "serialize")
	if _, err := os.Stat(sub); err == nil {
		_ = filepath.WalkDir(sub, func(p string, d fs.DirEntry, werr error) error {
			if werr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".rb") {
				return werr
			}
			rel, rerr := filepath.Rel(dir, p)
			if rerr != nil {
				return rerr
			}
			rel = filepath.ToSlash(rel)
			if !listed[rel] {
				bad = append(bad, fmt.Sprintf("%s is present but the pin does not list it", rel))
			}
			return nil
		})
	}
	return bad
}

const vendoredProbe = `# frozen_string_literal: true

require_relative "serialize"

w = Serialize::WriteStream.new(8)
raise "int write" unless w.serialize_int(Serialize::Ref.new(7), 0, 7)
w.flush
puts w.data.unpack1("H*")
r = Serialize::ReadStream.new(w.data)
v = Serialize::Ref.new(0)
raise(r.refusal || "int read") unless r.serialize_int(v, 0, 7)
puts v.value

w = Serialize::WriteStream.new(8)
raise "float write" unless w.serialize_float(Serialize::Ref.new(Math::PI))
w.flush
puts w.data.unpack1("H*")
r = Serialize::ReadStream.new(w.data)
f = Serialize::Ref.new(0.0)
raise(r.refusal || "float read") unless r.serialize_float(f)
puts format("%.9g", f.value)
`

// TestVendoredRubySerializeIsThePin holds runtime/serialize.rb and
// runtime/serialize/core.rb to runtime/SERIALIZE_PIN and that pin to
// the release make/ruby-serialize.mk names (make vendor-serialize-ruby writes
// both), then loads the vendored copy under
// both pinned interpreters and round-trips one serialize_int and one
// serialize_float.
func TestVendoredRubySerializeIsThePin(t *testing.T) {
	t.Parallel()
	pin, err := os.ReadFile("runtime/SERIALIZE_PIN")
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range checkSerializePin(pin, "runtime") {
		t.Error(b)
	}
	for _, b := range checkSerializeRelease(pin, makeVar(t, "SERIALIZE_RB_PIN"), makeVar(t, "SERIALIZE_RB_COMMIT")) {
		t.Error(b)
	}
	raw := RawSerializeRuntime()
	want := "07\n7\ndb0f4940\n3.14159274\n"
	for _, run := range []func(testing.TB, string, string, map[string][]byte) []byte{rubyrun.Run, rubyrun.RunFloor} {
		dir := t.TempDir()
		writeTree(t, dir, raw)
		if got := string(run(t, dir, "main.rb", map[string][]byte{"main.rb": []byte(vendoredProbe)})); got != want {
			t.Errorf("the vendored serialize.rb printed\n%s\nwant\n%s", got, want)
		}
	}
}

// TestVendoredRubySerializePinGoesRed is the pin's negative control: a copy of
// the vendored directory with one byte of serialize/core.rb changed, and a copy
// with an unlisted module beside it, each break the pin by name, and so does a
// pin that names another tag or commit.
func TestVendoredRubySerializePinGoesRed(t *testing.T) {
	t.Parallel()
	pin, err := os.ReadFile("runtime/SERIALIZE_PIN")
	if err != nil {
		t.Fatal(err)
	}
	copyDir := func(t *testing.T) string {
		dir := t.TempDir()
		for rel, b := range RawSerializeRuntime() {
			p := filepath.Join(dir, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	t.Run("a changed byte", func(t *testing.T) {
		dir := copyDir(t)
		p := filepath.Join(dir, "serialize", "core.rb")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		b[len(b)-2] ^= 1
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
		bad := checkSerializePin(pin, dir)
		if len(bad) != 1 || !strings.Contains(bad[0], "core.rb has sha256") {
			t.Fatalf("a changed core.rb: the pin reported %q, want one breach naming core.rb", bad)
		}
	})
	t.Run("an unlisted module", func(t *testing.T) {
		dir := copyDir(t)
		p := filepath.Join(dir, "serialize", "extra.rb")
		if err := os.WriteFile(p, []byte("x = 1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		bad := checkSerializePin(pin, dir)
		if len(bad) != 1 || !strings.Contains(bad[0], "serialize/extra.rb is present but the pin does not list it") {
			t.Fatalf("an unlisted module: the pin reported %q, want one breach naming serialize/extra.rb", bad)
		}
	})
	t.Run("another release", func(t *testing.T) {
		tag, commit := makeVar(t, "SERIALIZE_RB_PIN"), makeVar(t, "SERIALIZE_RB_COMMIT")
		for _, tc := range []struct{ tag, commit, want string }{
			{"v0.0.1", commit, `"# tag v0.0.1"`},
			{tag, strings.Repeat("0", 40), `"# commit ` + strings.Repeat("0", 40) + `"`},
		} {
			bad := checkSerializeRelease(pin, tc.tag, tc.commit)
			if len(bad) != 1 || !strings.Contains(bad[0], tc.want) {
				t.Errorf("%s at %s: the pin reported %q, want one breach naming %s", tc.tag, tc.commit, bad, tc.want)
			}
		}
	})
}
