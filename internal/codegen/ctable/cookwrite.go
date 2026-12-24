package ctable

import (
	"fmt"
	"github.com/mas-bandwidth/schema/v3/ir"
	"slices"
	"strings"
)

// Cooks are canonical artifacts. Native record padding and byte order never
// enter the file: zero the complete output and store each declared piece.
const tableCookWriteRuntime = `
#ifndef SCHEMA_TABLE_COOK_WRITE_RUNTIME
#define SCHEMA_TABLE_COOK_WRITE_RUNTIME
struct TableNumbering;
typedef enum TableByteOrder { TableByteOrder_Little=1, TableByteOrder_Big=2 } TableByteOrder;
static SCHEMA_UNUSED void table_cook_put(uint8_t * at,uint64_t value,int width,int order)
{
    int i; for(i=0;i<width;i++) { at[i]=(uint8_t)(value >> (8*(order==TableByteOrder_Little ? i : width-1-i))); }
}
static SCHEMA_UNUSED void table_cook_put128(uint8_t * at,uint64_t lo,uint64_t hi,int order)
{
    table_cook_put(at,order==TableByteOrder_Little ? lo : hi,8,order);
    table_cook_put(at+8,order==TableByteOrder_Little ? hi : lo,8,order);
}
static SCHEMA_UNUSED void table_cook_bytes(uint8_t * at,const void * source,int64_t used,int64_t capacity)
{ if(used>0) { memcpy(at,source,(size_t)(used<capacity ? used : capacity)); } }
static SCHEMA_UNUSED void table_cook_header(uint8_t * raw,uint64_t version,int64_t bytes,int64_t count,int64_t align,int order)
{
    table_cook_put(raw,table_cook_magic,8,order); table_cook_put(raw+8,version,8,order);
    table_cook_put(raw+16,order==TableByteOrder_Big ? 2 : 1,8,order);
    table_cook_put(raw+24,(uint64_t)bytes,8,order); table_cook_put(raw+32,(uint64_t)count*16,8,order);
    table_cook_put(raw+40,(uint64_t)align,8,order);
}
#endif
`

