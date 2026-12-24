package cpptable

import (
	"testing"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// TestCookEnumRefusedFullStorage: 255 variants fill the byte that stores
// them, so no ordinal is past them and the cook tests none (an always-false
// comparison is an error under -Wtype-limits). One variant fewer leaves an
// ordinal to refuse, and a deprecated variant is refused either way.
func TestCookEnumRefusedFullStorage(t *testing.T) {
	t.Parallel()
	enum := func(n int, deprecated ...int) *ir.Enum {
		e := &ir.Enum{Variants: make([]string, n), VariantDeprecated: make([]bool, n), Max: int64(n)}
		for _, d := range deprecated {
			e.VariantDeprecated[d-1] = true
		}
		return e
	}
	for _, c := range []struct {
		name string
		enum *ir.Enum
		want string
	}{
		{"room", enum(254), "uint64_t( v ) > 254"},
		{"full byte", enum(255), ""},
		{"full byte, one deprecated", enum(255, 7), "uint64_t( v ) == 7"},
		{"two bytes", enum(256), "uint64_t( v ) > 256"},
		{"full two bytes", enum(65535), ""},
	} {
		if got := cookEnumRefused(c.enum, "v"); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
