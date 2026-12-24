package javatable

import (
	"fmt"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// tableCookWriteSource is the shared Java writer. It uses the same generated
// layout descriptors as Open, and reflects over the generated Value classes
// only on the cold producer path (docs/SPEC-TABLES.md §7.6).
func tableCookWriteSource(u *ir.Unit, ck *cookUnit) string {
	var b strings.Builder
	b.WriteString(strings.ReplaceAll(tableCookWriteRuntime, "/*REGION_ALIGN*/8L", fmt.Sprintf("%dL", ir.TableRegionAlign(u))))
	b.WriteString("    private static TableCookInfo info(long id) {\n")
	for _, name := range ck.order {
		st := u.Tables[name]
		if st == nil {
			continue
		}
		fmt.Fprintf(&b, "        if (id == 0x%016xL) { return %sRow.cookInfo(); }\n", ir.TableWireId(st.WireName()), name)
	}
	b.WriteString("        return null;\n    }\n}\n")
	return b.String()
}

const tableCookWriteRuntime = `// The measured cook producer (docs/SPEC-TABLES.md §7.6). Numbering follows
// declaration order through generated descriptors, including by-value records
// and pointer edges. A failed plan touches no byte of the caller's buffer.
public final class TableCookWrite {
    private TableCookWrite() {}
    public static final int LITTLE = 1;
    public static final int BIG = 2;
    private static final long STRING_ID = 0x704be0d8faaffc58L;
    private static final long BYTES_ID = 0x2f2ec0474f1c4fe4L;

    private static final class Node {
        final java.lang.Object value;
        final TableCookInfo info;
        final byte[] blob;
        final boolean text;
        final long id;
        long offset;
        boolean open; // its descent is in progress: a reference to it is a cycle
        long extent; // a record's node extent: its lists' and maps' arrays (§7.6)
        Node(java.lang.Object value, TableCookInfo info) {
            this.value = value; this.info = info; this.blob = null;
            this.text = false; this.id = info.typeId;
        }
        Node(java.lang.Object value, byte[] blob, boolean text) {
            this.value = value; this.info = null; this.blob = blob;
            this.text = text; this.id = text ? STRING_ID : BYTES_ID;
        }
        long size() {
            if (info == null) { return 8L + blob.length + (text ? 1 : 0); }
            // a record that holds a list or a map is its storage rounded to the
            // region's floor of eight, then its extent (§7.6)
            return info.hasExtent ? extentStart(info) + extent : info.size;
        }
        // a record node starts at the greater of its record's alignment and every
        // element's its extent can hold, a blob at eight, its header's
        long align() { return info != null ? java.lang.Math.max(info.align, info.extentAlign) : 8; }
    }

    public static final class Plan {
        private final java.util.ArrayList<Node> nodes = new java.util.ArrayList<>();
        private final java.util.IdentityHashMap<java.lang.Object, Node> index = new java.util.IdentityHashMap<>();
        private java.lang.Object[] slotHolders = new java.lang.Object[16];
        private TableCookFieldInfo[] slotFields = new TableCookFieldInfo[16];
        private Node[] slotNodes = new Node[16];
        private int slotCount;
        public long total;
        /**
         * the first enum slot the plan found holding an ordinal it may not cook, as
         * "<field>=<ordinal>"; null when there is none. write asserts it.
         */
        java.lang.String unwritable;
        private long dataLength;
        private long alignment;

        static int slotHash(java.lang.Object holder, TableCookFieldInfo f) {
            int h = java.lang.System.identityHashCode(holder) * 31 + java.lang.System.identityHashCode(f);
            return h ^ (h >>> 16);
        }

        Node slotNode(java.lang.Object holder, TableCookFieldInfo f) {
            int mask = slotHolders.length - 1;
            int idx = slotHash(holder, f) & mask;
            while (slotHolders[idx] != null) {
                if (slotHolders[idx] == holder && slotFields[idx] == f) {
                    return slotNodes[idx];
                }
                idx = (idx + 1) & mask;
            }
            return null;
        }

        void putSlotNode(java.lang.Object holder, TableCookFieldInfo f, Node n) {
            if (slotCount * 2 >= slotHolders.length) {
                rehashSlots(slotHolders.length * 2);
            }
            int mask = slotHolders.length - 1;
            int idx = slotHash(holder, f) & mask;
            while (slotHolders[idx] != null) {
                if (slotHolders[idx] == holder && slotFields[idx] == f) {
                    slotNodes[idx] = n;
                    return;
                }
                idx = (idx + 1) & mask;
            }
            slotHolders[idx] = holder;
            slotFields[idx] = f;
            slotNodes[idx] = n;
            slotCount++;
        }

        void rehashSlots(int cap) {
            java.lang.Object[] oldH = slotHolders;
            TableCookFieldInfo[] oldF = slotFields;
            Node[] oldN = slotNodes;
            slotHolders = new java.lang.Object[cap];
            slotFields = new TableCookFieldInfo[cap];
            slotNodes = new Node[cap];
            int mask = cap - 1;
            for (int i = 0; i < oldH.length; i++) {
                if (oldH[i] == null) {
                    continue;
                }
                int idx = slotHash(oldH[i], oldF[i]) & mask;
                while (slotHolders[idx] != null) {
                    idx = (idx + 1) & mask;
                }
                slotHolders[idx] = oldH[i];
                slotFields[idx] = oldF[i];
                slotNodes[idx] = oldN[i];
            }
        }
    }

    private static final long FLOOR = 8; // the region's alignment floor (§7.1)
    private static final long REGION_ALIGN = /*REGION_ALIGN*/8L;

    // where a node's extent begins: its record's size rounded to the greater of
    // the floor and every element alignment its types can hold (§7.6)
    private static long extentStart(TableCookInfo info) {
        return aligned(info.size, java.lang.Math.max(FLOOR, info.extentAlign));
    }

    private static long aligned(long n, long a) {
        if (n < 0 || a <= 0 || (a & (a - 1)) != 0 || n > java.lang.Long.MAX_VALUE - (a - 1)) {
            throw new java.lang.IllegalArgumentException("invalid cook extent");
        }
        return (n + a - 1) & -a;
    }

    private static java.lang.Object field(java.lang.Object value, java.lang.String name) throws java.lang.ReflectiveOperationException {
        if (value == null) { throw new java.lang.IllegalArgumentException("null record"); }
        return value.getClass().getField(name).get(value);
    }

    private static int count(java.lang.Object value, TableCookFieldInfo f, java.lang.Object source)
            throws java.lang.ReflectiveOperationException {
        if (source == null) { throw new java.lang.IllegalArgumentException("null array"); }
        if (f.countOffset < 0) { return f.arrayBound; }
        try {
            return ((java.lang.Number) field(value, f.sourceName + "Count")).intValue();
        } catch (java.lang.NoSuchFieldException ignored) {
            if (source instanceof java.util.List<?>) { return ((java.util.List<?>) source).size(); }
            throw ignored;
        }
    }

    private static java.lang.Object element(java.lang.Object source, int i) {
        if (source instanceof java.util.List<?>) { return ((java.util.List<?>) source).get(i); }
        return java.lang.reflect.Array.get(source, i);
    }

    private static int length(java.lang.Object source) {
        if (source instanceof java.util.List<?>) { return ((java.util.List<?>) source).size(); }
        return java.lang.reflect.Array.getLength(source);
    }

    // §7.6 numbering: first visit owns the node; a repeated edge reuses it.
    private static void add(Plan p, java.lang.Object value, TableCookInfo info) throws java.lang.ReflectiveOperationException {
        if (value == null) { return; }
        Node seen = p.index.get(value);
        if (seen != null) {
            // a reference to a node whose descent is still open closes a cycle (SPEC-TABLES.md §7.6)
            if (seen.open) { throw new DataCycle(); }
            return;
        }
        Node n;
        if (info != null) {
            n = new Node(value, info);
        } else if (value instanceof java.lang.String) {
            n = new Node(value, ((java.lang.String) value).getBytes(java.nio.charset.StandardCharsets.UTF_8), true);
        } else if (value instanceof byte[]) {
            n = new Node(value, (byte[]) value, false);
        } else {
            throw new java.lang.IllegalArgumentException("unknown pointer target");
        }
        p.index.put(value, n);
        p.nodes.add(n);
        if (info != null) {
            n.open = true;
            discover(p, value, info);
            n.open = false;
        }
    }

    private static void discover(Plan p, java.lang.Object value, TableCookInfo info)
            throws java.lang.ReflectiveOperationException {
        for (TableCookFieldInfo f : info.fields) { discoverField(p, value, f); }
    }

    // §2.3: an ABSENT optional owns no node. Its storage may still hold a
    // stale value (a cleared ?T keeps what it held), so the numbering never
    // descends it, and the store writes it as a load leaves it: the
    // value-initialized record, every reference null.
    private static boolean absentRecord(java.lang.Object value, TableCookFieldInfo f)
            throws java.lang.ReflectiveOperationException {
        return f.presentOffset >= 0
                && f.storage == TableCookStorage.RECORD
                && !java.lang.Boolean.TRUE.equals(field(value, f.sourceName + "Present"));
    }

    private static void addString(Plan p, java.lang.Object holder, java.lang.String value, TableCookFieldInfo f)
            throws java.lang.ReflectiveOperationException {
        if (value == null) { return; }
        if (holder != null) {
            long idx = ((java.lang.Number) field(holder, f.sourceName + "Idx")).longValue();
            if (idx < 0) {
                Node shared = p.index.get(value);
                if (shared != null) {
                    p.putSlotNode(holder, f, shared);
                    return;
                }
            }
        }
        Node n = new Node(value, value.getBytes(java.nio.charset.StandardCharsets.UTF_8), true);
        p.index.putIfAbsent(value, n);
        p.nodes.add(n);
        if (holder != null) { p.putSlotNode(holder, f, n); }
    }

    private static void discoverField(Plan p, java.lang.Object value, TableCookFieldInfo f)
            throws java.lang.ReflectiveOperationException {
        if (absentRecord(value, f)) { return; }
        java.lang.Object source = field(value, f.sourceName);
        if (f.storage == TableCookStorage.LIST || f.storage == TableCookStorage.MAP) {
            if (f.presentOffset >= 0 && !java.lang.Boolean.TRUE.equals(field(value, f.sourceName + "Present"))) { return; }
            // a holder's elements are walked in the order the array lays them:
            // a list's in index order, a map's entries ascending by key (§2.8)
            for (java.lang.Object e : elements(source, f)) { discoverValue(p, null, e, f.element); }
            return;
        }
        if (f.isArray) {
            int used = count(value, f, source);
            assert used >= f.arrayMin && used <= f.arrayBound && (f.countOffset < 0 ? length(source) <= f.arrayBound : length(source) >= used);
            // a FIXED array's value may hold fewer than N elements: the slots
            // past it are value-initialized (§7.2) and reach no node
            used = java.lang.Math.min(used, length(source));
            for (int i = 0; i < used; i++) { discoverValue(p, value, element(source, i), f); }
        } else {
            discoverValue(p, value, source, f);
        }
    }

    private static void discoverValue(Plan p, java.lang.Object holder, java.lang.Object source, TableCookFieldInfo f)
            throws java.lang.ReflectiveOperationException {
        if (f.isPointer) {
            if (source instanceof java.lang.String) { addString(p, holder, (java.lang.String) source, f); }
            else { add(p, source, f.record()); }
        } else if (f.storage == TableCookStorage.RECORD && source != null) {
            discover(p, source, f.record());
        } else if (f.storage == TableCookStorage.UNION && source != null) {
            // the SET arm is the union's one edge (§2.6, §3.1), walked in the
            // union field's own declaration-order position
            TableCookFieldInfo arm = arm(source, f.record());
            if (arm != null) { discoverField(p, source, arm); }
        }
    }

    // The arm a union value's tag selects, or null for None. A tag no arm
    // carries is not a value this build can hold, and the plan refuses it.
    private static TableCookFieldInfo arm(java.lang.Object union, TableCookInfo info)
            throws java.lang.ReflectiveOperationException {
        long tag = ((java.lang.Number) field(union, "tag")).longValue();
        if (tag == 0) { return null; }
        for (TableCookFieldInfo a : info.fields) {
            if (a.tag == tag) { return a; }
        }
        // a declared arm with no payload rides its tag alone
        if (tag > 0 && tag <= info.armCount) { return null; }
        throw new java.lang.IllegalArgumentException("union tag");
    }

    // ---- THE NODE EXTENT (docs/SPEC-TABLES.md §2.8, §2.9, §7.2, §7.6; the
    // layout tla/NodeExtent.tla models, and internal/tablecook/extent.go writes).
    // A record's lists and maps lay their arrays after the record's own storage:
    // field by field in declaration order, each holder's WHOLE array at the
    // running offset rounded to its element's alignment, then, element by
    // element, the arrays those elements hold — PRE-ORDER. The holder takes the
    // self-relative delta to its array (zero when empty) and the count. With
    // out null the same walk measures. at is the record's absolute offset, base
    // the extent's, and cursor[0] the running offset inside the extent.
    private static void carveRecord(Plan p, byte[] out, int order, long at, long base, long[] cursor,
            java.lang.Object value, TableCookInfo info) throws java.lang.ReflectiveOperationException {
        if (value == null || info == null || !info.hasExtent) { return; }
        for (TableCookFieldInfo f : info.fields) { carveField(p, out, order, at, base, cursor, value, f); }
    }

    private static void carveField(Plan p, byte[] out, int order, long at, long base, long[] cursor,
            java.lang.Object value, TableCookFieldInfo f) throws java.lang.ReflectiveOperationException {
        if (f.isPointer || absentRecord(value, f)) { return; }
        if (f.storage == TableCookStorage.STRING && f.countOffset < 0) {
            long slot = at + f.offset;
            if (f.presentOffset >= 0 && !java.lang.Boolean.TRUE.equals(field(value, f.sourceName + "Present"))) {
                java.lang.Object raw = field(value, f.sourceName);
                if (raw instanceof java.lang.String && !((java.lang.String) raw).isEmpty()) {
                    throw new java.lang.IllegalArgumentException("absent optional text holds extent");
                }
                put(out, order, slot, 0, 8);
                return;
            }
            java.lang.String s = (java.lang.String) field(value, f.sourceName);
            if (s == null || s.isEmpty()) {
                put(out, order, slot, 0, 8);
                return;
            }
            byte[] bytes = s.getBytes(java.nio.charset.StandardCharsets.UTF_8);
            int n = bytes.length;
            cursor[0] = aligned(cursor[0], 8);
            long blob = base + cursor[0];
            cursor[0] += aligned(8L + n + 1L, REGION_ALIGN);
            put(out, order, slot, blob - slot, 8);
            put(out, order, blob, n, 4);
            if (out != null) { java.lang.System.arraycopy(bytes, 0, out, (int) (blob + 8L), n); }
            return;
        }
        if (f.storage == TableCookStorage.LIST || f.storage == TableCookStorage.MAP) {
            if (f.presentOffset >= 0 && !java.lang.Boolean.TRUE.equals(field(value, f.sourceName + "Present"))) { return; }
            java.util.List<java.lang.Object> elems = elements(field(value, f.sourceName), f);
            int n = elems.size();
            cursor[0] = aligned(cursor[0], f.extentAlign);
            long array = base + cursor[0];
            cursor[0] += (long) n * f.extentSize;
            long slot = at + f.offset;
            put(out, order, slot, n > 0 ? array - slot : 0, 8);
            put(out, order, slot + 8, n, 4);
            for (int i = 0; i < n; i++) {
                value(p, out, order, array + (long) i * f.extentSize, null, elems.get(i), f.element);
            }
            for (int i = 0; i < n; i++) {
                carveValue(p, out, order, array + (long) i * f.extentSize, base, cursor, elems.get(i), f.element);
            }
            return;
        }
        if (f.storage != TableCookStorage.RECORD && f.storage != TableCookStorage.UNION) { return; }
        TableCookInfo r = f.record();
        if (r == null || !r.hasExtent) { return; }
        java.lang.Object v = field(value, f.sourceName);
        long dest = at + f.offset;
        if (f.isArray) {
            // a slot past the live elements holds the value-initialized element,
            // which holds no list and no map, so it carves nothing
            int live = java.lang.Math.min(count(value, f, v), length(v));
            for (int i = 0; i < live; i++) {
                carveValue(p, out, order, dest + (long) i * f.elemSize, base, cursor, element(v, i), f);
            }
        } else {
            carveValue(p, out, order, dest, base, cursor, v, f);
        }
    }

    private static void carveValue(Plan p, byte[] out, int order, long at, long base, long[] cursor,
            java.lang.Object source, TableCookFieldInfo f) throws java.lang.ReflectiveOperationException {
        if (source == null || f.isPointer) { return; }
        if (f.storage == TableCookStorage.RECORD) {
            carveRecord(p, out, order, at, base, cursor, source, f.record());
        } else if (f.storage == TableCookStorage.UNION) {
            TableCookInfo u = f.record();
            if (u == null || !u.hasExtent) { return; }
            TableCookFieldInfo arm = arm(source, u);
            if (arm != null) { carveField(p, out, order, at, base, cursor, source, arm); }
        }
    }

    // A holder's elements in the order its array lays them: a list's as it holds
    // them, a map's entries ASCENDING BY KEY (§2.8) — the writer holds the sort,
    // so a map built out of key order cooks the same bytes. Integers order by
    // VALUE, signed for the signed kinds and unsigned for the unsigned; strings
    // by their UTF-8 BYTES, unsigned, a prefix first.
    private static java.util.List<java.lang.Object> elements(java.lang.Object source, TableCookFieldInfo f)
            throws java.lang.ReflectiveOperationException {
        java.util.ArrayList<java.lang.Object> out = new java.util.ArrayList<>();
        if (source == null) { return out; }
        for (int i = 0, n = length(source); i < n; i++) { out.add(element(source, i)); }
        if (f.storage != TableCookStorage.MAP || out.size() < 2) { return out; }
        TableCookFieldInfo key = f.element.record().fields[0];
        java.lang.Object[] keys = new java.lang.Object[out.size()];
        java.lang.Integer[] order = new java.lang.Integer[out.size()];
        for (int i = 0; i < keys.length; i++) { keys[i] = field(out.get(i), key.sourceName); order[i] = i; }
        java.util.Arrays.sort(order, (a, b) -> compareKeys(keys[a], keys[b], key));
        java.util.ArrayList<java.lang.Object> sorted = new java.util.ArrayList<>(out.size());
        for (java.lang.Integer i : order) { sorted.add(out.get(i)); }
        return sorted;
    }

    private static int compareKeys(java.lang.Object a, java.lang.Object b, TableCookFieldInfo key) {
        if (key.storage == TableCookStorage.STRING) {
            byte[] x = ((java.lang.String) a).getBytes(java.nio.charset.StandardCharsets.UTF_8);
            byte[] y = ((java.lang.String) b).getBytes(java.nio.charset.StandardCharsets.UTF_8);
            return java.util.Arrays.compareUnsigned(x, y);
        }
        long x = ((java.lang.Number) a).longValue(), y = ((java.lang.Number) b).longValue();
        if (key.storage == TableCookStorage.SIGNED) { return java.lang.Long.compare(x, y); }
        if (key.elemSize < 8) {
            long mask = (1L << (8 * key.elemSize)) - 1;
            x &= mask;
            y &= mask;
        }
        return java.lang.Long.compareUnsigned(x, y);
    }

    /** Measure and validate before writing; invalid values answer null (§7.6). */
    public static Plan plan(java.lang.Object root, TableCookInfo info) {
        return plan(root, info, null);
    }

    /**
     * plan, saying why it refused: nonFinite[0] turns true when the value held a NaN or an
     * infinity (docs/SPEC-TABLES.md §3.3), which no cook carries.
     */
    public static Plan plan(java.lang.Object root, TableCookInfo info, boolean[] nonFinite) {
        return plan(root, info, nonFinite, null);
    }

    /** plan, and cycle[0] turns true when the pointer graph is cyclic: data_cycle, refused in every build. */
    public static Plan plan(java.lang.Object root, TableCookInfo info, boolean[] nonFinite, boolean[] cycle) {
        if (root == null || info == null) { return null; }
        try {
            Plan p = new Plan();
            add(p, root, info);
            for (Node n : p.nodes) {
                if (n.info != null && n.info.hasExtent) {
                    long[] cursor = new long[1];
                    carveRecord(p, null, 0, 0, 0, cursor, n.value, n.info);
                    n.extent = cursor[0];
                }
            }
            long cursor = 0;
            long align = 8;
            for (Node n : p.nodes) {
                align = java.lang.Math.max(align, n.align());
                cursor = aligned(cursor, n.align());
                n.offset = cursor;
                if (n.size() < 0 || cursor > java.lang.Integer.MAX_VALUE - n.size()) { return null; }
                cursor += n.size();
            }
            p.alignment = align;
            p.dataLength = aligned(cursor, align);
            if (p.nodes.size() > (java.lang.Integer.MAX_VALUE - 64L - p.dataLength) / 16L) { return null; }
            p.total = 64L + p.dataLength + 16L * p.nodes.size();
            if (p.total > java.lang.Integer.MAX_VALUE) { return null; }
            for (Node n : p.nodes) {
                if (n.info != null) { record(p, null, 0, 64L + n.offset, n.value, n.info); }
            }
            return p;
        } catch (DataCycle ex) {
            if (cycle != null) { cycle[0] = true; }
            return null;
        } catch (NonFiniteFloat ex) {
            if (nonFinite != null) { nonFinite[0] = true; }
            return null;
        } catch (java.lang.ReflectiveOperationException | java.lang.RuntimeException ex) {
            return null;
        }
    }

    /** a pointer graph that reaches a node still being walked: the plan's data_cycle refusal. */
    static final class DataCycle extends java.lang.IllegalArgumentException {
        private static final long serialVersionUID = 1L;

        DataCycle() {
            super("data_cycle", null);
        }
    }

    /** a cooked float's NaN or infinity: the plan's own refusal (docs/SPEC-TABLES.md §3.3). */
    static final class NonFiniteFloat extends java.lang.IllegalArgumentException {
        private static final long serialVersionUID = 1L;

        NonFiniteFloat() {
            super("non_finite_float", null);
        }
    }

    private static void put(byte[] out, int order, long at, long value, int width) {
        if (out != null) { TableBytes.put(out, (int) at, value, width, order == BIG); }
    }

    private static long bits(java.lang.Object source, TableCookStorage storage, int width, boolean compressed) {
        if (source == null) { return 0; }
        if (storage == TableCookStorage.BOOL) { return java.lang.Boolean.TRUE.equals(source) ? 1 : 0; }
        if (storage == TableCookStorage.FLOAT) {
            // A COOKED FLOAT IS FINITE (docs/SPEC-TABLES.md §3.3): its raw bits
            // ride, -0 and the subnormals exact, and a NaN or an infinity
            // refuses the plan, so the cook is never written.
            long raw = width == 4 ? java.lang.Float.floatToRawIntBits(((java.lang.Number) source).floatValue()) & 0xffffffffL
                    : java.lang.Double.doubleToRawLongBits(((java.lang.Number) source).doubleValue());
            long exponent = width == 4 ? 0x7f800000L : 0x7ff0000000000000L;
            if ((raw & exponent) == exponent) { throw new NonFiniteFloat(); }
            // a COMPRESSED float's -0 is cooked as +0 (fixed-compressed-negzero)
            if (compressed && raw == (width == 4 ? 0x80000000L : 0x8000000000000000L)) { return 0; }
            return raw;
        }
        if (source instanceof java.lang.Character) { return ((java.lang.Character) source).charValue(); }
        return ((java.lang.Number) source).longValue();
    }

    private static void value(Plan p, byte[] out, int order, long at, java.lang.Object holder, java.lang.Object source, TableCookFieldInfo f)
            throws java.lang.ReflectiveOperationException {
        if (f.isPointer) {
            Node target = (source instanceof java.lang.String && holder != null) ? p.slotNode(holder, f) : p.index.get(source);
            if (source != null && target == null) { throw new java.lang.IllegalArgumentException("unnumbered pointer"); }
            put(out, order, at, target == null ? 0 : (64L + target.offset - at), 8);
        } else if (f.storage == TableCookStorage.RECORD) {
            TableCookInfo r = f.record();
            java.lang.Object held = source != null ? source : (r.defaults != null ? r.defaults.get() : null);
            if (held != null) { record(p, out, order, at, held, r); }
        } else if (f.storage == TableCookStorage.UNION) {
            // §7.2: the TAG at the union's base, then ONLY the set arm's bytes;
            // every other byte of the extent stays the zero write() laid down
            if (source != null) {
                TableCookInfo u = f.record();
                put(out, order, at, ((java.lang.Number) field(source, "tag")).longValue(), u.tagWidth);
                TableCookFieldInfo a = arm(source, u);
                if (a != null) { store(p, out, order, at, source, a); }
            }
        } else if (f.storage == TableCookStorage.WIDE) {
            // §7.2: the low half first in a little-endian cook, the high half
            // first in a big-endian one, each half one eight-byte lane
            long hi = source == null ? 0 : ((java.lang.Number) field(source, "hi")).longValue();
            long lo = source == null ? 0 : ((java.lang.Number) field(source, "lo")).longValue();
            put(out, order, at, order == BIG ? hi : lo, 8);
            put(out, order, at + 8, order == BIG ? lo : hi, 8);
        } else {
            long raw = bits(source, f.storage, f.elemSize, f.compressed);
            if (f.writable != null && p.unwritable == null && (raw < 0 || raw >= f.writable.length || !f.writable[(int) raw])) {
                p.unwritable = f.name + "=" + raw;
            }
            put(out, order, at, raw, f.elemSize);
        }
    }

    private static void record(Plan p, byte[] out, int order, long at, java.lang.Object source, TableCookInfo info)
            throws java.lang.ReflectiveOperationException {
        for (TableCookFieldInfo f : info.fields) { store(p, out, order, at, source, f); }
    }

    // One field line's pieces, read off the source value and stored at the
    // given offset plus the
    // descriptor's offsets: a record's field, or a union's set arm.
    private static void store(Plan p, byte[] out, int order, long at, java.lang.Object source, TableCookFieldInfo f)
            throws java.lang.ReflectiveOperationException {
        if (f.presentOffset >= 0) {
            boolean present = java.lang.Boolean.TRUE.equals(field(source, f.sourceName + "Present"));
            put(out, order, at + f.presentOffset, present ? 1 : 0, 1);
            // AN ABSENT OPTIONAL'S PAYLOAD IS DEAD BYTES (§7.2;
            // docs/rulings.json fixed-dead-bytes-are-zero): it stays the zero
            // write() laid down, whatever the field's declared default is,
            // which stays a READ rule (internal/tablecook/region.go)
            if (!present) { return; }
        }
        // a LIST's or a MAP's holder is written by the extent's carve, which
        // places the array it points at (§7.6)
        if (f.storage == TableCookStorage.LIST || f.storage == TableCookStorage.MAP || (f.storage == TableCookStorage.STRING && !f.isPointer && f.countOffset < 0)) { return; }
        java.lang.Object v = field(source, f.sourceName);
        long dest = at + f.offset;
        if (f.storage == TableCookStorage.STRING || f.storage == TableCookStorage.BYTES) {
            byte[] bytes = v instanceof java.lang.String ? ((java.lang.String) v).getBytes(java.nio.charset.StandardCharsets.UTF_8)
                    : (byte[]) v;
            if (bytes == null) { bytes = new byte[0]; }
            int used = bytes.length;
            if (!(v instanceof java.lang.String)) {
                try { used = ((java.lang.Number) field(source, f.sourceName + "Length")).intValue(); }
                catch (java.lang.NoSuchFieldException ignored) { /* variable bytes use their full length */ }
            }
            assert used >= 0 && used <= f.arrayBound && used <= bytes.length;
            if (out != null) { java.lang.System.arraycopy(bytes, 0, out, (int) dest, used); }
            put(out, order, at + f.countOffset, used, 4);
        } else if (f.isArray) {
            int used = count(source, f, v);
            assert used >= f.arrayMin && used <= f.arrayBound && (f.countOffset < 0 ? length(v) <= f.arrayBound : length(v) >= used);
            if (f.countOffset >= 0) { put(out, order, at + f.countOffset, used, 4); }
            // §7.2: a COUNTED array writes its live elements, and a slot past
            // the count is DEAD BYTES that stay the zero write() laid down
            // (docs/rulings.json fixed-dead-bytes-are-zero). A FIXED array
            // writes all N slots, and a slot past the value's elements holds
            // the VALUE-INITIALIZED element: zero for a scalar, the element
            // record's declared defaults for a record
            int live = f.countOffset >= 0 ? used : java.lang.Math.min(used, length(v));
            int slots = f.countOffset >= 0 ? used : f.arrayBound;
            for (int i = 0; i < slots; i++) {
                value(p, out, order, dest + (long) i * f.elemSize, source, i < live ? element(v, i) : null, f);
            }
        } else {
            value(p, out, order, dest, source, v, f);
        }
    }

    /** §7.6: after plan succeeds, write header, records, and attribution. */
    public static boolean write(Plan p, byte[] out, int order) {
        if (p == null || out == null || out.length < p.total || (order != LITTLE && order != BIG)) {
            return false;
        }
        // AN ENUM SLOT HOLDS A LIVE VARIANT OR NONE (docs/SPEC.md §5.1 row 5;
        // docs/SPEC-TABLES.md §2.15, §7.6): an ordinal past the variant set or
        // a deprecated variant is the writer's to refuse, before the first byte.
        // Java is an assert leg (SPEC.md §5.1), so the refusal is this assert,
        // active under -ea. The measure stays the layout's: the plan only notes it.
        assert p.unwritable == null : "cook refuses enum " + p.unwritable;
        java.util.Arrays.fill(out, 0, (int) p.total, (byte) 0);
        put(out, order, 0, 0x4b4f4f434d484353L, 8);
        put(out, order, 8, BuildVersion.value, 8);
        put(out, order, 16, order, 8);
        put(out, order, 24, p.dataLength, 8);
        put(out, order, 32, 16L * p.nodes.size(), 8);
        put(out, order, 40, p.alignment, 8);
        try {
            for (int i = 0; i < p.nodes.size(); i++) {
                Node n = p.nodes.get(i);
                long at = 64L + n.offset;
                if (n.info != null) {
                    record(p, out, order, at, n.value, n.info);
                    if (n.info.hasExtent) {
                        carveRecord(p, out, order, at, at + extentStart(n.info), new long[1], n.value, n.info);
                    }
                } else {
                    put(out, order, at, n.blob.length, 4);
                    java.lang.System.arraycopy(n.blob, 0, out, (int) at + 8, n.blob.length);
                }
                long entry = 64L + p.dataLength + i * 16L;
                put(out, order, entry, n.offset, 8);
                put(out, order, entry + 8, n.id, 8);
            }
            return true;
        } catch (java.lang.ReflectiveOperationException | java.lang.RuntimeException ex) {
            return false;
        }
    }

`