const tableCookGraphRuntime = `
#ifndef SCHEMA_TABLE_COOK_GRAPH_RUNTIME
#define SCHEMA_TABLE_COOK_GRAPH_RUNTIME
static SCHEMA_UNUSED int table_cook_ref(TableNumbering * n,uint8_t * at,const TableRef * slot,int order)
{
    const void * pointee=table_ref_at(n->ctx,slot);
    uint64_t index=table_number_find(n,pointee);
    if(pointee!=NULL && index==0) { return 0; }
    table_cook_put(at,index ? n->entries[index-1].packed_offset-(uint64_t)(at-n->pack_base) : 0,8,order);
    return 1;
}
static SCHEMA_UNUSED int64_t table_cook_layout(TableNumbering * n,int64_t * alignment,int64_t * data_bytes)
{
    uint64_t i;
    int64_t total=0, align=8;
    for(i=0;i<n->count;i++) {
        TableNodeEntry * entry=&n->entries[i]; const TableNodeType * type=entry->type;
        int64_t size=type->size, node_align=type->alignment;
        if(type->blob) { size=8+(int64_t)((const TableBlob *)entry->value)->length+(type->blob==2); }
        else if(type->has_extent) {
            int64_t extent=0, extent_align=node_align>8 ? node_align : 8;
            if(!type->cook_extent(n,entry->value,NULL,NULL,&extent,TableByteOrder_Little) || size>INT64_MAX-(extent_align-1)) { return -1; }
            size=(size+extent_align-1)&~(extent_align-1); if(extent>INT64_MAX-size) { return -1; } size+=extent;
        }
        if(node_align<1 || total>INT64_MAX-(node_align-1)) { return -1; }
        total=(total+node_align-1)&~(node_align-1);
        entry->packed_offset=(uint64_t)total;
        if(size<0 || size>INT64_MAX-total) { return -1; } total+=size;
        if(node_align>align) { align=node_align; }
    }
    if(total>INT64_MAX-(align-1)) { return -1; } total=(total+align-1)&~(align-1);
    *alignment=align; *data_bytes=total;
    if(total>INT64_MAX-64 || n->count>(uint64_t)(INT64_MAX-64-total)/16) { return -1; }
    return 64+total+(int64_t)n->count*16;
}
static SCHEMA_UNUSED int64_t table_graph_cook(const TableCtx * ctx,const void * root,const TableNodeType * type,
    void * output,uint64_t capacity,int order,TableAllocator allocator,uint64_t version,int measure)
{
    TableNumbering n; int64_t result=-1,align=8,bytes=0,need; uint64_t i; uint8_t * raw=(uint8_t *)output;
    if(!table_number_walk(&n,ctx,root,type,allocator,1)) { table_number_dispose(&n); return -1; }
    need=table_cook_layout(&n,&align,&bytes); if(need<0) { goto done; }
    if(measure) { result=need; goto done; }
    if(raw==NULL || (uint64_t)need>capacity || (uint64_t)need>SIZE_MAX) { goto done; }
    memset(raw,0,(size_t)need); n.pack_base=raw+64;
    for(i=0;i<n.count;i++) {
        const TableNodeEntry * entry=&n.entries[i]; uint8_t * at=n.pack_base+entry->packed_offset;
        if(entry->type->blob) {
            const TableBlob * blob=(const TableBlob *)entry->value;
            table_cook_put(at,blob->length,4,order); table_cook_bytes(at+8,blob+1,blob->length,blob->length);
        } else {
            int64_t extent=0;
            if(!entry->type->cook_body(&n,at,entry->value,order)) { goto done; }
            if(entry->type->has_extent) {
                int64_t expected=0,extent_align=entry->type->alignment>8 ? entry->type->alignment : 8,record=(entry->type->size+extent_align-1)&~(extent_align-1);
                if(!entry->type->cook_extent(&n,entry->value,NULL,NULL,&expected,order) ||
                   !entry->type->cook_extent(&n,entry->value,at,at+record,&extent,order) || extent!=expected) { goto done; }
            }
        }
        table_cook_put(n.pack_base+bytes+i*16,entry->packed_offset,8,order);
        table_cook_put(n.pack_base+bytes+i*16+8,entry->type->id,8,order);
    }
    /* A failed body must never leave a recognizable cook header. */
    table_cook_header(raw,version,bytes,(int64_t)n.count,align,order); result=need;
done:
    table_number_dispose(&n); return result;
}
#ifdef SCHEMA_TABLE_UNBOUNDED_TEXT_RUNTIME
static SCHEMA_UNUSED int schema_table_cook_text_(TableNumbering * n,const TableRef * src,uint8_t * slot,uint8_t * extent,int64_t * at,int order)
{
    int32_t len=0; int64_t bytes; const char * text;
    if(src->value==0) { return 1; }
    text=schema_table_text_at_(n->ctx,src,&len);
    if(len<0) { return 0; }
    if(len==0) { return 1; }
    bytes=table_blob_storage((int64_t)len,1);
    if(bytes<0 || !table_extent_reserve(at,1,bytes,8)) { return 0; }
    if(slot!=NULL && extent!=NULL) {
        uint8_t * raw=extent+*at-bytes;
        table_cook_put(slot,(uint64_t)(raw-slot),8,order);
        table_cook_put(raw,(uint32_t)len,4,order);
        table_cook_bytes(raw+8,text,len,len);
    }
    return 1;
}
#endif
#endif
`

