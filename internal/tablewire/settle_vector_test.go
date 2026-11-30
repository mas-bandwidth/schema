package tablewire_test

import (
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/check"
	"github.com/mas-bandwidth/schema/v3/internal/parser"
	"github.com/mas-bandwidth/schema/v3/internal/tabletext"
	"github.com/mas-bandwidth/schema/v3/internal/tablewire"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// TestTypeHeldEnumExtentReloadShifts pins the current reference behaviour.
// A type a table reaches may spell a positional enum-extent array. That
// spelling compiles, the array stays kind 14, and after a middle insert the
// stored value stays at the old ordinal. Refusing this spelling later
// changes the pin.
func TestTypeHeldEnumExtentReloadShifts(t *testing.T) {
	const v1 = `package settle

enum E { A, B }

type Inner
{
    slot [E.Max]uint8
}

table T
{
    body Inner
}
`
	const v2 = `package settle

enum E { A, Mid, B }

type Inner
{
    slot [E.Max]uint8
}

table T
{
    body Inner
}
`
	m1 := settleModel(t, v1)
	slot := m1.Unit.Structs["Inner"].Fields[0]
	if slot.Array != ir.ArrayFixed || slot.ArrayBound != 2 || slot.KeyEnum != "" {
		t.Fatalf("slot resolved as array=%v bound=%d key=%q", slot.Array, slot.ArrayBound, slot.KeyEnum)
	}
	if got := ir.TableFieldKind(slot); got != ir.TableKindArray {
		t.Fatalf("slot kind %d", got)
	}
	body := m1.Unit.Tables["T"].Fields[0]
	if got := ir.TableFieldKind(body); got != ir.TableKindTable {
		t.Fatalf("holder kind %d", got)
	}

	m2 := settleModel(t, v2)
	slot2 := m2.Unit.Structs["Inner"].Fields[0]
	if slot2.Array != ir.ArrayFixed || slot2.ArrayBound != 3 || slot2.KeyEnum != "" {
		t.Fatalf("reloaded slot resolved as array=%v bound=%d key=%q", slot2.Array, slot2.ArrayBound, slot2.KeyEnum)
	}
	if got := ir.TableFieldKind(slot2); got != ir.TableKindArray {
		t.Fatalf("reloaded slot kind %d", got)
	}

	inst := m1.New(m1.Lookup("T"))
	var placed tabletext.Report
	if !m1.Read(inst, []byte(`{"body":{"slot":[0,2]}}`), &placed) || !placed.Silent() {
		t.Fatalf("place: %+v", placed)
	}
	wire, err := tablewire.Encode(m1, inst)
	if err != nil {
		t.Fatal(err)
	}
	back := m2.New(m2.Lookup("T"))
	var report tabletext.Report
	ok, err := tablewire.Decode(m2, back, wire, &report)
	if !ok || err != nil || report.Refused {
		t.Fatalf("reload ok=%v err=%v report=%+v", ok, err, report)
	}
	out, err := m2.Write(back)
	if err != nil {
		t.Fatal(err)
	}
	flat := strings.Join(strings.Fields(string(out)), "")
	if !strings.Contains(flat, `"slot":[0,2,0]`) {
		t.Fatalf("reloaded text = %s", out)
	}
}

func settleModel(t *testing.T, src string) *tabletext.Model {
	t.Helper()
	f, perrs := parser.Parse("S.schema", []byte(src))
	if len(perrs) > 0 {
		t.Fatalf("parse: %v", perrs[0])
	}
	u, cerrs := check.Unit([]check.SourceFile{{
		Path: "S.schema", Name: "S.schema", Base: "S", Bytes: []byte(src), AST: f,
	}})
	if len(cerrs) > 0 {
		t.Fatalf("check: %v", cerrs[0])
	}
	return tabletext.NewModel(u)
}