func cookAlignUp(v, a int64) int64 { return (v + a - 1) / a * a }
func (g *tableGen) hasCookExtent(st *ir.Struct) bool {
	return slices.ContainsFunc(st.Fields, g.cookFieldExtent)
}
func (g *tableGen) cookFieldExtent(f *ir.Field) bool {
	if f.IsList() || f.IsMap() || f.Type.TextUnbounded() {
		return true
	}
	if f.Type.Pointer {
		return false
	}
	switch ref := f.Type.Ref.(type) {
	case *ir.Struct:
		return g.hasCookExtent(ref)
	case *ir.Union:
		for _, v := range ref.Variants {
			if !v.Void() && g.cookFieldExtent(v.F) {
				return true
			}
		}
	}
	return false
}
func (g *tableGen) cookBodySignature(st *ir.Struct) string {
	return fmt.Sprintf("static SCHEMA_UNUSED int %s(struct TableNumbering * n,uint8_t * at,const void * storage,int order)", g.sym(st.Name, "body_pack"))
}
func (g *tableGen) cookExtentSignature(st *ir.Struct) string {
	return fmt.Sprintf("static SCHEMA_UNUSED int %s(TableNumbering * n,const void * storage,uint8_t * record,uint8_t * extent,int64_t * at,int order)", g.sym(st.Name, "extent_pack"))
}
func (g *tableGen) emitCookWriteDeclarations(members []*ir.Struct) {
	for _, st := range members {
		g.pf("%s;\n", g.cookBodySignature(st))
		if g.hasCookExtent(st) {
			g.pf("%s;\n", g.cookExtentSignature(st))
		}
	}
}
func (g *tableGen) emitCookWriteSurface(members []*ir.Struct) {
	for _, st := range members {
		g.pf("%s\n{\n    const %s * value=(const %s *)storage;\n    (void)n; (void)at; (void)value; (void)order;\n", g.cookBodySignature(st), st.Name, st.Name)
		step := 0
		for _, fl := range ir.RecordLayout(g.unit, st).Fields {
			g.cookField(fl.Field, "value->"+fl.Field.Name, fmt.Sprintf("at+%d", fl.Offset), fl.Offset, "    ", &step)
		}
		g.pf("    return 1;\n}\n")
		if g.hasCookExtent(st) {
			g.pf("%s\n{\n    const %s * value=(const %s *)storage;\n    (void)n; (void)value; (void)record; (void)extent; (void)at; (void)order;\n", g.cookExtentSignature(st), st.Name, st.Name)
			step = 0
			guards := tableGuardExprs(st)
			for _, fl := range ir.RecordLayout(g.unit, st).Fields {
				g.cookExtentField(fl.Field, guards[fl.Field.Name], "value->"+fl.Field.Name, fmt.Sprintf("(record!=NULL ? record+%d : NULL)", fl.Offset), "    ", &step)
			}
			g.pf("    return 1;\n}\n")
		}
		if !st.IsTable || st.IsMapEntry() || !st.CarriesForm("cook") {
			continue
		}
		if g.isVar(st.Name) {
			g.emitCookVariableRoot(st)
		} else {
			g.emitCookFixedRoot(st)
		}
	}
}

func (g *tableGen) cookField(f *ir.Field, src, at string, offset int64, ind string, step *int) {
	pieces := ir.FieldPieces(g.unit, f, offset)
	if len(pieces) == 0 {
		return
	}
	if f.Type.Optional {
		g.pf("%stable_cook_put(%s+%d,%s_present ? 1 : 0,1,order);\n", ind, at, pieces[len(pieces)-1].Offset-offset, src)
		if f.IsMap() || f.IsList() || f.Type.TextUnbounded() {
			return
		} // the slot is the extent writer's, and an absent one is already zero
		// AN ABSENT OPTIONAL'S PAYLOAD IS DEAD BYTES (docs/SPEC-TABLES.md §7.2;
		// docs/rulings.json fixed-dead-bytes-are-zero): zero on write whatever
		// the element's declared default is, so the payload is written only
		// when the field is present.
		g.pf("%sif(%s_present) {\n", ind, src)
		g.cookFieldPayload(f, src, at, offset, ind+"    ", step)
		g.pf("%s}\n", ind)
		return
	}
	g.cookFieldPayload(f, src, at, offset, ind, step)
}

func (g *tableGen) cookFieldPayload(f *ir.Field, src, at string, offset int64, ind string, step *int) {
	pieces := ir.FieldPieces(g.unit, f, offset)
	if f.IsMap() || f.IsList() || f.Type.TextUnbounded() {
		return
	} // zero until the extent writer places the array
	if f.Array != ir.ArrayNone {
		*step++
		i := fmt.Sprintf("cook_i%d", *step)
		elem := sequenceElement(f)
		// a counted array writes its live elements; a slot past the count is
		// DEAD BYTES and stays the zeroed extent's zero, and a pointer stored
		// there is never followed (docs/SPEC-TABLES.md §7.2;
		// docs/rulings.json fixed-dead-bytes-are-zero)
		count := fmt.Sprint(f.ArrayBound)
		if cArmMin(f) {
			// the cook is a writer too: a count below A is never produced,
			// a field or an arm, a debug assert in this leg (ruling R10). It
			// comes BEFORE the release-build guard below: C refuses a bad
			// write through its debug assert (SPEC §4.6, the ruling
			// `write-refusal`), and a guard that returned first would turn
			// the debug build's abort into a quiet failed cook
			g.writeCountBound(f, src+"_count", ind)
		}
		if f.Array == ir.ArrayCounted {
			g.pf("%sif(%s_count<%d || %s_count>%d) { return 0; }\n", ind, src, f.ArrayMin, src, f.ArrayBound)
			count = fmt.Sprintf("%s_count && %s<%d", src, i, f.ArrayBound)
		}
		stride := int64(0)
		if f.ArrayBound > 0 {
			stride = pieces[0].Size / f.ArrayBound
		}
		g.pf("%s{ int32_t %s; for(%s=0;%s<%s;%s++) {\n", ind, i, i, i, count, i)
		g.cookField(elem, src+"["+i+"]", fmt.Sprintf("%s+%s*%d", at, i, stride), 0, ind+"    ", step)
		g.pf("%s} }\n", ind)
		if f.Array == ir.ArrayCounted {
			g.pf("%stable_cook_put(%s+%d,(uint32_t)%s_count,4,order);\n", ind, at, pieces[1].Offset-offset, src)
		}
		return
	}
	if f.Type.Pointer {
		g.pf("%sif(!table_cook_ref(n,%s,&%s,order)) { return 0; }\n", ind, at, src)
		return
	}
	t := f.Type
	switch t.Kind {
	case ir.TString, ir.TBytes:
		g.pf("%stable_cook_bytes(%s,%s,%s_length,%d);\n", ind, at, src, src, pieces[0].Size)
		g.pf("%stable_cook_put(%s+%d,(uint32_t)%s_length,4,order);\n", ind, at, pieces[1].Offset-offset, src)
	case ir.TBool:
		g.pf("%stable_cook_put(%s,%s ? 1 : 0,1,order);\n", ind, at, src)
	case ir.TFloat32, ir.TFloat64:
		width := 32
		if t.Kind == ir.TFloat64 {
			width = 64
		}
		// A NaN OR AN INFINITY IS REFUSED, NEVER COOKED (docs/SPEC-TABLES.md §3.3)
		if f.HasFloatRange {
			// and A COMPRESSED FLOAT'S -0 IS COOKED AS +0 (§3.3;
			// docs/rulings.json fixed-compressed-negzero); a plain float's
			// -0 rides bit-exact below
			g.pf("%sif(!table_bits_finite%d(%s(%s))) { return 0; } table_cook_put(%s,%s(%s),%d,order);\n", ind, width, storedFloatBits(f, width == 64), src, at, storedFloatBits(f, width == 64), src, width/8)
			return
		}
		g.pf("%s{ uint%d_t bits; memcpy(&bits,&%s,%d); if(!table_bits_finite%d(bits)) { return 0; } table_cook_put(%s,bits,%d,order); }\n", ind, width, src, width/8, width, at, width/8)
	case ir.TInt, ir.TFixed:
		if t.Width == 128 {
			g.pf("%stable_cook_put128(%s,%s.lo,%s.hi,order);\n", ind, at, src, src)
		} else {
			g.pf("%stable_cook_put(%s,(uint64_t)%s,%d,order);\n", ind, at, src, t.Width/8)
		}
	case ir.TBits:
		width := 8
		if t.Width <= 32 {
			width = 4
		}
		g.pf("%stable_cook_put(%s,(uint64_t)%s,%d,order);\n", ind, at, src, width)
	case ir.TNamed:
		switch ref := t.Ref.(type) {
		case *ir.Enum:
			// an ordinal past the variant set or a deprecated variant is
			// refused (docs/SPEC.md §5.1 row 5; SPEC-TABLES §2.15, §7.6). C
			// is an assert leg: the refusal is schema_assert, live in a debug
			// build, and a release build carries no write-side check (the
			// ruling `write-refusal`, docs/rulings.json), as the C JSON
			// writer's deprecated check is
			if refused := cookEnumRefused(ref, src); refused != "" {
				g.pf("%sschema_assert(!(%s));\n", ind, refused)
			}
			g.pf("%stable_cook_put(%s,(uint64_t)%s,%d,order);\n", ind, at, src, ir.StorageBitsFor(ref.Max)/8)
		case *ir.Flags:
			g.pf("%stable_cook_put(%s,(uint64_t)%s,8,order);\n", ind, at, src)
		case *ir.Struct:
			g.pf("%sif(!%s(n,%s,&%s,order)) { return 0; }\n", ind, g.sym(ref.Name, "body_pack"), at, src)
		case *ir.Union:
			_, _, tag, offset := ir.UnionLayout(g.unit, ref)
			g.pf("%stable_cook_put(%s,(uint64_t)%s.type,%d,order);\n%sswitch(%s.type) {\n", ind, at, src, tag, ind, src)
			for _, v := range ref.Variants {
				if !v.Void() {
					g.pf("%scase %s: {\n", ind, enumConst(ref.Name+"Type", v.Name))
					g.cookField(v.F, armValue(src, v), fmt.Sprintf("%s+%d", at, offset), offset, ind+"    ", step)
					g.pf("%s    break; }\n", ind)
				}
			}
			g.pf("%sdefault: break;\n%s}\n", ind, ind)
		}
	}
}

func (g *tableGen) cookExtentField(f *ir.Field, guard, src, dst, ind string, step *int) {
	if !g.cookFieldExtent(f) {
		return
	}
	*step++
	label := fmt.Sprintf("cook_extent%d", *step)
	cond := guard
	if f.Type.Optional {
		present := src + "_present"
		if cond == "" {
			cond = present
		} else {
			cond = "(" + cond + ") && " + present
		}
	}
	if cond != "" {
		g.pf("%sint64_t %s_unreached=0; int64_t * %s_unreached_at=at;\n", ind, label, label)
		g.pf("%suint8_t * %s_slot=(%s) ? %s : NULL;\n", ind, label, cond, dst)
		g.pf("%sif(!(%s)) { at=&%s_unreached; }\n", ind, cond, label)
	} else {
		g.pf("%suint8_t * %s_slot=%s;\n", ind, label, dst)
	}
	dst = label + "_slot"
	switch {
	case f.Type.TextUnbounded():
		g.pf("%sif(!schema_table_cook_text_(n,&%s,%s,extent,at,order)) { return 0; }\n", ind, src, dst)
	case f.IsList() || f.IsMap():
		typ := g.sequenceType(f)
		elem := sequenceElement(f)
		g.pf("%s{ TableSequenceCursor %s=%s; int32_t %s_i; uint8_t * %s_array;\n", ind, label, g.sequenceCursor(f, "n", src), label, label)
		g.pf("%s  if(!%s.ok || !table_extent_reserve(at,%s.count,sizeof(%s),%d)) { return 0; }\n", ind, label, src, typ, g.sequenceAlign(f))
		g.pf("%s  %s_array=%s!=NULL ? extent+*at-(int64_t)%s.count*sizeof(%s) : NULL;\n", ind, label, dst, src, typ)
		g.pf("%s  if(%s_array!=NULL) { table_cook_put(%s,%s.count ? (uint64_t)(%s_array-(%s)) : 0,8,order); table_cook_put(%s+8,(uint32_t)%s.count,4,order); }\n", ind, label, dst, src, label, dst, dst, src)
		g.pf("%s  for(%s_i=0;%s_i<%s.count;%s_i++) {\n", ind, label, label, src, label)
		g.pf("%s    const %s * %s_in=(const %s *)table_sequence_next(&%s); if(%s_in==NULL) { return 0; }\n", ind, typ, label, typ, label, label)
		out := fmt.Sprintf("(%s_array!=NULL ? %s_array+%s_i*sizeof(%s) : NULL)", label, label, label, typ)
		g.pf("%s    if(%s_array!=NULL) {\n", ind, label)
		g.cookField(elem, "(*"+label+"_in)", out, 0, ind+"        ", step)
		g.pf("%s    }\n", ind)
		g.cookExtentField(elem, "", "(*"+label+"_in)", out, ind+"    ", step)
		g.pf("%s  }\n%s}\n", ind, ind)
	case f.Array != ir.ArrayNone:
		count := fmt.Sprint(f.ArrayBound)
		if f.Array == ir.ArrayCounted {
			count = src + "_count"
		}
		elem := sequenceElement(f)
		pieces := ir.FieldPieces(g.unit, f, 0)
		stride := int64(0)
		if f.ArrayBound > 0 {
			stride = pieces[0].Size / f.ArrayBound
		}
		g.pf("%s{ int32_t %s; for(%s=0;%s<%s && %s<%d;%s++) {\n", ind, label, label, label, count, label, f.ArrayBound, label)
		g.cookExtentField(elem, "", src+"["+label+"]", fmt.Sprintf("(%s!=NULL ? %s+%s*%d : NULL)", dst, dst, label, stride), ind+"    ", step)
		g.pf("%s}\n", ind)
		g.pf("%s}\n", ind)
	default:
		switch ref := f.Type.Ref.(type) {
		case *ir.Struct:
			g.pf("%sif(!%s(n,&%s,%s,extent,at,order)) { return 0; }\n", ind, g.sym(ref.Name, "extent_pack"), src, dst)
		case *ir.Union:
			_, _, _, offset := ir.UnionLayout(g.unit, ref)
			g.pf("%sswitch(%s.type) {\n", ind, src)
			for _, v := range ref.Variants {
				if !v.Void() && g.cookFieldExtent(v.F) {
					g.pf("%scase %s: {\n", ind, enumConst(ref.Name+"Type", v.Name))
					g.cookExtentField(v.F, "", armValue(src, v), fmt.Sprintf("(%s!=NULL ? %s+%d : NULL)", dst, dst, offset), ind+"    ", step)
					g.pf("%s    break; }\n", ind)
				}
			}
			g.pf("%sdefault: break;\n%s}\n", ind, ind)
		}
	}
	if cond != "" {
		g.pf("%sif(!(%s)) { at=%s_unreached_at; if(%s_unreached!=0) { return 0; } }\n", ind, cond, label, label)
	}
}

func (g *tableGen) emitCookFixedRoot(st *ir.Struct) {
	ml := ir.RecordLayout(g.unit, st)
	align := ir.RegionAlignOf(ir.CookNodeAlign(g.unit, st))
	bytes := cookAlignUp(ml.Size, align)
	need := 64 + bytes + 16
	g.pf("static SCHEMA_UNUSED int64_t %s(const %s * value) { (void)value; return %d; }\n", g.api(st.Name, "cook_measure"), st.Name, need)
	g.pf("static SCHEMA_UNUSED int %s(const %s * value,void * output,uint64_t capacity,TableByteOrder order)\n{\n    uint8_t * raw=(uint8_t *)output;\n    if(value==NULL || raw==NULL || capacity<%d) { return 0; }\n    memset(raw,0,%d);\n    if(!%s(NULL,raw+64,value,order)) { memset(raw,0,%d); return 0; } /* a NaN or an infinity writes no cook (§3.3) */\n", g.api(st.Name, "cook"), st.Name, need, need, g.sym(st.Name, "body_pack"), need)
	g.pf("    table_cook_put(raw+%d,UINT64_C(0x%016x),8,order);\n    table_cook_header(raw,%s,%d,1,%d,order); return 1;\n}\n", 64+bytes+8, ir.TableWireId(st.WireName()), buildVersionName(g.unit.Package), bytes, align)
}
func (g *tableGen) emitCookVariableRoot(st *ir.Struct) {
	g.pf("static SCHEMA_UNUSED int64_t %s(const TableCtx * ctx,const %s * value,TableAllocator allocator)\n{ return table_graph_cook(ctx,value,&%s,NULL,0,TableByteOrder_Little,allocator,%s,1); }\n", g.api(st.Name, "cook_measure_with_allocator"), st.Name, g.graphType(st.Name), buildVersionName(g.unit.Package))
	g.pf("static SCHEMA_UNUSED int %s(const TableCtx * ctx,const %s * value,void * output,uint64_t capacity,TableByteOrder order,TableAllocator allocator)\n{ return table_graph_cook(ctx,value,&%s,output,capacity,order,allocator,%s,0)>=0; }\n", g.api(st.Name, "cook_with_allocator"), st.Name, g.graphType(st.Name), buildVersionName(g.unit.Package))
	alloc := "ctx!=NULL && ctx->arena!=NULL ? ctx->arena->allocator : table_default_allocator()"
	g.pf("static SCHEMA_UNUSED int64_t %s(const TableCtx * ctx,const %s * value)\n{ return %s(ctx,value,%s); }\n", g.api(st.Name, "cook_measure"), st.Name, g.api(st.Name, "cook_measure_with_allocator"), alloc)
	g.pf("static SCHEMA_UNUSED int %s(const TableCtx * ctx,const %s * value,void * output,uint64_t capacity,TableByteOrder order)\n{ return %s(ctx,value,output,capacity,order,%s); }\n", g.api(st.Name, "cook"), st.Name, g.api(st.Name, "cook_with_allocator"), alloc)
}

// cookEnumRefused is the C condition under which a debug cook's
// schema_assert refuses an enum value: an ordinal past the variant set, or
// one marked `| deprecated` (docs/SPEC.md §5.1 row 5; docs/SPEC-TABLES.md
// §2.15, §7.6). It is "" when the enum refuses nothing: a variant set that
// fills its storage leaves no ordinal past it, and a comparison no value
// satisfies does not compile under -Wtype-limits.
func cookEnumRefused(e *ir.Enum, src string) string {
	var tests []string
	if bits := ir.StorageBitsFor(e.Max); bits == 64 || e.Max < 1<<bits-1 {
		tests = append(tests, fmt.Sprintf("(uint64_t)(%s) > %d", src, len(e.Variants)))
	}
	for i := range e.Variants {
		if i < len(e.VariantDeprecated) && e.VariantDeprecated[i] {
			tests = append(tests, fmt.Sprintf("(uint64_t)(%s) == %d", src, i+1))
		}
	}
	return strings.Join(tests, " || ")
}
