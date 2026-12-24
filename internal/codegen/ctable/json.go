// The TEXT form: JSON in and out of one table, driven by the reflection
// descriptors (docs/SPEC-TABLES.md §16).
//
// ONE generic walk, emitted once per generated <Base>Table.c — not a per-table
// codec. That is the property which makes the text form schema's rather than a
// packer's, and it is a gate: the walker's source is the SAME BYTES in every
// generated source of the corpus (`make tables-c-json-walk`). Everything a
// walk needs about a table is already in §8's descriptors; the per-table
// surface is three thin wrappers that name a descriptor and nothing else.
//
// C's walk differs from the reference's in ONE mechanism and no rules: the
// vocabulary columns are TABLES rather than function pointers, because C has
// no captureless lambda and a named function per enum would claim a name per
// enum (§11). Every question the reference asks of a call, this asks of an
// array at the same index.
package ctable

import "github.com/mas-bandwidth/schema/v3/ir"

// tableJsonWalk wraps the walker for one generated source. The package name
// appears NOWHERE inside the markers, so the gate between them is a strict
// byte comparison across every generated .c of the corpus.
func tableJsonWalk(pkg string) string {
	_ = pkg
	return tableJsonWalkSource
}

// emitJsonDeclarations puts one closure member's text-form surface in the
// HEADER: three declarations and nothing else. The definitions, and the walker
// they call, live in the generated <Base>Table.c — so a translation unit that
// includes the header to use the wire codecs or the descriptors pays nothing
// for a form it never calls (docs/SPEC-TABLES.md §16.1, owner's ruling).
func (g *tableGen) emitJsonDeclarations(st *ir.Struct) {
	if st.IsMapEntry() {
		return
	}
	if g.isVar(st.Name) {
		g.pf("int %s( %sBuilder * builder, const char * text, int64_t bytes, TableReport * report );\n", g.sym(st.Name, "from_json"), st.Name)
		g.pf("int64_t %s( const %s * value, char * buffer, int64_t capacity, TableAllocator allocator );\n", g.sym(st.Name, "to_json"), st.Name)
		// THE PLAIN NAME IS THE STRICT READ; THE STRICT READ HAS A NAME OF
		// ITS OWN (docs/SPEC-TABLES.md §6.5, §16.2).
		// DAMAGE DISCARDS THE WHOLE LOAD (docs/SPEC-TABLES.md §4): a text the
		// read cannot finish, or damage it stepped over, leaves the root at its
		// declared defaults and answers 0.
		g.pf("static SCHEMA_UNUSED int %s( %sBuilder * builder, const char * text, int64_t bytes, TableReport * report )\n{\n", g.api(st.Name, "from_json"), st.Name)
		g.pf("    TableReport ignored;\n    %s * root;\n    int decoded;\n    if ( report == NULL ) { memset( &ignored, 0, sizeof( ignored ) ); report = &ignored; }\n    memset( report, 0, sizeof( *report ) ); /* this read's report, not the caller's last one */\n", st.Name)
		g.pf("    decoded = %s( builder, text, bytes, report );\n    if ( !table_report_finish( report, decoded ) ) { return 1; }\n", g.sym(st.Name, "from_json"))
		g.pf("    root = %s( builder ); if ( root != NULL ) { %s( root ); } /* a refusal discards the whole load (§4) */\n    return 0;\n}\n", g.api(st.Name, "builder_root"), g.api(st.Name, "reset"))
		g.pf("static SCHEMA_UNUSED int64_t %s( const %s * value ) { return %s(value,NULL,0,table_default_allocator()); }\n", g.api(st.Name, "to_json_measure"), st.Name, g.sym(st.Name, "to_json"))
		g.pf("static SCHEMA_UNUSED int64_t %s( const %s * value, char * buffer, int64_t capacity ) { return %s(value,buffer,capacity,table_default_allocator()); }\n\n", g.api(st.Name, "to_json"), st.Name, g.sym(st.Name, "to_json"))
		g.pf("static SCHEMA_UNUSED int64_t %s(const %s * value,char * buffer,int64_t capacity,TableAllocator allocator) { return %s(value,buffer,capacity,allocator); }\n", g.api(st.Name, "to_json_with_allocator"), st.Name, g.sym(st.Name, "to_json"))
		g.pf("static SCHEMA_UNUSED int64_t %s(const %s * value,TableAllocator allocator) { return %s(value,NULL,0,allocator); }\n\n", g.api(st.Name, "to_json_measure_with_allocator"), st.Name, g.sym(st.Name, "to_json"))
		return
	}
	g.pf("/* %s in and out of a JSON text — one instance, one text, the generic\n", st.Name)
	g.pf("   walk over this type's descriptors (docs/SPEC-TABLES.md §16). Defined in\n")
	g.pf("   %sTable.c; compile it to use them. */\n", g.file.Base)
	g.pf("int %s( %s * value, const char * text, int64_t bytes, TableReport * report );\n", g.sym(st.Name, "from_json"), st.Name)
	g.pf("int64_t %s( const %s * value, char * buffer, int64_t capacity );\n", g.sym(st.Name, "to_json"), st.Name)
	// THE PLAIN NAME IS THE STRICT READ; THE STRICT READ HAS A NAME OF ITS
	// OWN (docs/SPEC-TABLES.md §6.5, §16.2).
	// DAMAGE DISCARDS THE WHOLE LOAD (docs/SPEC-TABLES.md §4): a text the read
	// cannot finish, or damage it stepped over, leaves the value at its declared
	// defaults and answers 0.
	g.pf("static SCHEMA_UNUSED int %s( %s * value, const char * text, int64_t bytes, TableReport * report )\n{\n", g.api(st.Name, "from_json"), st.Name)
	g.pf("    TableReport ignored;\n    int decoded;\n    if ( report == NULL ) { memset( &ignored, 0, sizeof( ignored ) ); report = &ignored; }\n    memset( report, 0, sizeof( *report ) ); /* this read's report, not the caller's last one */\n")
	g.pf("    decoded = %s( value, text, bytes, report );\n    if ( !table_report_finish( report, decoded ) ) { return 1; }\n", g.sym(st.Name, "from_json"))
	g.pf("    if ( value != NULL ) { %s( value ); } /* a refusal discards the whole load (§4) */\n    return 0;\n}\n", g.api(st.Name, "reset"))
	g.pf("static SCHEMA_UNUSED int64_t %s( const %s * value ) { return %s( value, NULL, 0 ); }\n", g.api(st.Name, "to_json_measure"), st.Name, g.sym(st.Name, "to_json"))
	g.pf("static SCHEMA_UNUSED int64_t %s( const %s * value, char * buffer, int64_t capacity )\n{\n", g.api(st.Name, "to_json"), st.Name)
	g.pf("    return %s( value, buffer, capacity );\n}\n\n", g.sym(st.Name, "to_json"))
}

// emitJsonDefinitions puts the same member's three definitions in the .c, each
// a thin wrapper naming a descriptor and nothing else.
func (g *tableGen) emitJsonDefinitions(st *ir.Struct) {
	if st.IsMapEntry() {
		return
	}
	if g.isVar(st.Name) {
		g.pf("int %s( %sBuilder * builder, const char * text, int64_t bytes, TableReport * report )\n{\n", g.sym(st.Name, "from_json"), st.Name)
		g.pf("    return table_json_read_graph(&builder->main,%s(builder),&%s,text,bytes,report);\n}\n\n", g.api(st.Name, "builder_root"), g.sym(st.Name, "info"))
		g.pf("int64_t %s( const %s * value, char * buffer, int64_t capacity, TableAllocator allocator )\n{\n", g.sym(st.Name, "to_json"), st.Name)
		g.pf("    return table_json_write_graph(value,&%s,buffer,capacity,allocator);\n}\n\n", g.sym(st.Name, "info"))
		return
	}
	g.pf("int %s( %s * value, const char * text, int64_t bytes, TableReport * report )\n{\n", g.sym(st.Name, "from_json"), st.Name)
	g.pf("    return table_json_read( value, &%s, text, bytes, report );\n}\n\n", g.sym(st.Name, "info"))
	g.pf("int64_t %s( const %s * value, char * buffer, int64_t capacity )\n{\n", g.sym(st.Name, "to_json"), st.Name)
	g.pf("    return table_json_write( value, &%s, buffer, capacity );\n}\n\n", g.sym(st.Name, "info"))
}

// tableJsonWalkSource is the walker. It reads and writes ONLY the columns
// every generated header carries, so its text never varies with the unit —
// which is what the generic-walk gate asserts.
const tableJsonWalkSource = `/* ---- json walk: begin ----

   The TEXT form (docs/SPEC-TABLES.md §16): one table, one text, one walk over the
   reflection descriptors (§8). Reading fills ONE caller-owned instance and
   allocates nothing beyond it but the key set of an object of many keys;
   writing targets a caller buffer with the
   wire's measure/write symmetry. Everything AROUND this — which file goes
   with which instance, what key an instance is filed under, how instances
   link into a root table's collections — is a packer's opinion and stays
   with the tool that holds it.

   The dialect: trailing commas are accepted on read (the authoring files
   this exists for carry them) and never written; comments are not JSON and
   are refused; unknown keys are skipped and counted; a repeated key, in
   any object of the text, refuses the read; a key present with the wrong JSON type is skipped
   and counted, never coerced. */

#define kTableJsonMaxDepth 128

/* A key longer than this cannot name a field, so it is skipped as unknown. */
#define kTableJsonMaxKey 256

/* The longest spelling handed to the runtime's number converter. A number
   TOKEN has no length limit (§16.2): the document's own size bounds the scan,
   and the token is read where it lies in the text. A token too long to hand
   over whole is handed over as the same value in at most
   kTableJsonMaxNumber - 32 significant digits: every digit past them is folded
   into the exponent, and a non-zero one is kept as one sticky digit so the
   rounding is the token's own. A point halfway between two doubles spells in
   at most 767 significant digits, so no such point lies between the token and
   the digits the converter is handed. */
#define kTableJsonMaxNumber 800

/* Number conversion is the one locale-sensitive corner of the grammar: JSON's
   point is always '.', the runtime's is whatever the program set, and it may
   be more than one byte. The walk never reads that setting and never swaps
   bytes of a number's text. Each conversion runs with THIS THREAD's locale
   switched to the "C" locale for the call and restored after it, so a number
   reads and writes the same under any locale the program set, and another
   thread's locale (or the global one) is never touched. */
#if defined( _WIN32 )
static SCHEMA_UNUSED _locale_t table_json_c_locale( void )
{
    static _locale_t c = NULL;
    if ( c == NULL ) { c = _create_locale( LC_ALL, "C" ); }
    return c;
}
static SCHEMA_UNUSED double table_json_strtod( const char * text ) { return _strtod_l( text, NULL, table_json_c_locale() ); }
static SCHEMA_UNUSED float table_json_strtof( const char * text ) { return _strtof_l( text, NULL, table_json_c_locale() ); }
static SCHEMA_UNUSED int table_json_format_g( char * text, size_t size, int digits, double value )
{
    return _snprintf_s_l( text, size, _TRUNCATE, "%.*g", table_json_c_locale(), digits, value );
}
#else
static SCHEMA_UNUSED locale_t table_json_c_locale( void )
{
    static locale_t c = (locale_t) 0;
    if ( c == (locale_t) 0 ) { c = newlocale( LC_ALL_MASK, "C", (locale_t) 0 ); }
    return c;
}
/* the previous locale of the calling thread, or 0 when it was not switched */
static SCHEMA_UNUSED locale_t table_json_c_begin( void )
{
    const locale_t c = table_json_c_locale();
    return c == (locale_t) 0 ? (locale_t) 0 : uselocale( c );
}
static SCHEMA_UNUSED void table_json_c_end( locale_t previous )
{
    if ( previous != (locale_t) 0 ) { uselocale( previous ); }
}
static SCHEMA_UNUSED double table_json_strtod( const char * text )
{
    const locale_t previous = table_json_c_begin();
    const double value = strtod( text, NULL );
    table_json_c_end( previous );
    return value;
}
static SCHEMA_UNUSED float table_json_strtof( const char * text )
{
    const locale_t previous = table_json_c_begin();
    const float value = strtof( text, NULL );
    table_json_c_end( previous );
    return value;
}
static SCHEMA_UNUSED int table_json_format_g( char * text, size_t size, int digits, double value )
{
    const locale_t previous = table_json_c_begin();
    const int length = snprintf( text, size, "%.*g", digits, value );
    table_json_c_end( previous );
    return length;
}
#endif

/* ---- storage access: the descriptors give an offset and a width, and the
   ---- storage is the HOST's, so every load and store goes through a width
   ---- switch rather than a memcpy into the low bytes of a wider word */

/* finite: not a NaN, not an infinity. Written without <math.h> — the walk's
   runtime surface stays the handful of functions it already names. */
static SCHEMA_UNUSED int table_json_finite( double v )
{
    return v == v && v <= 1.7976931348623157e308 && v >= -1.7976931348623157e308;
}

/* THE VOCABULARY, READ AS DATA. An enum's values, a union's arms and a flags
   field's BITS are each a named set indexed by [0, enum_max], and each rides
   in the field descriptor as a TABLE rather than as a function per
   declaration (§8.1, §11). A value the declared set does not name has a NULL
   name here, which is the same answer the reference's name function gives as
   "???" — and it is not a name: writing it would put a spelling in the text
   that the reader then counts as unknown, turning a refusal into a silent
   loss. */
static SCHEMA_UNUSED const char * table_json_variant_name( const TableFieldInfo * f, uint64_t value )
{
    if ( f->variants == NULL || f->enum_max < 0 || value > (uint64_t) f->enum_max ) { return NULL; }
    return f->variants[value].name;
}

static SCHEMA_UNUSED const char * table_json_key_name( const TableFieldInfo * f, uint64_t key )
{
    if ( f->keys == NULL || f->key_max < 0 || key > (uint64_t) f->key_max ) { return NULL; }
    return f->keys[key].name;
}

static SCHEMA_UNUSED uint64_t table_json_get_raw( const void * storage, uint32_t width )
{
    switch ( width )
    {
        case 1: { uint8_t v = 0;  memcpy( &v, storage, 1 ); return v; }
        case 2: { uint16_t v = 0; memcpy( &v, storage, 2 ); return v; }
        case 4: { uint32_t v = 0; memcpy( &v, storage, 4 ); return v; }
        case 8: { uint64_t v = 0; memcpy( &v, storage, 8 ); return v; }
        default: break;
    }
    return 0;
}

static SCHEMA_UNUSED void table_json_set_raw( void * storage, uint32_t width, uint64_t value )
{
    switch ( width )
    {
        case 1: { uint8_t v = (uint8_t) value;   memcpy( storage, &v, 1 ); break; }
        case 2: { uint16_t v = (uint16_t) value; memcpy( storage, &v, 2 ); break; }
        case 4: { uint32_t v = (uint32_t) value; memcpy( storage, &v, 4 ); break; }
        case 8: { uint64_t v = value;            memcpy( storage, &v, 8 ); break; }
        default: break;
    }
}

static SCHEMA_UNUSED int64_t table_json_get_signed( const void * storage, uint32_t width )
{
    uint64_t raw = table_json_get_raw( storage, width );
    if ( width < 8 )
    {
        uint64_t sign = (uint64_t) 1 << ( width * 8 - 1 );
        if ( ( raw & sign ) != 0 )
        {
            raw |= ~( ( sign << 1 ) - 1 );
        }
    }
    return (int64_t) raw;
}

typedef struct TableJsonWide
{
    uint64_t lo;
    uint64_t hi;
} TableJsonWide;

static SCHEMA_UNUSED int table_json_kind_wide( uint8_t kind ) { return kind >= 18 && kind <= 29; }
static SCHEMA_UNUSED int table_json_kind_wide_signed( uint8_t kind ) { return kind == 5 || kind == 18 || ( kind >= 20 && kind <= 24 ); }
static SCHEMA_UNUSED int table_json_kind_fixed( uint8_t kind ) { return kind >= 20 && kind <= 29; }
/* the integer-shaped kinds whose storage is wider than 32 bits: int64, uint64,
   int128, uint128, and the 64- and 128-bit fixed-point kinds. These are the
   kinds the JSON form writes as a STRING of decimal digits (§16.2). */
static SCHEMA_UNUSED int table_json_kind_wide_integer( uint8_t kind )
{
    return kind == 5 || kind == 9 || kind == 18 || kind == 19 ||
           kind == 23 || kind == 24 || kind == 28 || kind == 29;
}

static SCHEMA_UNUSED int table_json_wide_zero( TableJsonWide v ) { return v.lo == 0 && v.hi == 0; }
static SCHEMA_UNUSED int table_json_wide_negative( TableJsonWide v ) { return ( v.hi >> 63 ) != 0; }

static SCHEMA_UNUSED int table_json_wide_compare( TableJsonWide a, TableJsonWide b, int is_signed )
{
    if ( is_signed && table_json_wide_negative( a ) != table_json_wide_negative( b ) ) { return table_json_wide_negative( a ) ? -1 : 1; }
    if ( a.hi != b.hi ) { return a.hi < b.hi ? -1 : 1; }
    if ( a.lo != b.lo ) { return a.lo < b.lo ? -1 : 1; }
    return 0;
}

static SCHEMA_UNUSED TableJsonWide table_json_wide_shl( TableJsonWide v, int n )
{
    TableJsonWide r = { 0, 0 };
    if ( n <= 0 ) { return v; }
    if ( n >= 128 ) { return r; }
    if ( n >= 64 ) { r.hi = v.lo << ( n - 64 ); return r; }
    r.hi = ( v.hi << n ) | ( v.lo >> ( 64 - n ) );
    r.lo = v.lo << n;
    return r;
}

static SCHEMA_UNUSED TableJsonWide table_json_wide_shr( TableJsonWide v, int n )
{
    TableJsonWide r = { 0, 0 };
    if ( n <= 0 ) { return v; }
    if ( n >= 128 ) { return r; }
    if ( n >= 64 ) { r.lo = v.hi >> ( n - 64 ); return r; }
    r.lo = ( v.lo >> n ) | ( v.hi << ( 64 - n ) );
    r.hi = v.hi >> n;
    return r;
}

static SCHEMA_UNUSED TableJsonWide table_json_wide_neg( TableJsonWide v )
{
    TableJsonWide r;
    r.lo = ~v.lo + 1;
    r.hi = ~v.hi + ( r.lo == 0 ? 1 : 0 );
    return r;
}

// v = v * m + a; the return is the carry out of 128 bits
static SCHEMA_UNUSED uint32_t table_json_wide_mul_add( TableJsonWide * v, uint32_t m, uint32_t a )
{
    uint64_t limb[4] = { v->lo & 0xffffffffull, v->lo >> 32, v->hi & 0xffffffffull, v->hi >> 32 };
    uint64_t carry = a;
    for ( int i = 0; i < 4; i++ )
    {
        uint64_t p = limb[i] * m + carry;
        limb[i] = p & 0xffffffffull;
        carry = p >> 32;
    }
    v->lo = limb[0] | ( limb[1] << 32 );
    v->hi = limb[2] | ( limb[3] << 32 );
    return (uint32_t) carry;
}

// v = v / d; the return is the remainder
static SCHEMA_UNUSED uint32_t table_json_wide_div( TableJsonWide * v, uint32_t d )
{
    uint64_t limb[4] = { v->lo & 0xffffffffull, v->lo >> 32, v->hi & 0xffffffffull, v->hi >> 32 };
    uint64_t rem = 0;
    for ( int i = 3; i >= 0; i-- )
    {
        uint64_t cur = ( rem << 32 ) | limb[i];
        limb[i] = cur / d;
        rem = cur % d;
    }
    v->lo = limb[0] | ( limb[1] << 32 );
    v->hi = limb[2] | ( limb[3] << 32 );
    return (uint32_t) rem;
}

// The storage of a wide kind, as lanes. A sixteen-byte storage is serialize's
// pair — native __int128 in the host's byte order, or the emulated struct with
// its low lane first — so the lanes are read in the host's order; a narrower
// storage is one lane, sign-extended for a signed kind.
static SCHEMA_UNUSED TableJsonWide table_json_wide_load( const void * storage, uint32_t width, int is_signed )
{
    TableJsonWide v = { 0, 0 };
    if ( width == 16 )
    {
        uint64_t half[2];
        memcpy( half, storage, 16 );
        v.lo = half[0]; v.hi = half[1];
        return v;
    }
    v.lo = is_signed ? (uint64_t) table_json_get_signed( storage, width ) : table_json_get_raw( storage, width );
    v.hi = ( is_signed && ( v.lo >> 63 ) != 0 ) ? ~(uint64_t) ( 0 ) : 0;
    return v;
}

static SCHEMA_UNUSED void table_json_wide_store( void * storage, uint32_t width, TableJsonWide v )
{
    if ( width == 16 )
    {
        uint64_t half[2];
        half[0] = v.lo; half[1] = v.hi;
        memcpy( storage, half, 16 );
        return;
    }
    table_json_set_raw( storage, width, v.lo );
}


/* a counted field's companion: a string's length, a bytes' length, a counted
   array's count. Bounded by the declared extent on the way out, so a storage
   invariant a caller broke cannot walk off the end of the array. */
static SCHEMA_UNUSED int table_json_count_in_contract( const void * base, const TableFieldInfo * f )
{
    int32_t count = 0;
    if ( !f->counted || f->sequence != 0 )
    {
        return 1;
    }
    memcpy( &count, (const uint8_t *) base + f->count_offset, sizeof( count ) );
    return count >= f->array_min && count <= f->array_bound;
}

static SCHEMA_UNUSED int table_json_wide_in_contract( const void * storage, const TableFieldInfo * f )
{
    int is_signed;
    TableJsonWide raw, lo, hi;
    if ( f->wide == NULL )
    {
        return 1;
    }
    is_signed = table_json_kind_wide_signed( f->kind ) || f->kind == 5;
    raw = table_json_wide_load( storage, f->elem_size, is_signed );
    lo.lo = f->wide->lo[0]; lo.hi = f->wide->lo[1];
    hi.lo = f->wide->hi[0]; hi.hi = f->wide->hi[1];
    return table_json_wide_compare( raw, lo, is_signed ) >= 0 && table_json_wide_compare( raw, hi, is_signed ) <= 0;
}

static SCHEMA_UNUSED int32_t table_json_count( const void * base, const TableFieldInfo * f )
{
    int32_t count = 0;
    if ( !f->counted )
    {
        return f->array_bound;
    }
    memcpy( &count, (const uint8_t *) base + f->count_offset, sizeof( count ) );
    if ( count < 0 ) { count = 0; }
    if ( count > f->array_bound ) { count = f->array_bound; }
    return count;
}

static SCHEMA_UNUSED void table_json_set_count( void * base, const TableFieldInfo * f, int32_t count )
{
    if ( f->counted )
    {
        memcpy( (uint8_t *) base + f->count_offset, &count, sizeof( count ) );
    }
}

/* ---- what a field's kind expects to see in the text ----

   One classifier, consulted by both directions, so a reader and a writer can
   never disagree about a kind's JSON form. 'o' object, 'a' array, 's'
   string, 'n' number, 'b' boolean.

   A vocabulary field is spelled by NAME: an enum is one name, a flags mask
   is the array of the names of its set bits. The two are told apart by the
   id column — an enum variant rides under a wire id, a flags BIT never does
   (docs/SPEC-TABLES.md §4), so a vocabulary with names and no ids is flags.

   bytes(N) is the one kind whose element kind does not decide its form: it
   shares u8 with a plain array of u8, and rides as base64. The schema type
   name settles it, and "bytes" is a keyword no declaration can claim. */
static SCHEMA_UNUSED int table_json_is_bytes( const TableFieldInfo * f )
{
    return f->is_array && f->kind == 6 && strcmp( f->type_name, "bytes" ) == 0;
}

/* An ENUM-KEYED array (docs/SPEC-TABLES.md §2.4): its JSON form is an OBJECT
   keyed by variant name, not a positional array, because that is what the
   storage is — one slot per variant, addressed by the variant. */
static SCHEMA_UNUSED int table_json_is_keyed( const TableFieldInfo * f )
{
    return f->keys != NULL;
}

/* THE KEY A STORAGE SLOT HOLDS (§2.4, §8): the storage shifts left, so slot i
   holds the key i + 1 and nothing is stored for None. This is the ONE place
   the walker spells the shift. */
static SCHEMA_UNUSED uint64_t table_json_keyed_slot_key( int64_t slot )
{
    return (uint64_t) ( slot + 1 );
}

/* A slot whose key names a variant of the keying enum. Every slot in
   [0, array_bound) does, unless the enum carries max-headroom variants outside
   a table closure. Such headroom has no declared name. A full identity may
   be zero, so identity alone cannot distinguish a valid key. */
static SCHEMA_UNUSED int table_json_keyed_slot_valid( const TableFieldInfo * f, int64_t slot )
{
    return table_json_key_name( f, table_json_keyed_slot_key( slot ) ) != NULL;
}

static SCHEMA_UNUSED int table_json_is_flags( const TableFieldInfo * f )
{
    return f->variants != NULL && !f->has_variant_ids;
}

static SCHEMA_UNUSED int table_json_is_enum( const TableFieldInfo * f )
{
    return f->variants != NULL && f->has_variant_ids && f->arms == NULL;
}

static SCHEMA_UNUSED char table_json_shape( const TableFieldInfo * f )
{
    if ( f->text_list != 0 ) { return 'a'; }
    if ( f->kind == 12 ) { return 's'; }           /* string */
    if ( table_json_is_bytes( f ) ) { return 's'; }   /* bytes: base64 */
    if ( table_json_is_keyed( f ) ) { return 'o'; }   /* an object keyed by variant NAME */
    if ( f->sequence==2 ) { return 'o'; }
    if ( f->is_array ) { return 'a'; }
    if ( f->arms != NULL ) { return 'o'; }         /* union: an object with ONE key */
    if ( f->kind == 17 ) { return f->table == NULL ? 's' : 'o'; }
    if ( f->kind == 13 && f->table != NULL && f->table->json_array ) { return 'a'; }
    if ( f->kind == 13 ) { return 'o'; }           /* nested table or type */
    if ( table_json_is_enum( f ) ) { return 's'; }
    if ( table_json_is_flags( f ) ) { return 'a'; }
    if ( f->kind == 36 ) { return 's'; }
    if ( f->kind == 1 ) { return 'b'; }
    return 'n';
}

/* the ELEMENT shape of an array field — the same classifier one level down */
static SCHEMA_UNUSED char table_json_element_shape( const TableFieldInfo * f )
{
    if ( f->text_list != 0 ) { return 's'; }
    if ( f->arms != NULL ) { return 'o'; }
    if ( f->kind == 17 ) { return f->table == NULL ? 's' : 'o'; }
    if ( f->kind == 13 && f->table != NULL && f->table->json_array ) { return 'a'; }
    if ( f->kind == 13 ) { return 'o'; }
    if ( table_json_is_enum( f ) ) { return 's'; }
    if ( table_json_is_flags( f ) ) { return 'a'; }
    if ( f->kind == 36 ) { return 's'; }
    if ( f->kind == 1 ) { return 'b'; }
    return 'n';
}

/* Wide numeric fields take only strings (§16.2); other shapes stay exact. */
static SCHEMA_UNUSED int table_json_shape_accepts( const TableFieldInfo * f, char got )
{
    char want = table_json_shape( f );
    if ( want == 'n' && table_json_kind_wide_integer( f->kind ) ) { return got == 's'; }
    return got == want;
}

static SCHEMA_UNUSED int table_json_element_shape_accepts( const TableFieldInfo * f, char got )
{
    char want = table_json_element_shape( f );
    if ( want == 'n' && table_json_kind_wide_integer( f->kind ) ) { return got == 's'; }
    return got == want;
}

/* A guarded group rides only when its guard reads true — the wire's own
   elision (§4), carried into the text so a text and a wire written from one
   instance say the same thing. The guard is spelled as its branch condition
   over bool fields of the SAME type ("at_rest", "!at_rest",
   "active && has_target"), so evaluating it is a walk of the same
   descriptor. Nothing is inferred in the other direction: reading places
   every key it can name, and the guard is a plain bool key (§16.2). */
static SCHEMA_UNUSED int table_json_guard_holds( const void * base, const TableTypeInfo * info, const char * guard )
{
    const char * p = guard;
    for ( ;; )
    {
        int want = 1;
        const char * start;
        size_t length;
        int value = 0;
        int32_t i;
        while ( *p == ' ' || *p == '&' ) { p++; }
        if ( *p == 0 ) { return 1; }
        if ( *p == '!' ) { want = 0; p++; }
        start = p;
        while ( *p != 0 && *p != ' ' && *p != '&' ) { p++; }
        length = (size_t) ( p - start );
        for ( i = 0; i < info->num_fields; i++ )
        {
            const TableFieldInfo * f = &info->fields[i];
            if ( strlen( f->name ) == length && strncmp( f->name, start, length ) == 0 )
            {
                value = table_json_get_raw( (const uint8_t *) base + f->offset, f->elem_size ) != 0;
                break;
            }
        }
        if ( value != want ) { return 0; }
    }
}

/* ---- writing ----

   The writer sink MEASURES when the buffer is NULL and WRITES when it is
   not, over one code path — so measure and write agree byte for byte, the
   wire's invariant (§9) carried across. */
typedef struct TableJsonOut
{
    char * buffer;
    int64_t capacity;
    int64_t offset;
    int overflow;
    /* storage that is not text (ill-formed UTF-8, an unpaired surrogate)
       refuses the whole write (docs/SPEC-TABLES.md §16.14 W0) */
    int invalid;
    void * graph;
} TableJsonOut;

static SCHEMA_UNUSED void table_json_raw( TableJsonOut * out, const char * data, int64_t count )
{
    if ( out->buffer != NULL )
    {
        if ( out->offset + count > out->capacity ) { out->overflow = 1; return; }
        memcpy( out->buffer + out->offset, data, (size_t) count );
    }
    out->offset += count;
}

static SCHEMA_UNUSED void table_json_put( TableJsonOut * out, char c ) { table_json_raw( out, &c, 1 ); }

static SCHEMA_UNUSED void table_json_text( TableJsonOut * out, const char * s ) { table_json_raw( out, s, (int64_t) strlen( s ) ); }

static SCHEMA_UNUSED void table_json_line( TableJsonOut * out, int32_t depth )
{
    int32_t i;
    table_json_put( out, '\n' );
    for ( i = 0; i < depth; i++ ) { table_json_raw( out, "  ", 2 ); }
}

static SCHEMA_UNUSED const char * table_json_base64_alphabet( void )
{
    return "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
}

/* Byte-indexed sextets; -1 is invalid, including NUL and high bytes. */
static SCHEMA_UNUSED int32_t table_json_base64_value( uint8_t c )
{
    static const int8_t values[256] = {
        -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
        -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
        -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, 62, -1, -1, -1, 63,
        52, 53, 54, 55, 56, 57, 58, 59, 60, 61, -1, -1, -1, -1, -1, -1,
        -1,  0,  1,  2,  3,  4,  5,  6,  7,  8,  9, 10, 11, 12, 13, 14,
        15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, -1, -1, -1, -1, -1,
        -1, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40,
        41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, -1, -1, -1, -1, -1,
        -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
        -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
        -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
        -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
        -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
        -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
        -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
        -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
    };
    return values[c];
}

static SCHEMA_UNUSED void table_json_write_base64( TableJsonOut * out, const uint8_t * data, int32_t length )
{
    const char * alphabet = table_json_base64_alphabet();
    int32_t i = 0;
    table_json_put( out, '"' );
    for ( ; length - i >= 3; i += 3 )
    {
        uint32_t triple = ( (uint32_t) data[i] << 16 ) | ( (uint32_t) data[i+1] << 8 ) | (uint32_t) data[i+2];
        char quad[4];
        quad[0] = alphabet[ ( triple >> 18 ) & 0x3f ];
        quad[1] = alphabet[ ( triple >> 12 ) & 0x3f ];
        quad[2] = alphabet[ ( triple >> 6 ) & 0x3f ];
        quad[3] = alphabet[ triple & 0x3f ];
        table_json_raw( out, quad, 4 );
    }
    if ( i < length )
    {
        int32_t left = length - i;
        uint32_t triple = (uint32_t) data[i] << 16;
        char quad[4];
        if ( left == 2 ) { triple |= (uint32_t) data[i+1] << 8; }
        quad[0] = alphabet[ ( triple >> 18 ) & 0x3f ];
        quad[1] = alphabet[ ( triple >> 12 ) & 0x3f ];
        quad[2] = '=';
        quad[3] = '=';
        if ( left == 2 ) { quad[2] = alphabet[ ( triple >> 6 ) & 0x3f ]; }
        table_json_raw( out, quad, 4 );
    }
    table_json_put( out, '"' );
}

/* One UTF-8 sequence at s, or -1 when the bytes there are not one. Rejects
   the lot: a stray continuation, an overlong form, a surrogate half, and
   anything past U+10FFFF. */
static SCHEMA_UNUSED int32_t table_json_utf8( const char * s, int32_t remaining, int32_t * width )
{
    unsigned char lead = (unsigned char) s[0];
    int32_t want = 0;
    int32_t code = 0;
    int32_t i;
    if ( lead < 0x80 ) { *width = 1; return lead; }
    else if ( lead >= 0xc2 && lead <= 0xdf ) { want = 2; code = lead & 0x1f; }
    else if ( lead >= 0xe0 && lead <= 0xef ) { want = 3; code = lead & 0x0f; }
    else if ( lead >= 0xf0 && lead <= 0xf4 ) { want = 4; code = lead & 0x07; }
    else { return -1; }
    if ( remaining < want ) { return -1; }
    for ( i = 1; i < want; i++ )
    {
        unsigned char next = (unsigned char) s[i];
        if ( ( next & 0xc0 ) != 0x80 ) { return -1; }
        code = ( code << 6 ) | ( next & 0x3f );
    }
    if ( want == 3 && code < 0x800 ) { return -1; }          /* overlong */
    if ( want == 4 && code < 0x10000 ) { return -1; }        /* overlong */
    if ( code >= 0xd800 && code <= 0xdfff ) { return -1; }   /* a surrogate half */
    if ( code > 0x10ffff ) { return -1; }
    *width = want;
    return code;
}

/* A JSON text must be valid UTF-8 (RFC 8259 section 8.1), and no read puts
   anything else into storage, so a byte that is not part of a well-formed
   sequence was put there by a program: the write REFUSES (invalid_value,
   docs/SPEC-TABLES.md §16.3, §16.14 W0) and nothing is replaced. */
static SCHEMA_UNUSED void table_json_write_string( TableJsonOut * out, const char * s, int32_t length )
{
    static const char hex[] = "0123456789abcdef";
    int32_t i;
    table_json_put( out, '"' );
    for ( i = 0; i < length; i++ )
    {
        unsigned char c = (unsigned char) s[i];
        /* A zero byte is not text for this writer either (docs/SPEC-TABLES.md
           §16.3, §16.14 W0): no read stores U+0000, so a program-built value
           holding one is off the write contract (docs/SPEC.md §5.1 row 8).
           C is an assert leg, so the refusal is a debug assert. */
        schema_assert( c != 0 );
        switch ( c )
        {
            case '"':  table_json_raw( out, "\\\"", 2 ); break;
            case '\\': table_json_raw( out, "\\\\", 2 ); break;
            case '\b': table_json_raw( out, "\\b", 2 ); break;
            case '\f': table_json_raw( out, "\\f", 2 ); break;
            case '\n': table_json_raw( out, "\\n", 2 ); break;
            case '\r': table_json_raw( out, "\\r", 2 ); break;
            case '\t': table_json_raw( out, "\\t", 2 ); break;
            default:
                if ( c < 0x20 )
                {
                    char escape[6];
                    escape[0] = '\\'; escape[1] = 'u'; escape[2] = '0'; escape[3] = '0';
                    escape[4] = hex[ c >> 4 ]; escape[5] = hex[ c & 0xf ];
                    table_json_raw( out, escape, 6 );
                }
                else if ( c < 0x80 )
                {
                    table_json_put( out, (char) c );
                }
                else
                {
                    int32_t width = 0;
                    if ( table_json_utf8( s + i, length - i, &width ) < 0 )
                    {
                        out->invalid = 1; /* not text: the write refuses (§16.14 W0) */
                    }
                    else
                    {
                        table_json_raw( out, s + i, width );
                        i += width - 1;
                    }
                }
                break;
        }
    }
    table_json_put( out, '"' );
}

static SCHEMA_UNUSED void table_json_write_unsigned( TableJsonOut * out, uint64_t value )
{
    char digits[24];
    char text[24];
    int32_t n = 0;
    int32_t i;
    do
    {
        digits[n++] = (char) ( '0' + (int) ( value % 10 ) );
        value /= 10;
    } while ( value != 0 );
    for ( i = 0; i < n; i++ ) { text[i] = digits[n - 1 - i]; }
    table_json_raw( out, text, n );
}

static SCHEMA_UNUSED void table_json_write_signed( TableJsonOut * out, int64_t value )
{
    if ( value < 0 )
    {
        table_json_put( out, '-' );
        table_json_write_unsigned( out, (uint64_t) 0 - (uint64_t) value );
        return;
    }
    table_json_write_unsigned( out, (uint64_t) value );
}

/* A float writes at the SHORTEST precision that reads back as the same value
   at the field's own width, so a round trip is exact and a text stays
   readable. Non-finite values have no JSON spelling at all, and the writer
   REFUSES rather than losing one silently — the same rule measure and save
   already apply to an enum value no variant names (§5). */
static SCHEMA_UNUSED void table_json_write_wide_digits( TableJsonOut * out, const void * storage, const TableFieldInfo * f )
{
    int is_signed = table_json_kind_wide_signed( f->kind );
    TableJsonWide v = table_json_wide_load( storage, f->elem_size, is_signed );
    if ( is_signed && table_json_wide_negative( v ) )
    {
        table_json_put( out, '-' );
        v = table_json_wide_neg( v );
    }
    int frac = f->frac_bits;
    TableJsonWide whole = table_json_wide_shr( v, frac );
    char digits[40];
    int32_t n = 0;
    do
    {
        digits[n++] = (char) ( '0' + (int) table_json_wide_div( &whole, 10 ) );
    } while ( !table_json_wide_zero( whole ) );
    char text[40];
    for ( int32_t i = 0; i < n; i++ ) { text[i] = digits[n - 1 - i]; }
    table_json_raw( out, text, n );
    if ( !table_json_kind_fixed( f->kind ) ) { return; }
    table_json_put( out, '.' );
    // the fraction bits alone: v with everything at and above bit F cleared
    TableJsonWide fraction = v;
    if ( frac < 64 ) { fraction.hi = 0; fraction.lo &= ( (uint64_t) ( 1 ) << frac ) - 1; }
    else { fraction.hi &= ( (uint64_t) ( 1 ) << ( frac - 64 ) ) - 1; }
    if ( frac == 0 ) { fraction.lo = 0; }
    if ( table_json_wide_zero( fraction ) )
    {
        table_json_put( out, '0' );
        return;
    }
    while ( !table_json_wide_zero( fraction ) )
    {
        // ×10: the digit is what lands at and above bit F, including the
        // carry out of 128 bits when F leaves no room for it below
        uint32_t carry = table_json_wide_mul_add( &fraction, 10, 0 );
        uint64_t digit = table_json_wide_shr( fraction, frac ).lo;
        if ( frac > 64 ) { digit |= (uint64_t) ( carry ) << ( 128 - frac ); }
        table_json_put( out, (char) ( '0' + (int) digit ) );
        if ( frac < 64 ) { fraction.hi = 0; fraction.lo &= ( (uint64_t) ( 1 ) << frac ) - 1; }
        else { fraction.hi &= ( (uint64_t) ( 1 ) << ( frac - 64 ) ) - 1; }
    }
}

/* a kind wider than 32 bits is a STRING of decimal digits (§16.2); one of 32
   bits and under is a bare number. */
static SCHEMA_UNUSED void table_json_write_wide( TableJsonOut * out, const void * storage, const TableFieldInfo * f )
{
    if ( !table_json_kind_wide_integer( f->kind ) )
    {
        table_json_write_wide_digits( out, storage, f );
        return;
    }
    table_json_put( out, '"' );
    table_json_write_wide_digits( out, storage, f );
    table_json_put( out, '"' );
}


static SCHEMA_UNUSED int table_json_write_float( TableJsonOut * out, double value, int single )
{
    char text[64];
    int low = single ? 6 : 15;
    int high = single ? 9 : 17;
    int length = 0;
    int digits;
    if ( !table_json_finite( value ) ) { return 0; }
    for ( digits = low; ; digits++ )
    {
        length = table_json_format_g( text, sizeof( text ), digits, value );
        if ( length <= 0 || length >= (int) sizeof( text ) ) { return 0; }
        if ( digits >= high ) { break; }
        if ( single )
        {
            if ( (double) table_json_strtof( text ) == value ) { break; }
        }
        else
        {
            if ( table_json_strtod( text ) == value ) { break; }
        }
    }
    table_json_raw( out, text, length );
    return 1;
}

static SCHEMA_UNUSED void schema_table_json_civil_from_days_( int64_t z, int * year, int * month, int * day )
{
    int64_t era, doe, yoe, y, doy, mp, d, m;
    z += 719468;
    era = ( z >= 0 ? z : z - 146096 ) / 146097;
    doe = z - era * 146097;
    yoe = ( doe - doe / 1460 + doe / 36524 - doe / 146096 ) / 365;
    y = yoe + era * 400;
    doy = doe - ( 365 * yoe + yoe / 4 - yoe / 100 );
    mp = ( 5 * doy + 2 ) / 153;
    d = doy - ( 153 * mp + 2 ) / 5 + 1;
    m = mp < 10 ? mp + 3 : mp - 9;
    *year = (int) ( y + ( m <= 2 ? 1 : 0 ) );
    *month = (int) m;
    *day = (int) d;
}

static SCHEMA_UNUSED int schema_table_json_write_timestamp_( TableJsonOut * out, const void * storage )
{
    int64_t nanos = 0, seconds, fraction, days, second_of_day;
    int year = 0, month = 0, day = 0, hour, minute, second, length;
    char text[48];
    memcpy( &nanos, storage, sizeof( nanos ) );
    seconds = nanos / 1000000000;
    fraction = nanos % 1000000000;
    if ( fraction < 0 ) { fraction += 1000000000; seconds -= 1; }
    days = seconds / 86400;
    second_of_day = seconds % 86400;
    if ( second_of_day < 0 ) { second_of_day += 86400; days -= 1; }
    schema_table_json_civil_from_days_( days, &year, &month, &day );
    hour = (int) ( second_of_day / 3600 );
    minute = (int) ( ( second_of_day / 60 ) % 60 );
    second = (int) ( second_of_day % 60 );
    length = snprintf( text, sizeof( text ), "%04d-%02d-%02dT%02d:%02d:%02d", year, month, day, hour, minute, second );
    if ( length <= 0 || length >= (int) sizeof( text ) ) { return 0; }
    table_json_put( out, '"' );
    table_json_raw( out, text, length );
    if ( fraction != 0 )
    {
        char digits[32];
        int placed = 9;
        snprintf( digits, sizeof( digits ), "%09lld", (long long) fraction );
        while ( placed > 1 && digits[placed - 1] == '0' ) { placed--; }
        table_json_put( out, '.' );
        table_json_raw( out, digits, placed );
    }
    table_json_put( out, 'Z' );
    table_json_put( out, '"' );
    return 1;
}

static SCHEMA_UNUSED int table_json_write_value( TableJsonOut * out, const void * base, const TableTypeInfo * info, int32_t depth );

/* one scalar, at one storage address: a nested object, a union, a
   vocabulary, or a number */
static SCHEMA_UNUSED int table_json_write_field( TableJsonOut * out, const void * base, const TableFieldInfo * f, int32_t depth );
#ifdef SCHEMA_TABLE_SEQUENCE_RUNTIME
static SCHEMA_UNUSED int table_json_write_list(TableJsonOut * out,const void * storage,const TableFieldInfo * f,int32_t depth);
#ifdef SCHEMA_TABLE_MAP_RUNTIME
static SCHEMA_UNUSED int table_json_write_map(TableJsonOut * out,const void * storage,const TableFieldInfo * f,int32_t depth);
#endif
#endif
#ifdef SCHEMA_TABLE_GRAPH_RUNTIME
static SCHEMA_UNUSED int table_json_write_pointer( TableJsonOut * out, const void * slot, const TableFieldInfo * f, int32_t depth );
#else
static SCHEMA_UNUSED int table_json_write_pointer( TableJsonOut * out, const void * slot, const TableFieldInfo * f, int32_t depth )
{ (void)out; (void)slot; (void)f; (void)depth; return 0; }
#endif
#ifdef SCHEMA_TABLE_UNBOUNDED_TEXT_RUNTIME
static SCHEMA_UNUSED int schema_table_json_write_unbounded_text_( TableJsonOut * out, const void * slot );
#endif
static SCHEMA_UNUSED int schema_table_json_write_text_element_( TableJsonOut * out, const void * p, const TableFieldInfo * f )
{
    const TableFieldInfo * v = &f->table->fields[0];
    int32_t n;
    if ( f->text_list == 2 && table_json_get_raw( (const uint8_t *) p + v->present_offset, 1 ) == 0 )
    {
        table_json_raw( out, "null", 4 );
        return 1;
    }
#ifdef SCHEMA_TABLE_UNBOUNDED_TEXT_RUNTIME
    if ( !v->counted ) { return schema_table_json_write_unbounded_text_( out, (const uint8_t *) p + v->offset ); }
#endif
    if ( !table_json_count_in_contract( p, v ) ) { return 0; }
    n = table_json_count( p, v );
    table_json_write_string( out, (const char *) p + v->offset, n );
    return 1;
}

static SCHEMA_UNUSED int64_t schema_table_json_text_bytes_( const void * p, int32_t count, const TableFieldInfo * f )
{
    const TableFieldInfo * v = &f->table->fields[0];
    int64_t spent = 0;
    int32_t i;
    for ( i = 0; i < count; i++ )
    {
        const uint8_t * e = (const uint8_t *) p + (int64_t) i * f->elem_size;
        int32_t n;
        if ( f->text_list == 2 && table_json_get_raw( e + v->present_offset, 1 ) == 0 ) { continue; }
        n = table_json_count( e, v );
        if ( n > 0 ) { spent += (int64_t) n; }
    }
    return spent;
}

static SCHEMA_UNUSED int table_json_write_scalar( TableJsonOut * out, const void * storage, const TableFieldInfo * f, int32_t depth )
{
    if ( f->text_list != 0 ) { return schema_table_json_write_text_element_( out, storage, f ); }
    if ( f->kind == 17 ) { return table_json_write_pointer(out,storage,f,depth); }
    if ( f->arms != NULL )
    {
        /* a union is an object with ONE key, the arm's name; None is {} */
        const TableUnionInfo * arms = f->arms;
        uint64_t tag = table_json_get_raw( (const uint8_t *) storage + arms->tag_offset, arms->tag_size );
        const char * arm;
        /* the union's object, None's {} included, is a container the read
           counts, so the write refuses it past the cap (§16.14 W2) */
        if ( depth > kTableJsonMaxDepth ) { return 0; }
        if ( tag == 0 )
        {
            table_json_raw( out, "{}", 2 );
            return 1;
        }
        if ( (int64_t) tag > f->enum_max )
        {
            return 0; /* a tag no arm names, exactly as measure refuses it */
        }
        arm = table_json_variant_name( f, tag );
        /* and refuse on the NAME, not merely on the bound: §16.2 says a value
           no variant NAMES is refused, so the check is the name. */
        if ( arm == NULL ) { return 0; }
        table_json_put( out, '{' );
        table_json_line( out, depth + 1 );
        table_json_write_string( out, arm, (int32_t) strlen( arm ) );
        table_json_raw( out, ": ", 2 );
        if ( arms->arms[tag].field != NULL ) {
            if ( !table_json_write_field( out, storage, arms->arms[tag].field, depth+1 ) ) { return 0; }
        } else if ( arms->arms[tag].table == NULL ) { table_json_raw( out, "null", 4 ); }
        else if ( !table_json_write_value( out, (const uint8_t *) storage + arms->arms[tag].offset, arms->arms[tag].table, depth + 1 ) )
        {
            return 0;
        }
        table_json_line( out, depth );
        table_json_put( out, '}' );
        return 1;
    }
    if ( f->kind == 13 )
    {
        return table_json_write_value( out, storage, f->table, depth );
    }
    if ( table_json_is_enum( f ) )
    {
        uint64_t value = table_json_get_raw( storage, f->elem_size );
        const char * name;
        /* a value no variant names has no text spelling, exactly as it has no
           wire identity: the writer REFUSES rather than writing None over it,
           the rule measure and save already apply (docs/SPEC-TABLES.md §5) */
        if ( (int64_t) value > f->enum_max ) { return 0; }
        /* A DEPRECATED VARIANT IS NEVER WRITTEN (docs/SPEC-TABLES.md §2.15):
           a write-side check, so a debug assert in this language (SPEC.md §5.1) */
        schema_assert( f->enum_deprecated == NULL || f->enum_deprecated[value] == 0 );
        if ( value != 0 && table_json_variant_name( f, value ) == NULL ) { return 0; }
        name = table_json_variant_name( f, value );
        if ( name == NULL ) { return 0; }
        table_json_write_string( out, name, (int32_t) strlen( name ) );
        return 1;
    }
    if ( table_json_is_flags( f ) )
    {
        uint64_t bits = table_json_get_raw( storage, f->elem_size );
        int first = 1;
        int64_t bit;
        /* a flags value is an array of names, a container the read counts,
           [] included, so the write refuses it past the cap (§16.14 W2) */
        if ( depth > kTableJsonMaxDepth ) { return 0; }
        if ( bits == 0 )
        {
            table_json_raw( out, "[]", 2 );
            return 1;
        }
        table_json_put( out, '[' );
        for ( bit = 0; bit < 64; bit++ )
        {
            const char * name;
            if ( ( bits & ( (uint64_t) 1 << bit ) ) == 0 ) { continue; }
            if ( bit > f->enum_max )
            {
                return 0; /* a bit no variant names has no text spelling */
            }
            name = table_json_variant_name( f, (uint64_t) bit );
            if ( name == NULL ) { return 0; }
            if ( !first ) { table_json_put( out, ',' ); }
            first = 0;
            table_json_line( out, depth + 1 );
            table_json_write_string( out, name, (int32_t) strlen( name ) );
        }
        table_json_line( out, depth );
        table_json_put( out, ']' );
        return 1;
    }
    if ( table_json_kind_wide( f->kind ) || table_json_kind_wide_integer( f->kind ) )
    {
        if ( !table_json_wide_in_contract( storage, f ) ) { return 0; }
        table_json_write_wide( out, storage, f );
        return 1;
    }
    if ( f->has_range && f->kind >= 2 && f->kind <= 9 )
    {
        if ( f->wide != NULL )
        {
            if ( !table_json_wide_in_contract( storage, f ) ) { return 0; }
        }
        else if ( f->kind <= 5 )
        {
            double val = (double) table_json_get_signed( storage, f->elem_size );
            if ( val < f->range_min || val > f->range_max ) { return 0; }
        }
        else
        {
            double val = (double) table_json_get_raw( storage, f->elem_size );
            if ( val < f->range_min || val > f->range_max ) { return 0; }
        }
    }
    switch ( f->kind )
    {
        case 1:
            table_json_text( out, table_json_get_raw( storage, f->elem_size ) != 0 ? "true" : "false" );
            return 1;
        case 10:
        {
            float v = 0.0f;
            uint32_t bits = 0;
            memcpy( &v, storage, sizeof( v ) );
            if ( f->has_range && ( v < (float) f->range_min || v > (float) f->range_max ) ) { return 0; }
            /* A COMPRESSED FLOAT'S -0 IS WRITTEN AS +0 (docs/SPEC-TABLES.md
               §3.3; docs/rulings.json fixed-compressed-negzero), tested on the
               bits so a NaN still reaches the writer's refusal */
            memcpy( &bits, &v, sizeof( bits ) );
            if ( f->has_range && bits == 0x80000000u ) { v = 0.0f; }
            return table_json_write_float( out, (double) v, 1 );
        }
        case 11:
        {
            double v = 0.0;
            uint64_t bits = 0;
            memcpy( &v, storage, sizeof( v ) );
            if ( f->has_range && ( v < f->range_min || v > f->range_max ) ) { return 0; }
            memcpy( &bits, &v, sizeof( bits ) );
            if ( f->has_range && bits == 0x8000000000000000ull ) { v = 0.0; } /* a compressed float's -0 is written as +0 (§3.3) */
            return table_json_write_float( out, v, 0 );
        }
        case 36:
            return schema_table_json_write_timestamp_( out, storage );
        case 2: case 3: case 4: case 5:
            table_json_write_signed( out, table_json_get_signed( storage, f->elem_size ) );
            return 1;
        default:
            table_json_write_unsigned( out, table_json_get_raw( storage, f->elem_size ) );
            return 1;
    }
}

static SCHEMA_UNUSED int table_json_write_field( TableJsonOut * out, const void * base, const TableFieldInfo * f, int32_t depth )
{
    const uint8_t * storage = (const uint8_t *) base + f->offset;
#ifdef SCHEMA_TABLE_SEQUENCE_RUNTIME
    if(f->sequence==1) { return table_json_write_list(out,storage,f,depth); }
#ifdef SCHEMA_TABLE_MAP_RUNTIME
    if(f->sequence==2) { return table_json_write_map(out,storage,f,depth); }
#endif
#endif
    if ( !table_json_count_in_contract( base, f ) ) { return 0; }
    if ( f->kind == 12 && f->text_list == 0 )
    {
#ifdef SCHEMA_TABLE_UNBOUNDED_TEXT_RUNTIME
        if ( !f->counted ) { return schema_table_json_write_unbounded_text_( out, storage ); }
#endif
        table_json_write_string( out, (const char *) storage, table_json_count( base, f ) );
        return 1;
    }
    if ( table_json_is_bytes( f ) )
    {
        table_json_write_base64( out, storage, table_json_count( base, f ) );
        return 1;
    }
    if ( table_json_is_keyed( f ) )
    {
        /* one entry per SLOT, keyed by the variant that owns it, so inserting
           a variant next season moves nothing in the text either. Slot i holds
           the key i + 1: nothing is stored for None, so nothing is written for it. */
        int first = 1;
        int64_t slot;
        /* the keyed object, an empty {} included, is a container the read
           counts, so the write refuses it past the cap (§16.14 W2) */
        if ( depth > kTableJsonMaxDepth ) { return 0; }
        table_json_put( out, '{' );
        for ( slot = 0; slot < f->array_bound; slot++ )
        {
            const char * key;
            if ( !table_json_keyed_slot_valid( f, slot ) ) { continue; }
            if ( !first ) { table_json_put( out, ',' ); }
            first = 0;
            table_json_line( out, depth + 1 );
            key = table_json_key_name( f, table_json_keyed_slot_key( slot ) );
            table_json_write_string( out, key, (int32_t) strlen( key ) );
            table_json_raw( out, ": ", 2 );
            if ( !table_json_write_scalar( out, storage + slot * f->elem_size, f, depth + 1 ) )
            {
                return 0;
            }
        }
        if ( first ) { table_json_raw( out, "}", 1 ); return 1; }
        table_json_line( out, depth );
        table_json_put( out, '}' );
        return 1;
    }
    if ( f->is_array )
    {
        int32_t count = table_json_count( base, f );
        int32_t i;
        /* the array, an empty [] included, is a container the read counts,
           so the write refuses it past the cap (§16.14 W2) */
        if ( depth > kTableJsonMaxDepth ) { return 0; }
        if ( f->text_total > 0 && schema_table_json_text_bytes_( storage, count, f ) > f->text_total )
        {
            return 0;
        }
        if ( count == 0 )
        {
            table_json_raw( out, "[]", 2 );
            return 1;
        }
        table_json_put( out, '[' );
        for ( i = 0; i < count; i++ )
        {
            if ( i > 0 ) { table_json_put( out, ',' ); }
            table_json_line( out, depth + 1 );
            if ( !table_json_write_scalar( out, storage + (int64_t) i * f->elem_size, f, depth + 1 ) )
            {
                return 0;
            }
        }
        table_json_line( out, depth );
        table_json_put( out, ']' );
        return 1;
    }
    return table_json_write_scalar( out, storage, f, depth );
}

/* One instance, every field, in DECLARATION ORDER, defaults included — a
   text is for people and tools, and a text that elides is a text a reader
   has to know the schema to complete. */
static SCHEMA_UNUSED int table_json_write_fields( TableJsonOut * out, const void * base, const TableTypeInfo * info, int32_t depth, int * any )
{
    if ( depth > kTableJsonMaxDepth ) { return 0; }
    int32_t i;
    for ( i = 0; i < info->num_fields; i++ )
    {
        const TableFieldInfo * f = &info->fields[i];
        if ( f->guard[0] != 0 && !table_json_guard_holds( base, info, f->guard ) ) { continue; }
        /* an ABSENT optional writes no key: presence of the key IS the
           presence (§16.2), so an absent field is an absent key and nothing
           else would read back as absent */
        if ( f->optional &&
             table_json_get_raw( (const uint8_t *) base + f->present_offset, 1 ) == 0 )
        {
            continue;
        }
        if ( !*any ) { table_json_put( out, '{' ); }
        else { table_json_put( out, ',' ); }
        *any = 1;
        table_json_line( out, depth + 1 );
        table_json_write_string( out, f->json, (int32_t) strlen( f->json ) );
        table_json_raw( out, ": ", 2 );
        if ( !table_json_write_field( out, base, f, depth + 1 ) ) { return 0; }
    }
    return 1;
}

static SCHEMA_UNUSED int table_json_write_value( TableJsonOut * out, const void * base, const TableTypeInfo * info, int32_t depth )
{
    int any = 0;
    if ( info->json_array && info->num_fields == 1 ) { return table_json_write_field( out, base, &info->fields[0], depth ); }
    if ( !table_json_write_fields(out,base,info,depth,&any) ) { return 0; }
    if ( !any ) { table_json_raw(out,"{}",2); return 1; }
    table_json_line(out,depth); table_json_put(out,'}'); return 1;
}

/* ---- reading ---- */

/* the read's one pool of repeated-key sets (the keys of one object, below) */
typedef struct TableJsonKeyPool TableJsonKeyPool;

typedef struct TableJsonIn
{
    const char * text;
    int64_t size;
    int64_t pos;
    TableReport * report;
    int bad; /* the text is not JSON: the walk stops and keeps what it placed */
    void * graph;
    TableJsonKeyPool * pool; /* NULL: the walk's key sets live on the heap */
    char key_buf[kTableJsonMaxKey];
} TableJsonIn;

/* A COMMENT IS TEXT (docs/SPEC-TABLES.md §16.2, §16.3): the bytes inside a line
   or block comment are well-formed UTF-8 and hold no NUL. A comment carrying an
   ill-formed sequence or a zero byte is not JSON and refuses the read, exactly
   as a byte at a string site does. Linear in the comment's length. */
static SCHEMA_UNUSED int table_json_comment_text( const char * s, int64_t length )
{
    int64_t i = 0;
    while ( i < length )
    {
        unsigned char c = (unsigned char) s[i];
        int32_t width = 0;
        int64_t left = length - i;
        if ( c == 0 ) { return 0; }
        if ( c < 0x80 ) { i++; continue; }
        if ( table_json_utf8( s + i, left > 4 ? 4 : (int32_t) left, &width ) < 0 ) { return 0; }
        i += width;
    }
    return 1;
}

static SCHEMA_UNUSED void table_json_space( TableJsonIn * in )
{
    while ( in->pos < in->size )
    {
        char c = in->text[in->pos];
        if ( c == ' ' || c == '\t' || c == '\n' || c == '\r' ) { in->pos++; continue; }
        /* SPEC-TABLES 16.2: comments are whitespace on read, and their bytes are text. */
        if ( c == '/' && in->pos + 1 < in->size && in->text[in->pos + 1] == '/' )
        {
            int64_t start;
            in->pos += 2;
            start = in->pos;
            while ( in->pos < in->size && in->text[in->pos] != '\n' ) { in->pos++; }
            if ( !table_json_comment_text( in->text + start, in->pos - start ) ) { in->bad = 1; return; }
            continue;
        }
        if ( c == '/' && in->pos + 1 < in->size && in->text[in->pos + 1] == '*' )
        {
            int64_t at = in->pos + 2;
            while ( at + 1 < in->size && !(in->text[at] == '*' && in->text[at + 1] == '/') ) { at++; }
            if ( at + 1 >= in->size ) { in->bad = 1; in->pos = in->size; return; }
            if ( !table_json_comment_text( in->text + in->pos + 2, at - ( in->pos + 2 ) ) ) { in->bad = 1; return; }
            in->pos = at + 2;
            continue;
        }
        if ( c == '/' ) { in->bad = 1; }
        return;
    }
}

static SCHEMA_UNUSED char table_json_peek( TableJsonIn * in )
{
    table_json_space( in );
    return in->pos < in->size ? in->text[in->pos] : 0;
}

/* the shape of the value sitting at the cursor, without consuming it */
static SCHEMA_UNUSED char table_json_value_shape( TableJsonIn * in )
{
    char c = table_json_peek( in );
    switch ( c )
    {
        case '{': return 'o';
        case '[': return 'a';
        case '"': return 's';
        case 't': case 'f': return 'b';
        case 'n': return 'z';
        case 0: return 0;
        default: return 'n';
    }
}

static SCHEMA_UNUSED int table_json_literal( TableJsonIn * in, const char * word )
{
    int64_t length = (int64_t) strlen( word );
    if ( in->pos + length > in->size || memcmp( in->text + in->pos, word, (size_t) length ) != 0 )
    {
        in->bad = 1;
        return 0;
    }
    in->pos += length;
    return 1;
}

/* one \uXXXX escape body; -1 when the four hex digits are not there */
static SCHEMA_UNUSED int table_json_hex4( TableJsonIn * in )
{
    int value = 0;
    int i;
    if ( in->pos + 4 > in->size ) { return -1; }
    for ( i = 0; i < 4; i++ )
    {
        char c = in->text[in->pos + i];
        int digit;
        if ( c >= '0' && c <= '9' ) { digit = c - '0'; }
        else if ( c >= 'a' && c <= 'f' ) { digit = c - 'a' + 10; }
        else if ( c >= 'A' && c <= 'F' ) { digit = c - 'A' + 10; }
        else { return -1; }
        value = ( value << 4 ) | digit;
    }
    in->pos += 4;
    return value;
}

/* THE JSON LAYER DECIDES FIRST in a base64 body (docs/SPEC-TABLES.md §16.2):
   c is the body byte just taken (at in->pos - 1). -1, with in->bad set, when
   it is not JSON: a raw byte below 0x20, a backslash that begins no escape,
   or a byte at or above 0x80 that begins no UTF-8 sequence (string_not_utf8,
   §16.3). 0 when it begins valid JSON whose decoded character is never a
   base64 symbol, a UTF-8 sequence or an escape of a character at or above
   U+0080, consumed whole. 1, with *decoded set, when it decodes to one ASCII
   character, the byte alone or an escape consumed whole (\/ is a solidus, so an
   escaped quote cannot end the body): the base64 grammar judges the string's
   DECODED value. */
static SCHEMA_UNUSED int table_json_base64_step( TableJsonIn * in, char c, char * decoded )
{
    if ( (unsigned char) c < 0x20 ) { in->bad = 1; return -1; }
    if ( c == '\\' )
    {
        char escape;
        int code;
        if ( in->pos >= in->size ) { in->bad = 1; return -1; }
        escape = in->text[in->pos++];
        switch ( escape )
        {
            case '"': case '\\': case '/': *decoded = escape; return 1;
            case 'b': *decoded = '\b'; return 1;
            case 'f': *decoded = '\f'; return 1;
            case 'n': *decoded = '\n'; return 1;
            case 'r': *decoded = '\r'; return 1;
            case 't': *decoded = '\t'; return 1;
            case 'u':
                code = table_json_hex4( in );
                if ( code < 0 ) { in->bad = 1; return -1; }
                if ( code >= 0x80 ) { return 0; }
                *decoded = (char) code;
                return 1;
            default: in->bad = 1; return -1;
        }
    }
    if ( (unsigned char) c >= 0x80 )
    {
        int32_t width = 0;
        int64_t left = in->size - ( in->pos - 1 );
        if ( table_json_utf8( in->text + in->pos - 1, left > 4 ? 4 : (int32_t) left, &width ) < 0 ) { in->bad = 1; return -1; }
        in->pos += width - 1;
        return 0;
    }
    *decoded = c;
    return 1;
}

/* A base64 body (docs/SPEC-TABLES.md §16.2, §16.8): the JSON string at the
   cursor, decoded first, then held to CANONICAL base64, the standard alphabet,
   padded, pad bits zero, exactly the text the writer writes. -1, with in->bad
   set, when the text is not JSON. 0 when the decoded value is not canonical,
   with *reason the refusal: the wrong kind when it does not decode at all,
   base64_not_canonical when it decodes but is another spelling. 1 when it is
   canonical, with *mark its first body byte and *length its decoded bytes.
   On 0 and 1 the cursor is past the closing quote. Nothing is stored. */
static SCHEMA_UNUSED int table_json_base64_scan( TableJsonIn * in, int64_t * mark, int64_t * length, int * reason )
{
    int64_t symbols = 0;
    int64_t pad = 0;
    int32_t last = 0;
    int damaged = 0;
    if ( table_json_peek( in ) != '"' ) { in->bad = 1; return -1; }
    in->pos++;
    *mark = in->pos;
    for ( ;; )
    {
        char c;
        char decoded = 0;
        int32_t val;
        int step;
        if ( in->pos >= in->size ) { in->bad = 1; return -1; }
        c = in->text[in->pos++];
        if ( c == '"' ) { break; }
        step = table_json_base64_step( in, c, &decoded );
        if ( step < 0 ) { return -1; }
        if ( step == 0 ) { damaged = 1; continue; }
        if ( damaged ) { continue; }
        if ( decoded == '=' ) { pad++; continue; }
        if ( pad > 0 ) { damaged = 1; continue; }
        val = table_json_base64_value( (uint8_t) decoded );
        if ( val < 0 ) { damaged = 1; continue; }
        last = val;
        symbols++;
    }
    if ( damaged || symbols % 4 == 1 || ( pad > 0 && ( pad > 2 || ( symbols + pad ) % 4 != 0 ) ) )
    {
        *reason = SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
        return 0;
    }
    /* it decodes; the canonical spelling pads the last group whole and
       leaves the bits its last symbol carries past the last byte zero */
    if ( ( symbols + pad ) % 4 != 0 || ( symbols % 4 == 2 && ( last & 0x0f ) != 0 ) || ( symbols % 4 == 3 && ( last & 0x03 ) != 0 ) )
    {
        *reason = SCHEMA_TABLE_REFUSE_BASE64_NOT_CANONICAL;
        return 0;
    }
    *length = symbols * 6 / 8;
    return 1;
}

/* The bytes of a body table_json_base64_scan held canonical, decoded again
   from mark: at most capacity of them into out. The cursor is left where the
   scan left it. */
static SCHEMA_UNUSED void table_json_base64_decode( TableJsonIn * in, int64_t mark, uint8_t * out, int64_t capacity )
{
    int64_t end = in->pos;
    int64_t placed = 0;
    uint32_t accumulator = 0;
    int32_t held = 0;
    in->pos = mark;
    for ( ;; )
    {
        char c = in->text[in->pos++];
        char decoded = 0;
        if ( c == '"' ) { break; }
        (void) table_json_base64_step( in, c, &decoded );
        if ( decoded == '=' ) { break; }
        accumulator = ( accumulator << 6 ) | (uint32_t) table_json_base64_value( (uint8_t) decoded );
        held += 6;
        if ( held >= 8 )
        {
            held -= 8;
            if ( placed < capacity ) { out[placed++] = (uint8_t) ( ( accumulator >> held ) & 0xff ); }
        }
    }
    in->pos = end;
}

static SCHEMA_UNUSED int32_t table_json_encode_utf8( uint32_t code, char * unit )
{
    if ( code < 0x80 ) { unit[0] = (char) code; return 1; }
    if ( code < 0x800 )
    {
        unit[0] = (char) ( 0xc0 | ( code >> 6 ) );
        unit[1] = (char) ( 0x80 | ( code & 0x3f ) );
        return 2;
    }
    if ( code < 0x10000 )
    {
        unit[0] = (char) ( 0xe0 | ( code >> 12 ) );
        unit[1] = (char) ( 0x80 | ( ( code >> 6 ) & 0x3f ) );
        unit[2] = (char) ( 0x80 | ( code & 0x3f ) );
        return 3;
    }
    unit[0] = (char) ( 0xf0 | ( code >> 18 ) );
    unit[1] = (char) ( 0x80 | ( ( code >> 12 ) & 0x3f ) );
    unit[2] = (char) ( 0x80 | ( ( code >> 6 ) & 0x3f ) );
    unit[3] = (char) ( 0x80 | ( code & 0x3f ) );
    return 4;
}

/* Scan one JSON string into a caller buffer. Bytes are appended ONE CODE
   POINT AT A TIME — an escape's encoding, or a UTF-8 sequence read whole —
   so a string longer than the field is out_of_range AT A CODE POINT BOUNDARY and
   never cut through a multi-byte character. Clamping is counted, never
   fatal, exactly as it is on the wire (§4). A NULL destination scans past a
   string without keeping it. */
static SCHEMA_UNUSED int table_json_scan_unit( TableJsonIn * in, char * unit, int32_t * unit_length_out )
{
    int32_t unit_length = 0;
    *unit_length_out = 0;
    {
        if ( in->pos >= in->size ) { in->bad = 1; return 0; }
        char c = in->text[in->pos];
        if ( c == '"' ) { in->pos++; return 1; }
        if ( c == '\\' )
        {
            in->pos++;
            if ( in->pos >= in->size ) { in->bad = 1; return 0; }
            char escape = in->text[in->pos++];
            switch ( escape )
            {
                case '"':  unit[0] = '"';  unit_length = 1; break;
                case '\\': unit[0] = '\\'; unit_length = 1; break;
                case '/':  unit[0] = '/';  unit_length = 1; break;
                case 'b':  unit[0] = '\b'; unit_length = 1; break;
                case 'f':  unit[0] = '\f'; unit_length = 1; break;
                case 'n':  unit[0] = '\n'; unit_length = 1; break;
                case 'r':  unit[0] = '\r'; unit_length = 1; break;
                case 't':  unit[0] = '\t'; unit_length = 1; break;
                case 'u':
                {
                    int high = table_json_hex4( in );
                    if ( high < 0 ) { in->bad = 1; return 0; }
                    uint32_t code = (uint32_t) high;
                    if ( high >= 0xd800 && high <= 0xdbff )
                    {
                        int low = -1;
                        if ( in->pos + 2 <= in->size &&
                             in->text[in->pos] == '\\' && in->text[in->pos + 1] == 'u' )
                        {
                            in->pos += 2;
                            low = table_json_hex4( in );
                        }
                        if ( low < 0xdc00 || low > 0xdfff ) { in->bad = 1; return 0; }
                        code = 0x10000 + ( ( (uint32_t) high - 0xd800 ) << 10 ) + ( (uint32_t) low - 0xdc00 );
                    }
                    else if ( code >= 0xdc00 && code <= 0xdfff ) { in->bad = 1; return 0; }
                    unit_length = table_json_encode_utf8( code, unit );
                    break;
                }
                default: in->bad = 1; return 0;
            }
        }
        else if ( (unsigned char) c < 0x20 )
        {
            in->bad = 1; // a raw control character is not a JSON string body
            return 0;
        }
        else
        {
            // a UTF-8 sequence read WHOLE, so the clamp below can only land
            // between code points. Only bytes that ACTUALLY look like
            // continuations are taken: the wire imposes no encoding (§3), so
            // a string may legitimately hold a stray lead byte, and one at
            // the end of a text must not swallow the closing quote.
            unsigned char lead = (unsigned char) c;
            int32_t want = 1;
            if ( ( lead & 0xe0 ) == 0xc0 ) { want = 2; }
            else if ( ( lead & 0xf0 ) == 0xe0 ) { want = 3; }
            else if ( ( lead & 0xf8 ) == 0xf0 ) { want = 4; }
            unit[0] = c;
            in->pos++;
            unit_length = 1;
            while ( unit_length < want && in->pos < in->size &&
                    ( (unsigned char) in->text[in->pos] & 0xc0 ) == 0x80 )
            {
                unit[unit_length++] = in->text[in->pos++];
            }
            // A SEQUENCE THAT IS NOT A CODE POINT IS REFUSED BY NAME at every
            // string site, before any clamp (docs/SPEC-TABLES.md §16.3,
            // string_not_utf8): RFC 8259 requires a JSON text to be valid
            // UTF-8, and a silent U+FFFD would make two different texts one
            // value. The scan reads on past a clamp, so a byte at or past the
            // bound is judged too (row str-illformed-at-bound).
            int32_t checked_width = 0;
            if ( table_json_utf8( unit, unit_length, &checked_width ) < 0 )
            {
                in->bad = 1;
                return 0;
            }
        }
    }
    *unit_length_out = unit_length;
    return 1;
}


/* Scan decoded bytes independently of the field bound: escapes first, the
   UTF-8 refusal next, then the caller's capacity. Report the used UTF-8
   length; text says the string is bound for text storage, where a zero
   refuses. */
static SCHEMA_UNUSED int table_json_scan_string_as( TableJsonIn * in, char * out, int32_t capacity, int32_t * length, int text )
{
    int32_t placed = 0;
    int out_of_range = 0;
    if ( table_json_peek( in ) != '"' ) { in->bad = 1; return 0; }
    in->pos++;
    for ( ;; )
    {
        char unit[4];
        int32_t unit_length = 0;
        if ( !table_json_scan_unit( in, unit, &unit_length ) ) { return 0; }
        if ( unit_length == 0 ) { break; }
        if ( text && unit[0] == 0 ) { in->bad = 1; return 0; } /* text_holds_zero (§16.3) */
        if ( out == NULL ) { if ( placed > INT32_MAX - unit_length ) { in->bad = 1; return 0; } placed += unit_length; }
        else
        {
            if ( !out_of_range && placed <= capacity - unit_length )
            {
                memcpy( out + placed, unit, (size_t) unit_length );
                placed += unit_length;
            }
            else
            {
                out_of_range = 1;
            }
        }
    }
    if ( out_of_range ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
    if ( length != NULL ) { *length = placed; }
    return 1;
}

/* A string the read only compares by byte slice (never via NUL-terminated
   strcmp): an enum or flags variant name. Every object key and skipped string
   uses table_json_scan_text (§16.3). */
static SCHEMA_UNUSED int table_json_scan_string( TableJsonIn * in, char * out, int32_t capacity, int32_t * length )
{
    return table_json_scan_string_as( in, out, capacity, length, 0 );
}

/* A string the read PLACES IN TEXT STORAGE: a string(N) or *string value, a
   text-list element, a map key. NO READ STORES A ZERO (docs/SPEC-TABLES.md
   §16.3, text_holds_zero): a \u0000 there refuses the read. */
static SCHEMA_UNUSED int table_json_scan_text( TableJsonIn * in, char * out, int32_t capacity, int32_t * length )
{
    return table_json_scan_string_as( in, out, capacity, length, 1 );
}

/* Scan one number, to JSON's OWN grammar (RFC 8259 §6) and not to a run of
   number-ish characters:

       number = [ "-" ] int [ frac ] [ exp ]
       int    = "0" / ( digit1-9 *digit )
       frac   = "." 1*digit
       exp    = ( "e" / "E" ) [ "-" / "+" ] 1*digit

   Scanning the production is what makes a typo in an authoring file a
   DIAGNOSTIC rather than a value: "1-2" scans as 1 and leaves "-2" where the
   object expects a comma, so the text is damaged — which is what §16.2
   already promises. A permissive scan would hand "1-2" to a digit loop and
   report a clamp, and a config pipeline would never hear about it. Leading
   "+", leading zeros, ".5" and "3." are not JSON either. */
static SCHEMA_UNUSED int table_json_walk_number( TableJsonIn * in, int * integral )
{
    int whole = 1;
    table_json_space( in );
    if ( in->pos < in->size && in->text[in->pos] == '-' ) { in->pos++; }
    /* int: a lone zero, or a non-zero digit and any digits after it */
    if ( in->pos >= in->size ) { return 0; }
    if ( in->text[in->pos] == '0' )
    {
        in->pos++;
    }
    else if ( in->text[in->pos] >= '1' && in->text[in->pos] <= '9' )
    {
        while ( in->pos < in->size && in->text[in->pos] >= '0' && in->text[in->pos] <= '9' ) { in->pos++; }
    }
    else
    {
        return 0;
    }
    /* frac */
    if ( in->pos < in->size && in->text[in->pos] == '.' )
    {
        in->pos++;
        if ( in->pos >= in->size || in->text[in->pos] < '0' || in->text[in->pos] > '9' ) { return 0; }
        while ( in->pos < in->size && in->text[in->pos] >= '0' && in->text[in->pos] <= '9' ) { in->pos++; }
        whole = 0;
    }
    /* exp */
    if ( in->pos < in->size && ( in->text[in->pos] == 'e' || in->text[in->pos] == 'E' ) )
    {
        in->pos++;
        if ( in->pos < in->size && ( in->text[in->pos] == '-' || in->text[in->pos] == '+' ) ) { in->pos++; }
        if ( in->pos >= in->size || in->text[in->pos] < '0' || in->text[in->pos] > '9' ) { return 0; }
        while ( in->pos < in->size && in->text[in->pos] >= '0' && in->text[in->pos] <= '9' ) { in->pos++; }
        whole = 0;
    }
    *integral = whole;
    return 1;
}

/* the same production, with the token kept for conversion: it is read where
   it lies in the text, so its length is never a reason to refuse it */
static SCHEMA_UNUSED int table_json_scan_number( TableJsonIn * in, const char ** token, int64_t * length, int * integral )
{
    int64_t start;
    table_json_space( in );
    start = in->pos;
    if ( !table_json_walk_number( in, integral ) ) { return 0; }
    if ( in->pos <= start ) { return 0; }
    *token = in->text + start;
    *length = in->pos - start;
    return 1;
}

/* AN INTEGER TOKEN (§16.2): an optional minus, then digits with no leading
   zero, and not -0. A fraction, an exponent, a plus and a negative zero are
   each the wrong shape for an integer field, never coerced. */
static SCHEMA_UNUSED int table_json_integer_token( const char * text, int64_t length )
{
    int64_t i = 0;
    int negative = 0;
    if ( i < length && text[i] == '-' ) { negative = 1; i++; }
    if ( i >= length ) { return 0; }
    if ( text[i] == '0' ) { return !negative && i + 1 == length; }
    if ( text[i] < '1' || text[i] > '9' ) { return 0; }
    for ( ; i < length; i++ )
    {
        if ( text[i] < '0' || text[i] > '9' ) { return 0; }
    }
    return 1;
}

/* the token's exact double, through the runtime's own converter run in the
   "C" locale (table_json_strtod), so the token's '.' is read as written. A token too long to copy whole is handed over as
   the same value, [-]0.<significant digits>e<exponent>: leading zeros move
   the exponent, digits past kTableJsonMaxNumber - 32 are folded into it, and
   a non-zero one among them leaves one sticky digit behind. */
static SCHEMA_UNUSED double table_json_token_double( const char * token, int64_t length, int single )
{
    char work[kTableJsonMaxNumber];
    if ( length < (int64_t) sizeof( work ) )
    {
        memcpy( work, token, (size_t) length );
        work[length] = 0;
    }
    else
    {
        int64_t i = 0;
        int64_t exponent = 0;    /* the point's place after the digits kept: 0.<digits> times ten to this */
        int64_t written = 0;     /* the exponent the token spells */
        int fraction = 0;
        int seen = 0;            /* a non-zero digit has been read */
        int sticky = 0;          /* a non-zero digit was dropped */
        int32_t kept = 0;
        int32_t n = 0;
        if ( token[i] == '-' ) { work[n++] = '-'; i++; }
        work[n++] = '0';
        work[n++] = '.';
        for ( ; i < length && token[i] != 'e' && token[i] != 'E'; i++ )
        {
            const char c = token[i];
            if ( c == '.' ) { fraction = 1; continue; }
            if ( !seen && c == '0' )
            {
                if ( fraction ) { exponent--; }
                continue;
            }
            seen = 1;
            if ( !fraction ) { exponent++; }
            if ( kept < kTableJsonMaxNumber - 32 ) { work[n++] = c; kept++; }
            else if ( c != '0' ) { sticky = 1; }
        }
        if ( i < length )
        {
            int negative = 0;
            i++;
            if ( token[i] == '-' || token[i] == '+' ) { negative = token[i] == '-'; i++; }
            for ( ; i < length; i++ )
            {
                /* past this no document holds enough digits to bring the
                   value back from overflow or underflow */
                if ( written < 100000000000000000LL ) { written = written * 10 + ( token[i] - '0' ); }
            }
            exponent += negative ? -written : written;
        }
        if ( !seen ) { work[n++] = '0'; exponent = 0; }
        if ( sticky ) { work[n++] = '1'; }
        /* ten to the 99999 overflows and ten to the -99999 underflows whatever
           seven hundred digits stand in front of it */
        if ( exponent > 99999 ) { exponent = 99999; }
        if ( exponent < -99999 ) { exponent = -99999; }
        snprintf( work + n, sizeof( work ) - (size_t) n, "e%d", (int) exponent );
    }
    if ( single ) { return (double) table_json_strtof( work ); }
    return table_json_strtod( work );
}

/* the token's exact integer, parsed digit by digit so no width and no
   locale can move it. Saturation is reported as a clamp, the wire's rule for
   a value outside what the reader can hold (§4). */
static SCHEMA_UNUSED int64_t table_json_token_integer( const char * token, int32_t length, int is_signed, int * saturated )
{
    int32_t i = 0;
    int negative = 0;
    uint64_t magnitude = 0;
    int over = 0;
    if ( i < length && ( token[i] == '-' || token[i] == '+' ) )
    {
        negative = token[i] == '-';
        i++;
    }
    for ( ; i < length; i++ )
    {
        uint64_t digit = (uint64_t) ( token[i] - '0' );
        if ( magnitude > ( UINT64_MAX - digit ) / 10 ) { over = 1; break; }
        magnitude = magnitude * 10 + digit;
    }
    if ( !is_signed )
    {
        /* -0 IS zero, and clamping it would report an event that did not
           happen; only a real negative magnitude is out of range here */
        if ( negative ) { *saturated = magnitude != 0; return 0; }
        if ( over ) { *saturated = 1; return (int64_t) UINT64_MAX; }
        *saturated = 0;
        return (int64_t) magnitude;
    }
    if ( negative )
    {
        if ( over || magnitude > ( (uint64_t) 1 << 63 ) ) { *saturated = 1; return INT64_MIN; }
        *saturated = 0;
        if ( magnitude == ( (uint64_t) 1 << 63 ) ) { return INT64_MIN; }
        return -(int64_t) magnitude;
    }
    if ( over || magnitude > (uint64_t) INT64_MAX ) { *saturated = 1; return INT64_MAX; }
    *saturated = 0;
    return (int64_t) magnitude;
}

#ifdef SCHEMA_TABLE_GRAPH_RUNTIME
static SCHEMA_UNUSED int table_json_read_pointer( TableJsonIn * in, void * slot, const TableFieldInfo * f, int32_t depth );
static SCHEMA_UNUSED int table_json_skipped_ampersand( TableJsonIn * in, const char * key, char close, uint64_t * opened );
static SCHEMA_UNUSED void table_json_skipped_close( TableJsonIn * in, uint64_t label );
#else
static SCHEMA_UNUSED int table_json_read_pointer( TableJsonIn * in, void * slot, const TableFieldInfo * f, int32_t depth )
{ (void)slot; (void)f; (void)depth; in->bad = 1; return 0; }
static SCHEMA_UNUSED int table_json_skipped_ampersand( TableJsonIn * in, const char * key, char close, uint64_t * opened )
{
    /* no pointer, so no label table: the prefix is still held to its grammar (a
       well-formed first &node), and the value is skipped whole */
    uint64_t value = 0;
    (void)close; (void)opened;
    if ( strcmp(key,"&node") != 0 ) { in->bad = 1; return 0; }
    table_json_space(in);
    if ( in->pos >= in->size || in->text[in->pos] < '1' || in->text[in->pos] > '9' ) { in->bad = 1; return 0; }
    while ( in->pos < in->size && in->text[in->pos] >= '0' && in->text[in->pos] <= '9' )
    {
        uint64_t digit = (uint64_t)(in->text[in->pos]-'0');
        if ( value > (UINT64_MAX-digit)/10 ) { in->bad = 1; return 0; }
        value = value*10+digit; in->pos++;
    }
    return 1;
}
static SCHEMA_UNUSED void table_json_skipped_close( TableJsonIn * in, uint64_t label )
{ (void)in; (void)label; }
#endif

/* THE KEYS OF ONE OBJECT (docs/SPEC-TABLES.md §16.2): a repeated key refuses
   the read, in every object of the text, whatever the key names — a field, a
   key no field has, a key inside a value the walk only skips. Every object
   walked keeps every key it decodes, as the key's place in the text and the
   hash of its decoded bytes, in an open-addressed set. Two keys are the same
   key when their DECODED bytes are, so an escape spells the same key as the
   character it names.

   WHERE THE SETS LIVE: in ONE pool per read, on the entry point's frame, and
   never in the walk's own frames — a set per frame is what a text nested to the
   depth cap cannot afford on a small thread stack. The sets nest exactly as the
   objects do, so the pool is a stack: an object's set starts at the pool's top,
   a child's set opens above it and is closed before the parent adds its next
   key, so a set only ever grows while it is the top one, and grows in place.
   The read allocates NOTHING while the open sets fit the pool (§2); a set that
   outgrows it moves to the heap, so the set is as large as the object's own
   keys and never limited by the table's width. A walk with no pool (a probe)
   keeps its sets on the heap. */
#define kTableJsonKeysLocal 16
#define kTableJsonKeyPool 512

#ifndef schema_allocate
#define schema_allocate(bytes) calloc(1,(size_t)(bytes))
#endif
#ifndef schema_release
#define schema_release(pointer) free(pointer)
#endif

typedef struct TableJsonKey
{
    int64_t at;    /* one past the key's opening quote in the text; 0 is an empty slot */
    uint64_t hash; /* of the key's decoded bytes */
} TableJsonKey;

struct TableJsonKeyPool
{
    TableJsonKey slots[kTableJsonKeyPool];
    int64_t top; /* one past the last slot an open set holds */
};

typedef struct TableJsonKeys
{
    TableJsonKey * slots;
    int64_t capacity; /* 0 until the first key, then a power of two */
    int64_t count;
    TableJsonKeyPool * pool; /* the read's pool, or NULL */
    int64_t mark;            /* where this set starts in the pool */
    int heap;                /* 1: slots is the heap's, not the pool's */
} TableJsonKeys;

static SCHEMA_UNUSED void table_json_keys_init( TableJsonIn * in, TableJsonKeys * keys )
{
    keys->slots = NULL;
    keys->capacity = 0;
    keys->count = 0;
    keys->pool = in->pool;
    keys->mark = in->pool != NULL ? in->pool->top : 0;
    keys->heap = 0;
}

static SCHEMA_UNUSED void table_json_keys_free( TableJsonKeys * keys )
{
    if ( keys->heap && keys->slots != NULL ) { schema_release( keys->slots ); }
    if ( keys->pool != NULL ) { keys->pool->top = keys->mark; }
    keys->slots = NULL;
    keys->capacity = 0;
    keys->heap = 0;
}

/* the key a slot holds, decoded again from the text, against this one */
static SCHEMA_UNUSED int table_json_key_equal( const TableJsonIn * in, int64_t at, const char * key, int32_t length )
{
    TableJsonIn scan = *in;
    TableReport scratch;
    char held[kTableJsonMaxKey];
    int32_t held_length = 0;
    memset( &scratch, 0, sizeof( scratch ) );
    scan.report = &scratch;
    scan.pos = at - 1;
    if ( !table_json_scan_text( &scan, held, kTableJsonMaxKey - 1, &held_length ) ) { return 0; }
    return held_length == length && memcmp( held, key, (size_t) length ) == 0;
}

/* Grows a set to twice its capacity (the first growth gives it
   kTableJsonKeysLocal slots). 1: grown; 0: it could not grow (in->bad). */
static SCHEMA_UNUSED int table_json_keys_grow( TableJsonIn * in, TableJsonKeys * keys )
{
    const int64_t capacity = keys->capacity == 0 ? kTableJsonKeysLocal : keys->capacity * 2;
    TableJsonKeyPool * pool = keys->pool;
    TableJsonKey * grown;
    int64_t j;
    int64_t i;
    if ( (uint64_t) capacity > SIZE_MAX / sizeof( TableJsonKey ) ) { in->bad = 1; return 0; }
    /* IN PLACE, in the pool, while this set is the top one and the grown
       set fits with its live keys held densely just past it */
    if ( pool != NULL && !keys->heap && pool->top == keys->mark + keys->capacity &&
         keys->mark + capacity + keys->count <= kTableJsonKeyPool )
    {
        TableJsonKey * region = pool->slots + keys->mark;
        TableJsonKey * held = region + capacity;
        int64_t n = 0;
        for ( j = 0; j < keys->capacity; j++ )
        {
            if ( region[j].at != 0 ) { held[n++] = region[j]; }
        }
        memset( region, 0, (size_t) capacity * sizeof( TableJsonKey ) );
        for ( j = 0; j < n; j++ )
        {
            i = (int64_t) ( held[j].hash & (uint64_t) ( capacity - 1 ) );
            while ( region[i].at != 0 ) { i = ( i + 1 ) & ( capacity - 1 ); }
            region[i] = held[j];
        }
        pool->top = keys->mark + capacity;
        keys->slots = region;
        keys->capacity = capacity;
    }
    else
    {
        grown = (TableJsonKey *) schema_allocate( capacity * (int64_t) sizeof( TableJsonKey ) );
        if ( grown == NULL ) { in->bad = 1; return 0; }
        memset( grown, 0, (size_t) capacity * sizeof( TableJsonKey ) );
        for ( j = 0; j < keys->capacity; j++ )
        {
            if ( keys->slots[j].at == 0 ) { continue; }
            i = (int64_t) ( keys->slots[j].hash & (uint64_t) ( capacity - 1 ) );
            while ( grown[i].at != 0 ) { i = ( i + 1 ) & ( capacity - 1 ); }
            grown[i] = keys->slots[j];
        }
        /* the pool region this set held, if any, is given back */
        table_json_keys_free( keys );
        keys->slots = grown;
        keys->capacity = capacity;
        keys->heap = 1;
    }
    return 1;
}

/* 1: the key is new to its object and now held; 0: the object already holds
   it; -1: the set could not grow, and the walk stops (in->bad). quote is the
   key's opening quote in the text. */
static SCHEMA_UNUSED int table_json_keys_add( TableJsonIn * in, TableJsonKeys * keys, int64_t quote, const char * key, int32_t length )
{
    uint64_t hash = 1469598103934665603ULL;
    int64_t mask;
    int64_t i;
    int32_t k;
    for ( k = 0; k < length; k++ ) { hash = ( hash ^ (uint64_t) (unsigned char) key[k] ) * 1099511628211ULL; }
    if ( ( keys->count + 1 ) * 2 > keys->capacity && !table_json_keys_grow( in, keys ) ) { return -1; }
    mask = keys->capacity - 1;
    for ( i = (int64_t) ( hash & (uint64_t) mask ); keys->slots[i].at != 0; i = ( i + 1 ) & mask )
    {
        if ( keys->slots[i].hash == hash && table_json_key_equal( in, keys->slots[i].at, key, length ) ) { return 0; }
    }
    keys->slots[i].at = quote + 1;
    keys->slots[i].hash = hash;
    keys->count++;
    return 1;
}

static SCHEMA_UNUSED int table_json_skip_value( TableJsonIn * in, int32_t depth );

static SCHEMA_UNUSED int table_json_skip_members( TableJsonIn * in, char close, int32_t depth, TableJsonKeys * keys )
{
    /* a skipped object's keys are held to the layer's rule too: a zero in one
       refuses the read, and a repeated key refuses in every object (§16.2,
       §16.3). The repeat set is bounded and allocation-free like the table's. */
    uint64_t seen[64];
    int32_t seen_count = 0;
    int first = 1;
    uint64_t opened = 0; /* the label this object defines, open until it closes */
    if ( depth > kTableJsonMaxDepth ) { in->bad = 1; return 0; }
    memset( seen, 0, sizeof( seen ) );
    in->pos++; /* the opening bracket */
    for ( ;; )
    {
        int consumed = 0;
        char c = table_json_peek( in );
        if ( c == close ) { in->pos++; if ( opened != 0 ) { table_json_skipped_close( in, opened ); } return 1; }
        if ( c == 0 ) { in->bad = 1; return 0; }
        if ( close == '}' )
        {
            char * key = in->key_buf;
            int32_t length = 0;
            const int64_t quote = in->pos;
            int added;
            uint64_t hash = 1469598103934665603ULL;
            int32_t k;
            if ( !table_json_scan_text(in,key,kTableJsonMaxKey-1,&length) ) { return 0; }
            key[length] = 0;
            for ( k = 0; k < length; k++ ) { hash = ( hash ^ (uint64_t) (unsigned char) key[k] ) * 1099511628211ULL; }
            for ( k = 0; k < seen_count; k++ )
            {
                if ( seen[k] == hash ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_WIRE_DAMAGED; in->bad = 1; return 0; }
            }
            if ( seen_count < 64 ) { seen[seen_count++] = hash; }
            if ( table_json_peek( in ) != ':' ) { in->bad = 1; return 0; }
            in->pos++;
            added = table_json_keys_add( in, keys, quote, key, length );
            if ( added < 0 ) { return 0; }
            if ( added == 0 ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_WIRE_DAMAGED; }
            if ( key[0] == '&' ) { if ( !first ) { in->bad = 1; return 0; } if ( !table_json_skipped_ampersand(in,key,close,&opened) ) { return 0; } consumed = 1; }
        }
        first = 0;
        if ( !consumed && !table_json_skip_value( in, depth + 1 ) ) { return 0; }
        c = table_json_peek( in );
        if ( c == ',' ) { in->pos++; continue; }   /* a trailing comma is accepted */
        if ( c == close ) { in->pos++; if ( opened != 0 ) { table_json_skipped_close( in, opened ); } return 1; }
        in->bad = 1;
        return 0;
    }
}

static SCHEMA_UNUSED int table_json_skip_container( TableJsonIn * in, char close, int32_t depth )
{
    TableJsonKeys keys;
    int ok;
    if ( close != '}' ) { return table_json_skip_members( in, close, depth, NULL ); }
    table_json_keys_init( in, &keys );
    ok = table_json_skip_members( in, close, depth, &keys );
    table_json_keys_free( &keys );
    return ok;
}

static SCHEMA_UNUSED int table_json_skip_value( TableJsonIn * in, int32_t depth )
{
    char c = table_json_peek( in );
    switch ( c )
    {
        case '{': return table_json_skip_container( in, '}', depth );
        case '[': return table_json_skip_container( in, ']', depth );
        /* a skipped string is held to the text rules of a placed value: a
           U+0000 refuses the read (§16.3), as text_holds_zero does at a field */
        case '"': return table_json_scan_text( in, NULL, 0, NULL );
        case 't': return table_json_literal( in, "true" );
        case 'f': return table_json_literal( in, "false" );
        case 'n': return table_json_literal( in, "null" );
        case 0:   in->bad = 1; return 0;
        default:
        {
            /* consumed, never converted: skipping needs no buffer, and this
               is the one walk a hostile text drives to the depth cap. It is
               the SAME production the value path scans, so an unknown key
               cannot smuggle past a number a named key would refuse. */
            int integral = 0;
            if ( !table_json_walk_number( in, &integral ) ) { in->bad = 1; return 0; }
            return 1;
        }
    }
}

static SCHEMA_UNUSED int table_json_read_table( TableJsonIn * in, void * base, const TableTypeInfo * info, int32_t depth );
static SCHEMA_UNUSED int table_json_read_table_keys( TableJsonIn * in, void * base, const TableTypeInfo * info, int32_t depth, const char * first_key, int32_t first_length, int64_t first_quote );

typedef struct TableJsonInteger
{
    uint64_t magnitude; // |value|, exact for every integral token 64 bits hold
    int negative;
    int fractional;    // a genuinely fractional VALUE: the wrong shape for an integer
    int saturated;     // a magnitude past what 64 bits hold, held at that edge
    int finite;        // 0: no integer target holds it at all
} TableJsonInteger;

// THE FIELD'S INTERPRETATION: the token, parsed digit by digit so no width and
// no locale can move it, and through the runtime's converter only where the
// spelling carries a fraction or an exponent
static SCHEMA_UNUSED TableJsonInteger table_json_interpret( const char * token, int64_t length, int integral )
{
    TableJsonInteger out;
    out.magnitude = 0;
    out.negative = 0;
    out.fractional = 0;
    out.saturated = 0;
    out.finite = 1;
    if ( integral )
    {
        int64_t i = 0;
        if ( i < length && token[i] == '-' ) // WalkNumber refuses a leading plus
        {
            out.negative = 1;
            i++;
        }
        for ( ; i < length; i++ )
        {
            const uint64_t digit = (uint64_t) ( token[i] - '0' );
            if ( out.magnitude > ( UINT64_MAX - digit ) / 10 )
            {
                out.magnitude = UINT64_MAX;
                out.saturated = 1;
                break;
            }
            out.magnitude = out.magnitude * 10 + digit;
        }
        if ( out.magnitude == 0 ) { out.negative = 0; } // -0 IS zero
        return out;
    }
    const double d = table_json_token_double( token, length, 0 );
    if ( !table_json_finite( d ) ) { out.finite = 0; return out; }
    out.negative = d < 0;
    const double whole = out.negative ? -d : d;
    // THE DOMAIN IS ESTABLISHED BEFORE THE CAST: a magnitude past what sixty-four
    // bits hold is answered here, so no value ever reaches a conversion that is
    // undefined for it
    if ( whole >= 18446744073709551616.0 )
    {
        out.magnitude = UINT64_MAX;
        out.saturated = 1;
        return out;
    }
    const uint64_t truncated = (uint64_t) whole;
    if ( (double) truncated != whole ) { out.fractional = 1; return out; }
    out.magnitude = truncated;
    if ( out.magnitude == 0 ) { out.negative = 0; }
    return out;
}

static SCHEMA_UNUSED TableJsonInteger table_json_integer_of( double bound )
{
    TableJsonInteger out;
    out.magnitude = 0;
    out.negative = bound < 0;
    out.fractional = 0;
    out.saturated = 0;
    out.finite = 1;
    const double whole = out.negative ? -bound : bound;
    out.magnitude = whole >= 18446744073709551616.0 ? UINT64_MAX : (uint64_t) whole;
    if ( out.magnitude == 0 ) { out.negative = 0; }
    return out;
}

// THE TARGET DOMAIN, established before the value reaches storage: the bytes of
// storage, signed or not. Answers what the target holds and whether the domain
// MOVED it. An unsigned magnitude above INT64_MAX rides out as its bit pattern,
// which is the storage's own image of it and not a negative number.
static SCHEMA_UNUSED int64_t table_json_integer_in_domain( TableJsonInteger number, int is_signed, int32_t bytes, int * moved )
{
    *moved = 0;
    uint64_t magnitude = number.magnitude;
    if ( is_signed )
    {
        const uint64_t high = bytes >= 8 ? (uint64_t) INT64_MAX : ( ( (uint64_t) 1 << ( bytes * 8 - 1 ) ) - 1 );
        if ( number.negative )
        {
            const uint64_t low = high + 1; // the floor's magnitude
            if ( magnitude > low ) { magnitude = low; *moved = 1; }
            return (int64_t) ( ~magnitude + 1 ); // two's complement, INT64_MIN included
        }
        if ( magnitude > high ) { magnitude = high; *moved = 1; }
        return (int64_t) magnitude;
    }
    // A NEGATIVE TOKEN IN AN UNSIGNED FIELD CLAMPS TO ZERO, and -0 is zero,
    // which is why the sign is dropped at a zero magnitude above
    if ( number.negative ) { *moved = 1; return 0; }
    const uint64_t high = bytes >= 8 ? UINT64_MAX : ( ( (uint64_t) 1 << ( bytes * 8 ) ) - 1 );
    if ( magnitude > high ) { magnitude = high; *moved = 1; }
    return (int64_t) magnitude;
}


static SCHEMA_UNUSED int table_json_read_wide( TableJsonIn * in, const char * token, int64_t length, void * storage, const TableFieldInfo * f )
{
    int is_signed = table_json_kind_wide_signed( f->kind );
    int frac = f->frac_bits;
    int64_t i = 0;
    int negative = 0;
    /* a 128-bit INTEGER takes an integer token only (§16.2); a fixed-point
       kind keeps its exact decimal spelling */
    if ( !table_json_kind_fixed( f->kind ) && !table_json_integer_token( token, length ) )
    {
        in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
        return 1;
    }
    if ( table_json_kind_fixed( f->kind ) )
    {
        int64_t k = 0;
        if ( k < length && token[k] == '-' ) { k++; }
        if ( k >= length ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH; return 1; }
        if ( token[k] == '0' ) { k++; if ( k < length && token[k] >= '0' && token[k] <= '9' ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH; return 1; } }
        else if ( token[k] >= '1' && token[k] <= '9' ) { while ( k < length && token[k] >= '0' && token[k] <= '9' ) { k++; } }
        else { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH; return 1; }
        if ( k < length && token[k] == '.' )
        {
            k++;
            if ( k >= length || token[k] < '0' || token[k] > '9' ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH; return 1; }
            while ( k < length && token[k] >= '0' && token[k] <= '9' ) { k++; }
        }
        if ( k < length && ( token[k] == 'e' || token[k] == 'E' ) )
        {
            k++;
            if ( k < length && ( token[k] == '-' || token[k] == '+' ) ) { k++; }
            if ( k >= length || token[k] < '0' || token[k] > '9' ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH; return 1; }
            while ( k < length && token[k] >= '0' && token[k] <= '9' ) { k++; }
        }
        if ( k != length ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH; return 1; }
    }
    if ( i < length && ( token[i] == '-' || token[i] == '+' ) ) { negative = token[i] == '-'; i++; }
    const char * int_digits = token + i;
    int64_t int_len = 0;
    while ( i < length && token[i] >= '0' && token[i] <= '9' ) { int_len++; i++; }
    const char * frac_digits = token + i;
    int64_t frac_len = 0;
    if ( i < length && token[i] == '.' )
    {
        i++;
        frac_digits = token + i;
        while ( i < length && token[i] >= '0' && token[i] <= '9' ) { frac_len++; i++; }
    }
    int64_t exp = 0;
    if ( i < length && ( token[i] == 'e' || token[i] == 'E' ) )
    {
        i++;
        int exp_negative = 0;
        if ( i < length && ( token[i] == '-' || token[i] == '+' ) ) { exp_negative = token[i] == '-'; i++; }
        while ( i < length && token[i] >= '0' && token[i] <= '9' )
        {
            // held past any count of digits a document can put in front
            if ( exp < 100000000000000000LL ) { exp = exp * 10 + ( token[i] - '0' ); }
            i++;
        }
        if ( exp_negative ) { exp = -exp; }
    }
    // the digits, with the point after "point" of them; leading and trailing
    // zeros stripped. digit( k ) reads the k-th of the int and frac runs.
    int64_t start = 0, end = int_len + frac_len;
    int64_t point = int_len + exp;
    while ( start < end && ( start < int_len ? int_digits[start] : frac_digits[start - int_len] ) == '0' ) { start++; point--; }
    while ( end > start && ( end - 1 < int_len ? int_digits[end - 1] : frac_digits[end - 1 - int_len] ) == '0' ) { end--; }

    TableJsonWide raw = { 0, 0 };
    int saturated = 0;
    TableJsonWide signed_max = { ~(uint64_t) ( 0 ), ~(uint64_t) ( 0 ) >> 1 };
    TableJsonWide signed_min = { 0, (uint64_t) ( 1 ) << 63 };
    TableJsonWide unsigned_max = { ~(uint64_t) ( 0 ), ~(uint64_t) ( 0 ) };
    if ( start == end )
    {
        // zero, and -0 IS zero
    }
    else if ( point > 40 )
    {
        saturated = 1;
        if ( !negative ) { raw = is_signed ? signed_max : unsigned_max; }
        else if ( is_signed ) { raw = signed_min; }
    }
    else if ( point < -40 )
    {
        in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH; // finer than any F can spell
        return 1;
    }
    else
    {
        // the fraction FIRST, so an inexact value is the wrong shape whatever
        // its magnitude: its digits, with the zeros a negative point puts in
        // front, doubled F times; each doubling's carry is the next bit, and
        // the value is exact iff nothing is left after the last one
        char fd[256];
        int32_t fn = 0;
        // a fraction exact in F bits spells in at most F decimal digits (its
        // last digit is not zero, so 10^n divides digits * 2^F only for n <= F):
        // a longer one is inexact without being doubled out
        const int64_t fraction_digits = ( point < 0 ? -point : 0 ) + ( end - start - ( point > 0 ? point : 0 ) );
        if ( fraction_digits > frac || fraction_digits > (int64_t) sizeof( fd ) )
        {
            in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
            return 1;
        }
        for ( int64_t z = point; z < 0; z++ ) { fd[fn++] = 0; }
        for ( int64_t k = ( point > 0 ? point : 0 ) + start; k < end; k++ )
        {
            fd[fn++] = (char) ( ( k < int_len ? int_digits[k] : frac_digits[k - int_len] ) - '0' );
        }
        TableJsonWide fraction = { 0, 0 };
        for ( int b = 0; b < frac; b++ )
        {
            int carry = 0;
            for ( int32_t k = fn - 1; k >= 0; k-- )
            {
                int d = fd[k] * 2 + carry;
                fd[k] = (char) ( d % 10 );
                carry = d / 10;
            }
            fraction = table_json_wide_shl( fraction, 1 );
            fraction.lo |= (uint64_t) carry;
        }
        for ( int32_t k = 0; k < fn; k++ )
        {
            if ( fd[k] != 0 )
            {
                in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
                return 1;
            }
        }
        // then the whole part, saturating past 128 bits
        TableJsonWide whole = { 0, 0 };
        for ( int64_t k = start; k < start + point && !saturated; k++ )
        {
            uint32_t digit = k < end ? (uint32_t) ( ( k < int_len ? int_digits[k] : frac_digits[k - int_len] ) - '0' ) : 0;
            if ( table_json_wide_mul_add( &whole, 10, digit ) != 0 ) { saturated = 1; }
        }
        if ( !saturated && frac > 0 && !table_json_wide_zero( table_json_wide_shr( whole, 128 - frac ) ) ) { saturated = 1; }
        if ( !saturated )
        {
            raw = table_json_wide_shl( whole, frac );
            raw.lo |= fraction.lo;
            raw.hi |= fraction.hi;
        }
        if ( is_signed )
        {
            if ( !saturated && !negative && table_json_wide_negative( raw ) ) { saturated = 1; }
            if ( !saturated && negative && table_json_wide_compare( raw, signed_min, 0 ) > 0 ) { saturated = 1; }
            if ( saturated ) { raw = negative ? signed_min : signed_max; }
            else if ( negative ) { raw = table_json_wide_neg( raw ); }
        }
        else
        {
            if ( saturated ) { raw = unsigned_max; }
            if ( negative && !table_json_wide_zero( raw ) ) { raw.lo = 0; raw.hi = 0; saturated = 1; }
        }
    }
    if ( saturated ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
    if ( f->wide != NULL )
    {
        TableJsonWide lo = { f->wide->lo[0], f->wide->lo[1] };
        TableJsonWide hi = { f->wide->hi[0], f->wide->hi[1] };
        if ( table_json_wide_compare( raw, lo, is_signed ) < 0 ) { raw = lo; in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
        else if ( table_json_wide_compare( raw, hi, is_signed ) > 0 ) { raw = hi; in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
    }
    table_json_wide_store( storage, f->elem_size, raw );
    return 1;
}


/* place one scalar at one storage address */
static SCHEMA_UNUSED int table_json_read_field( TableJsonIn * in, void * base, const TableFieldInfo * f, int32_t depth );
#ifdef SCHEMA_TABLE_SEQUENCE_RUNTIME
static SCHEMA_UNUSED int table_json_read_list(TableJsonIn * in,void * storage,const TableFieldInfo * f,int32_t depth);
#ifdef SCHEMA_TABLE_MAP_RUNTIME
static SCHEMA_UNUSED int table_json_read_map(TableJsonIn * in,void * storage,const TableFieldInfo * f,int32_t depth);
#endif
#endif
#ifdef SCHEMA_TABLE_UNBOUNDED_TEXT_RUNTIME
static SCHEMA_UNUSED int schema_table_json_read_unbounded_text_( TableJsonIn * in, void * slot );
#endif
static SCHEMA_UNUSED int schema_table_json_timestamp_digit_( char c )
{
    return ( c >= '0' && c <= '9' ) ? (int) ( c - '0' ) : -1;
}

static SCHEMA_UNUSED int schema_table_json_timestamp_leap_( int year )
{
    return year % 4 == 0 && ( year % 100 != 0 || year % 400 == 0 );
}

static SCHEMA_UNUSED int schema_table_json_timestamp_month_days_( int year, int month )
{
    switch ( month )
    {
        case 1: case 3: case 5: case 7: case 8: case 10: case 12: return 31;
        case 4: case 6: case 9: case 11: return 30;
        case 2: return schema_table_json_timestamp_leap_( year ) ? 29 : 28;
    }
    return 0;
}

static SCHEMA_UNUSED int64_t schema_table_json_timestamp_days_( int year, int month, int day )
{
    int64_t y = (int64_t) year;
    const int64_t m = (int64_t) month;
    int64_t era, year_of_era, month_of_year, day_of_year, day_of_era;
    if ( m <= 2 ) { y--; }
    era = y / 400;
    if ( y < 0 && y % 400 != 0 ) { era--; }
    year_of_era = y - era * 400;
    month_of_year = m + 9;
    if ( m > 2 ) { month_of_year = m - 3; }
    day_of_year = ( 153 * month_of_year + 2 ) / 5 + (int64_t) day - 1;
    day_of_era = year_of_era * 365 + year_of_era / 4 - year_of_era / 100 + day_of_year;
    return era * 146097 + day_of_era - 719468;
}

static SCHEMA_UNUSED int schema_table_json_timestamp_parse_( TableJsonIn * in, int64_t * out )
{
    int year = 0, month = 0, day = 0, hour = 0, minute = 0, second = 0;
    int index = 0, digits = 0, offset_sign = 0, offset_hour = 0, offset_minute = 0, phase = 0;
    int64_t fraction = 0, offset, seconds;
    const int64_t min_second = -9223372037LL;
    const int64_t max_second = 9223372036LL;
    const int64_t min_nanos = 145224192LL;
    const int64_t max_nanos = 854775807LL;
    uint64_t total;
    if ( table_json_peek( in ) != '"' ) { in->bad = 1; return 0; }
    in->pos++;
    for ( ;; )
    {
        char unit[4];
        int32_t unit_length = 0;
        char c;
        if ( !table_json_scan_unit( in, unit, &unit_length ) ) { return 0; }
        if ( unit_length == 0 ) { break; }
        if ( unit_length != 1 ) { return 0; }
        c = unit[0];
        if ( phase == 0 )
        {
            const int digit = schema_table_json_timestamp_digit_( c );
            if ( index == 4 || index == 7 ) { if ( c != '-' ) { return 0; } }
            else if ( index == 10 ) { if ( c != 'T' && c != 't' ) { return 0; } }
            else if ( index == 13 || index == 16 ) { if ( c != ':' ) { return 0; } }
            else
            {
                if ( digit < 0 ) { return 0; }
                if ( index < 4 ) { year = year * 10 + digit; }
                else if ( index < 7 ) { month = month * 10 + digit; }
                else if ( index < 10 ) { day = day * 10 + digit; }
                else if ( index < 13 ) { hour = hour * 10 + digit; }
                else if ( index < 16 ) { minute = minute * 10 + digit; }
                else { second = second * 10 + digit; }
            }
            index++;
            if ( index == 19 ) { phase = 1; }
            continue;
        }
        if ( phase == 1 )
        {
            if ( c == '.' ) { phase = 2; continue; }
            if ( c == 'Z' || c == 'z' ) { phase = 10; continue; }
            if ( c == '+' || c == '-' ) { offset_sign = c == '-' ? -1 : 1; phase = 4; continue; }
            return 0;
        }
        if ( phase == 2 )
        {
            const int digit = schema_table_json_timestamp_digit_( c );
            if ( digit >= 0 )
            {
                if ( digits < 9 ) { fraction = fraction * 10 + digit; }
                digits++;
                continue;
            }
            if ( digits == 0 ) { return 0; }
            if ( c == 'Z' || c == 'z' ) { phase = 10; continue; }
            if ( c == '+' || c == '-' ) { offset_sign = c == '-' ? -1 : 1; phase = 4; continue; }
            return 0;
        }
        if ( phase == 4 )
        {
            const int digit = schema_table_json_timestamp_digit_( c );
            if ( digit < 0 ) { return 0; }
            offset_hour = digit * 10;
            phase = 5;
            continue;
        }
        if ( phase == 5 )
        {
            const int digit = schema_table_json_timestamp_digit_( c );
            if ( digit < 0 ) { return 0; }
            offset_hour += digit;
            phase = 6;
            continue;
        }
        if ( phase == 6 ) { if ( c != ':' ) { return 0; } phase = 7; continue; }
        if ( phase == 7 )
        {
            const int digit = schema_table_json_timestamp_digit_( c );
            if ( digit < 0 ) { return 0; }
            offset_minute = digit * 10;
            phase = 8;
            continue;
        }
        if ( phase == 8 )
        {
            const int digit = schema_table_json_timestamp_digit_( c );
            if ( digit < 0 ) { return 0; }
            offset_minute += digit;
            phase = 10;
            continue;
        }
        return 0;
    }
    if ( phase != 10 ) { return 0; }
    if ( month < 1 || month > 12 ) { return 0; }
    if ( day < 1 || day > schema_table_json_timestamp_month_days_( year, month ) ) { return 0; }
    if ( hour > 23 || minute > 59 || second > 59 ) { return 0; }
    if ( offset_sign != 0 && ( offset_hour > 23 || offset_minute > 59 ) ) { return 0; }
    for ( ; digits < 9; digits++ ) { fraction *= 10; }
    offset = offset_sign == 0 ? 0 : (int64_t) offset_sign * ( (int64_t) offset_hour * 3600 + (int64_t) offset_minute * 60 );
    seconds = schema_table_json_timestamp_days_( year, month, day ) * 86400 +
        (int64_t) hour * 3600 + (int64_t) minute * 60 + (int64_t) second - offset;
    if ( seconds < min_second || seconds > max_second ) { return 0; }
    if ( seconds == min_second && fraction < min_nanos ) { return 0; }
    if ( seconds == max_second && fraction > max_nanos ) { return 0; }
    total = (uint64_t) seconds * 1000000000ULL + (uint64_t) fraction;
    *out = (int64_t) total;
    return 1;
}

static SCHEMA_UNUSED int schema_table_json_read_text_element_( TableJsonIn * in, void * p, const TableFieldInfo * f, int32_t depth )
{
    const TableTypeInfo * t = f->table;
    const TableFieldInfo * v = &t->fields[0];
    t->reset( p );
    if ( table_json_value_shape( in ) == 'z' ) { return table_json_literal( in, "null" ); }
    if ( !table_json_read_field( in, p, v, depth ) ) { return 0; }
    if ( f->text_list == 2 ) { table_json_set_raw( (uint8_t *) p + v->present_offset, 1, 1 ); }
    return 1;
}

static SCHEMA_UNUSED int schema_table_json_text_total_keep_( TableJsonIn * in, void * p, const TableFieldInfo * f, int64_t * spent )
{
    *spent += schema_table_json_text_bytes_( p, 1, f );
    if ( *spent <= f->text_total ) { return 1; }
    f->table->reset( p );
    in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE;
    return 0;
}

/* THE NESTING WALK'S FRAMES STAY SMALL. A text nested to the depth cap
   (kTableJsonMaxDepth) recurses read_scalar -> read_pointer or read_union ->
   read_table -> read_field once per level, and the 512 KiB stack a case thread
   has must hold all of them, sanitizers included. So the recursive dispatch
   keeps no buffer of its own: a union's key, a leaf's spelling, a keyed array's
   tracking each live in a reader of their own, kept out of line, whose frame
   exists only while that one value is read. */
#ifndef SCHEMA_JSON_NOINLINE
#if defined(__GNUC__) || defined(__clang__)
#define SCHEMA_JSON_NOINLINE __attribute__((noinline))
#elif defined(_MSC_VER)
#define SCHEMA_JSON_NOINLINE __declspec(noinline)
#else
#define SCHEMA_JSON_NOINLINE
#endif
#endif

static SCHEMA_UNUSED SCHEMA_JSON_NOINLINE int table_json_read_union( TableJsonIn * in, void * storage, const TableFieldInfo * f, int32_t depth );
static SCHEMA_UNUSED SCHEMA_JSON_NOINLINE int table_json_read_leaf( TableJsonIn * in, void * storage, const TableFieldInfo * f, int32_t depth );

static SCHEMA_UNUSED int table_json_read_scalar( TableJsonIn * in, void * storage, const TableFieldInfo * f, int32_t depth )
{
    if ( f->text_list != 0 ) { return schema_table_json_read_text_element_( in, storage, f, depth ); }
    if ( f->kind == 17 )
    {
        if ( table_json_value_shape(in) == 'z' ) { table_json_set_raw(storage,f->elem_size,0); return table_json_literal(in,"null"); }
        return table_json_read_pointer(in,storage,f,depth);
    }
    if ( f->arms != NULL ) { return table_json_read_union( in, storage, f, depth ); }
    if ( f->kind == 13 )
    {
        f->table->reset( storage );
        return table_json_read_table( in, storage, f->table, depth + 1 );
    }
    return table_json_read_leaf( in, storage, f, depth );
}

static SCHEMA_UNUSED SCHEMA_JSON_NOINLINE int table_json_read_union( TableJsonIn * in, void * storage, const TableFieldInfo * f, int32_t depth )
{
    {
        /* a union is an object with ONE key, the arm's name; {} is None, and
           two keys is a text this walk will not guess at */
        const TableUnionInfo * arms = f->arms;
        char * key = in->key_buf;
        int32_t key_length = 0;
        int64_t tag = 0;
        int64_t t;
        char c;
        if ( table_json_peek( in ) != '{' ) { in->bad = 1; return 0; }
        /* THE READ CAP COUNTS EVERY CONTAINER, placed or skipped (§16.2): the union object is one */
        if ( depth + 1 > kTableJsonMaxDepth ) { in->bad = 1; return 0; }
        in->pos++;
        table_json_set_raw( (uint8_t *) storage + arms->tag_offset, arms->tag_size, 0 );
        if ( table_json_peek( in ) == '}' ) { in->pos++; return 1; }
        if ( !table_json_scan_text( in, key, kTableJsonMaxKey - 1, &key_length ) ) { return 0; }
        key[key_length] = 0;
        if ( table_json_peek( in ) != ':' ) { in->bad = 1; return 0; }
        in->pos++;
        for ( t = 1; t <= f->enum_max; t++ )
        {
            const char * name = table_json_variant_name( f, (uint64_t) t );
            if ( name != NULL && strcmp( name, key ) == 0 ) { tag = t; break; }
        }
        /* DEPTH (§16.2): the union's holder is at depth, the union object at
           depth+1, and the arm's value at depth+2, where it is read or
           skipped; a field arm reads through read_field(depth+1), whose own
           scalar walk adds the level, as a by-value field's does */
        if ( tag == 0 )
        {
            in->report->unknown++;
            if ( !table_json_skip_value( in, depth + 2 ) ) { return 0; }
        }
        else
        {
            void * payload = (uint8_t *) storage + arms->arms[tag].offset;
            const TableFieldInfo * arm = arms->arms[tag].field;
            char want = arm != NULL ? table_json_shape( arm ) : (arms->arms[tag].table != NULL ? 'o' : 'z');
            if ( !( arm != NULL ? table_json_shape_accepts( arm, table_json_value_shape( in ) ) : table_json_value_shape( in ) == want ) && !(arm != NULL && arm->kind == 17 && !arm->is_array && table_json_value_shape(in) == 'z') ) {
                in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
                if ( !table_json_skip_value( in, depth+2 ) ) { return 0; }
            } else {
                if ( arm != NULL ) {
                    memset( payload, 0, arms->arms[tag].size );
                    if ( !table_json_read_field( in, storage, arm, depth+1 ) ) { return 0; }
                } else if ( arms->arms[tag].table != NULL ) {
                    arms->arms[tag].table->reset( payload );
                    if ( !table_json_read_table( in, payload, arms->arms[tag].table, depth+2 ) ) { return 0; }
                } else if ( !table_json_literal( in, "null" ) ) { return 0; }
                table_json_set_raw( (uint8_t *)storage+arms->tag_offset, arms->tag_size, (uint64_t)tag );
            }
        }
        c = table_json_peek( in );
        if ( c == ',' ) { in->pos++; c = table_json_peek( in ); }
        if ( c == '}' ) { in->pos++; return 1; }
        in->bad = 1; /* a second key: a one-of with two arms is not a value */
        return 0;
    }
}

/* every value that holds no nested value: an enum, flags, a bool, a
   timestamp, a number */
static SCHEMA_UNUSED SCHEMA_JSON_NOINLINE int table_json_read_leaf( TableJsonIn * in, void * storage, const TableFieldInfo * f, int32_t depth )
{
    const char * token = NULL;
    int64_t length = 0;
    int integral = 0;
    char textbuf[192]; /* a wide fixed's string spelling: 128 fraction digits, a whole part, a sign and a point */
    (void) depth;
    if ( table_json_is_enum( f ) )
    {
        char name[kTableJsonMaxKey];
        int32_t name_length = 0;
        int64_t v;
        if ( !table_json_scan_string( in, name, kTableJsonMaxKey - 1, &name_length ) ) { return 0; }
        name[name_length] = 0;
        for ( v = 0; v <= f->enum_max; v++ )
        {
            const char * variant = table_json_variant_name( f, (uint64_t) v );
            if ( variant != NULL && (int32_t) strlen( variant ) == name_length && memcmp( variant, name, (size_t) name_length ) == 0 )
            {
                /* A DEPRECATED VARIANT READS AS THE FIELD'S DECLARED DEFAULT,
                   and an element's as None (docs/SPEC-TABLES.md §2.15); it is
                   never counted unknown */
                const int retired = f->enum_deprecated != NULL && f->enum_deprecated[v] != 0;
                table_json_set_raw( storage, f->elem_size, retired ? f->enum_default : (uint64_t) v );
                return 1;
            }
        }
        /* a name this build cannot name reads as None and counts as unknown,
           exactly as an unknown variant id does on the wire (§4) */
        table_json_set_raw( storage, f->elem_size, 0 );
        in->report->unknown++;
        return 1;
    }
    if ( table_json_is_flags( f ) )
    {
        uint64_t bits = 0;
        if ( table_json_peek( in ) != '[' ) { in->bad = 1; return 0; }
        in->pos++;
        for ( ;; )
        {
            char c = table_json_peek( in );
            if ( c == ']' ) { in->pos++; break; }
            if ( c == 0 ) { in->bad = 1; return 0; }
            if ( c != '"' )
            {
                in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
                if ( !table_json_skip_value( in, depth + 1 ) ) { return 0; }
            }
            else
            {
                char name[kTableJsonMaxKey];
                int32_t name_length = 0;
                int found = 0;
                int64_t bit;
                if ( !table_json_scan_string( in, name, kTableJsonMaxKey - 1, &name_length ) ) { return 0; }
                name[name_length] = 0;
                for ( bit = 0; bit <= f->enum_max; bit++ )
                {
                    const char * variant = table_json_variant_name( f, (uint64_t) bit );
                    if ( variant != NULL && (int32_t) strlen( variant ) == name_length && memcmp( variant, name, (size_t) name_length ) == 0 )
                    {
                        /* a known variant named twice is a repeated key, refused like one
                           (§16.2): a conforming writer writes each set bit's name once */
                        if ( ( bits & ( (uint64_t) 1 << bit ) ) != 0 ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_WIRE_DAMAGED; }
                        bits |= (uint64_t) 1 << bit;
                        found = 1;
                        break;
                    }
                }
                if ( !found ) { in->report->unknown++; }
            }
            c = table_json_peek( in );
            if ( c == ',' ) { in->pos++; continue; }
            if ( c == ']' ) { in->pos++; break; }
            in->bad = 1;
            return 0;
        }
        table_json_set_raw( storage, f->elem_size, bits );
        return 1;
    }
    if ( f->kind == 1 )
    {
        char c = table_json_peek( in );
        if ( c == 't' ) { if ( !table_json_literal( in, "true" ) ) { return 0; } table_json_set_raw( storage, f->elem_size, 1 ); return 1; }
        if ( !table_json_literal( in, "false" ) ) { return 0; }
        table_json_set_raw( storage, f->elem_size, 0 );
        return 1;
    }
    if ( f->kind == 36 )
    {
        int64_t nanos = 0;
        if ( !schema_table_json_timestamp_parse_( in, &nanos ) ) { in->bad = 1; return 0; }
        table_json_set_raw( storage, f->elem_size, (uint64_t) nanos );
        return 1;
    }
    if ( table_json_kind_wide_integer( f->kind ) )
    {
        /* Wide numeric fields take only the writer's string form (§16.2). */
        if ( table_json_peek( in ) != '"' )
        {
            in->report->refused = 1;
            in->report->refuse_reason = SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
            return table_json_skip_value( in, depth + 1 );
        }
        int32_t text_length = 0;
        if ( !table_json_scan_text( in, textbuf, (int32_t) sizeof( textbuf ) - 1, &text_length ) ) { return 0; }
        if ( in->report->refused ) { return 1; }
        token = textbuf;
        length = text_length;
        integral = 1;
    }
    else if ( !table_json_scan_number( in, &token, &length, &integral ) )
    {
        in->bad = 1;
        return 0;
    }
    if ( table_json_kind_wide( f->kind ) ) { return table_json_read_wide( in, token, length, storage, f ); }
    if ( f->kind == 10 || f->kind == 11 )
    {
        int single = f->kind == 10;
        double fvalue = table_json_token_double( token, length, single );
        /* A magnitude the field's format cannot hold is the WRONG SHAPE for
           the kind, and it never reaches storage: 1e400 is not a float64 and
           1e300 is not a float32. Storing the infinity the conversion
           produced would leave an instance this walk called CLEAN that
           ToJsonMeasure then refuses forever (a non-finite float has no JSON
           spelling), and §16.1's one invariant is that a text which reads
           clean writes back. */
        if ( !table_json_finite( fvalue ) )
        {
            in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
            return 1;
        }
        /* A float32 field's range is held at float32, the bounds as every
           runtime holds them (SPEC.md §4.6 "every runtime evaluates the
           triple" at float32; SPEC-TABLES §3.3 "a decoded value never leaves
           [min, max]"), so the text "0.1" that the JSON writer emits for 0.1f
           under max = 0.1 reads back. A compressed float's -0 lands as +0
           (§3.3, the special values). */
        if ( f->has_range && single )
        {
            float nv = (float) fvalue;
            if ( nv < (float) f->range_min ) { nv = (float) f->range_min; in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
            else if ( nv > (float) f->range_max ) { nv = (float) f->range_max; in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
            nv = nv + 0.0f; /* -0 + +0 is +0 */
            fvalue = (double) nv;
        }
        else if ( f->has_range )
        {
            if ( fvalue < f->range_min ) { fvalue = f->range_min; in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
            else if ( fvalue > f->range_max ) { fvalue = f->range_max; in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
            fvalue = fvalue + 0.0;
        }
        if ( single )
        {
            float narrow = (float) fvalue;
            if ( !table_json_finite( (double) narrow ) )
            {
                in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
                return 1;
            }
            memcpy( storage, &narrow, sizeof( narrow ) );
        }
        else
        {
            memcpy( storage, &fvalue, sizeof( fvalue ) );
        }
        return 1;
    }
    // EVERY INTEGER FIELD TAKES AN INTEGER TOKEN ONLY (§16.2): digits with an
    // optional minus, no fraction, no exponent, not -0. The value never passes
    // through a double and its range is tested on the exact value.
    if ( !table_json_integer_token( token, length ) )
    {
        in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
        return 1;
    }
    const int is_signed = f->kind >= 2 && f->kind <= 5;
    const TableJsonInteger number = table_json_interpret( token, length, 1 );
    if ( !number.finite )
    {
        in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
        return 1;
    }
    if ( number.saturated ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; } // past what sixty-four bits hold
    // THE DECLARED RANGE FIRST, THEN THE STORAGE WIDTH, the wire's order (§4),
    // so a text and a wire loaded from the same data land the same instance.
    // A 64-bit integer's range is compared on the exact 128-bit lanes: a value
    // at or above 2^53 is never rounded through a double on its way to a bound.
    if ( f->wide != NULL && ( f->kind == 5 || f->kind == 9 ) )
    {
        TableJsonWide v = { number.magnitude, 0 };
        TableJsonWide lo = { f->wide->lo[0], f->wide->lo[1] };
        TableJsonWide hi = { f->wide->hi[0], f->wide->hi[1] };
        if ( number.negative ) { v = table_json_wide_neg( v ); }
        if ( table_json_wide_compare( v, lo, is_signed ) < 0 ) { v = lo; in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
        else if ( table_json_wide_compare( v, hi, is_signed ) > 0 ) { v = hi; in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
        table_json_set_raw( storage, f->elem_size, v.lo );
        return 1;
    }
    TableJsonInteger bounded = number;
    if ( f->has_range )
    {
        const double scale = number.negative ? -(double) number.magnitude : (double) number.magnitude;
        if ( scale < f->range_min ) { bounded = table_json_integer_of( f->range_min ); in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
        else if ( scale > f->range_max ) { bounded = table_json_integer_of( f->range_max ); in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
    }
    int moved = 0;
    const int64_t value = table_json_integer_in_domain( bounded, is_signed, (int32_t) f->elem_size, &moved );
    if ( moved ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
    table_json_set_raw( storage, f->elem_size, (uint64_t) value );
    return 1;
}

static SCHEMA_UNUSED SCHEMA_JSON_NOINLINE int table_json_read_keyed( TableJsonIn * in, uint8_t * storage, const TableFieldInfo * f, int32_t depth );
static SCHEMA_UNUSED SCHEMA_JSON_NOINLINE int table_json_read_array( TableJsonIn * in, void * base, uint8_t * storage, const TableFieldInfo * f, int32_t depth );

static SCHEMA_UNUSED int table_json_read_field( TableJsonIn * in, void * base, const TableFieldInfo * f, int32_t depth )
{
    uint8_t * storage = (uint8_t *) base + f->offset;
#ifdef SCHEMA_TABLE_SEQUENCE_RUNTIME
    if(f->sequence==1) { return table_json_read_list(in,storage,f,depth); }
#ifdef SCHEMA_TABLE_MAP_RUNTIME
    if(f->sequence==2) { return table_json_read_map(in,storage,f,depth); }
#endif
#endif
    if ( f->kind == 12 && f->text_list == 0 )
    {
        int32_t length = 0;
#ifdef SCHEMA_TABLE_UNBOUNDED_TEXT_RUNTIME
        if ( !f->counted ) { return schema_table_json_read_unbounded_text_( in, storage ); }
#endif
        if ( !table_json_scan_text( in, (char *) storage, f->array_bound, &length ) ) { return 0; }
        storage[length] = 0;
        table_json_set_count( base, f, length );
        return 1;
    }
    if ( table_json_is_bytes( f ) )
    {
        /* The JSON layer decides first (table_json_base64_scan): a body that
           is not a JSON string is damaged; the string's decoded value is then
           held to canonical base64 before storage is touched, so a body that
           is not the canonical spelling leaves the declared default. */
        int64_t mark = 0;
        int64_t length = 0;
        int reason = SCHEMA_TABLE_REFUSE_OK;
        int scanned = table_json_base64_scan( in, &mark, &length, &reason );
        if ( scanned < 0 ) { return 0; }
        if ( scanned == 0 )
        {
            /* the field keeps its default and the event is counted */
            in->report->refused=1, in->report->refuse_reason=reason;
            return 1;
        }
        memset( storage, 0, (size_t) f->array_bound );
        table_json_base64_decode( in, mark, storage, f->array_bound );
        if ( length > f->array_bound )
        {
            in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE;
            length = f->array_bound;
        }
        table_json_set_count( base, f, (int32_t) length );
        return 1;
    }
    if ( table_json_is_keyed( f ) ) { return table_json_read_keyed( in, storage, f, depth ); }
    if ( f->is_array ) { return table_json_read_array( in, base, storage, f, depth ); }
    return table_json_read_scalar( in, storage, f, depth );
}

static SCHEMA_UNUSED SCHEMA_JSON_NOINLINE int table_json_read_keyed( TableJsonIn * in, uint8_t * storage, const TableFieldInfo * f, int32_t depth )
{
    {
        /* every slot back to its declared defaults first, so a key the text
           omits keeps them and a repeated field key cannot leave an earlier
           occurrence's slots standing */
        int32_t i;
        uint64_t seen[8];
        if ( table_json_peek( in ) != '{' ) { in->bad = 1; return 0; }
        in->pos++;
        for ( i = 0; i < f->array_bound; i++ )
        {
            void * slot = storage + (int64_t) i * f->elem_size;
            if ( f->kind == 13 ) { f->table->reset( slot ); }
            else { memset( slot, 0, (size_t) f->elem_size ); }
        }
        /* A KEYED OBJECT'S KEYS ARE KEYS: a variant named twice is a repeated
           key like any other, last-wins and counted (§16.2). Tracked the way
           a table's own field keys are — a bounded, allocation-free bitmask;
           a vocabulary wider than this still reads, its repeats simply stop
           being counted. */
        memset( seen, 0, sizeof( seen ) );
        {
        uint64_t unplaced[64];
        int32_t unplaced_count = 0;
        memset( unplaced, 0, sizeof( unplaced ) );
        for ( ;; )
        {
            char c = table_json_peek( in );
            char * key = in->key_buf;
            int32_t key_length = 0;
            int64_t slot = -1;
            int64_t v;
            if ( c == '}' ) { in->pos++; break; }
            if ( c == 0 ) { in->bad = 1; return 0; }
            if ( !table_json_scan_text( in, key, kTableJsonMaxKey - 1, &key_length ) ) { return 0; }
            key[key_length] = 0;
            if ( table_json_peek( in ) != ':' ) { in->bad = 1; return 0; }
            in->pos++;
            for ( v = 0; v < f->array_bound; v++ )
            {
                /* nothing is stored for None, so "None" finds no slot and is
                   an unknown key like any other name this reader cannot place */
                const char * name;
                if ( !table_json_keyed_slot_valid( f, v ) ) { continue; }
                name = table_json_key_name( f, table_json_keyed_slot_key( v ) );
                if ( name != NULL && strcmp( name, key ) == 0 ) { slot = v; break; }
            }
            if ( slot >= 0 && slot < 512 )
            {
                uint64_t bit = (uint64_t) 1 << ( slot & 63 );
                if ( ( seen[slot >> 6] & bit ) != 0 ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_WIRE_DAMAGED; }
                seen[slot >> 6] |= bit;
            }
            if ( slot < 0 )
            {
                /* a key this reader cannot place is still a key: spelling
                   it twice is a repeated key, refused like a placed one.
                   Tracked by hash, bounded and allocation-free; past the
                   table its repeats stop being counted. */
                uint64_t hash = 1469598103934665603ULL;
                int32_t ki;
                for ( ki = 0; ki < key_length; ki++ ) { hash = ( hash ^ (uint64_t) (unsigned char) key[ki] ) * 1099511628211ULL; }
                for ( ki = 0; ki < unplaced_count; ki++ )
                {
                    if ( unplaced[ki] == hash ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_WIRE_DAMAGED; break; }
                }
                if ( ki == unplaced_count && unplaced_count < 64 ) { unplaced[unplaced_count++] = hash; }
                in->report->unknown++;
                if ( !table_json_skip_value( in, depth + 2 ) ) { return 0; }
            }
            else if ( !table_json_element_shape_accepts( f, table_json_value_shape( in ) ) && !(f->kind == 17 && table_json_value_shape(in) == 'z') )
            {
                in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
                if ( !table_json_skip_value( in, depth + 1 ) ) { return 0; }
            }
            else if ( !table_json_read_scalar( in, storage + slot * f->elem_size, f, depth + 1 ) )
            {
                return 0;
            }
            c = table_json_peek( in );
            if ( c == ',' ) { in->pos++; continue; } /* a trailing comma is accepted */
            if ( c == '}' ) { in->pos++; break; }
            in->bad = 1;
            return 0;
        }
        }
        return 1;
    }
}

static SCHEMA_UNUSED SCHEMA_JSON_NOINLINE int table_json_read_array( TableJsonIn * in, void * base, uint8_t * storage, const TableFieldInfo * f, int32_t depth )
{
    {
        /* LAST WINS has to be true of a repeated ARRAY key too, and it is
           wire-visible: a fixed array writes every slot, so a second, shorter
           occurrence overlaying a prefix would leave the first occurrence's
           tail standing. The field goes back to its declared defaults before
           this occurrence's elements are placed — the re-establishment a nested
           table and a union arm already get. */
        int32_t placed = 0;
        /* the array is a container one level below the table holding it, counted toward
           the cap whether or not it holds an element (FL-12) */
        if ( depth + 1 > kTableJsonMaxDepth ) { in->bad = 1; return 0; }
        if ( table_json_peek( in ) != '[' ) { in->bad = 1; return 0; }
        in->pos++;
        int64_t spent = 0;
        int full = 0;
        int32_t seen = 0; /* the elements spelled once the total is reached */
        if ( f->kind == 13 || f->text_list != 0 )
        {
            int32_t i;
            for ( i = 0; i < f->array_bound; i++ )
            {
                f->table->reset( storage + (int64_t) i * f->elem_size );
            }
        }
        else
        {
            memset( storage, 0, (size_t) f->array_bound * (size_t) f->elem_size );
        }
        table_json_set_count( base, f, 0 );
        for ( ;; )
        {
            char c = table_json_peek( in );
            if ( c == ']' ) { in->pos++; break; }
            if ( c == 0 ) { in->bad = 1; return 0; }
            if ( full )
            {
                /* the total dropped this element; one past [..N] is counted
                   as well, as the wire counts its count clamp (§2.13) */
                if ( ++seen > f->array_bound ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
                if ( !table_json_skip_value( in, depth + 1 ) ) { return 0; }
            }
            else if ( placed >= f->array_bound )
            {
                /* more elements than the reader's bound: the bounded prefix
                   is kept and the excess counts, the wire's rule (§4) */
                in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE;
                if ( !table_json_skip_value( in, depth + 1 ) ) { return 0; }
            }
            else if ( !table_json_element_shape_accepts( f, table_json_value_shape( in ) ) && !( ( f->kind == 17 || f->text_list == 2 ) && table_json_value_shape(in) == 'z') )
            {
                in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
                if ( !table_json_skip_value( in, depth + 1 ) ) { return 0; }
                placed++;
            }
            else
            {
                uint8_t * elem = storage + (int64_t) placed * f->elem_size;
                if ( !table_json_read_scalar( in, elem, f, depth + 1 ) ) { return 0; }
                if ( f->text_total > 0 && !schema_table_json_text_total_keep_( in, elem, f, &spent ) )
                {
                    full = 1;
                    seen = placed + 1;
                }
                else
                {
                    placed++;
                }
            }
            c = table_json_peek( in );
            if ( c == ',' ) { in->pos++; continue; }
            if ( c == ']' ) { in->pos++; break; }
            in->bad = 1;
            return 0;
        }
        /* A COUNT BELOW ITS DECLARED MIN IS REFUSED (docs/SPEC.md §5.1 row 3),
           in the text form as on the wire */
        if ( f->array_min > 0 && placed < f->array_min ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
        /* a fixed array's tail keeps the defaults the prefill left there,
           exactly as a short wire count does */
        table_json_set_count( base, f, placed );
        /* A COUNT BELOW THE DECLARED MIN IS REFUSED (docs/SPEC.md §5.1,
           docs/SPEC-TABLES.md §16.2), the wire's rule for the same count */
        if ( placed < f->array_min ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_OUT_OF_RANGE; }
        return 1;
    }
}

/* ONE table object: keys are field keys, unknown ones are skipped and
   counted, a repeated key refuses the read. The instance is already
   at its declared defaults when this is entered, so a key the text never
   mentions keeps the default an absent field takes on the wire (§4). */
static SCHEMA_UNUSED int schema_table_json_require_seen_( TableJsonIn * in, const void * base, const TableTypeInfo * info, const uint64_t * seen )
{
    int32_t i;
    for ( i = 0; i < info->num_fields && i < 512; i++ )
    {
        const TableFieldInfo * f = &info->fields[i];
        if ( !f->required ) { continue; }
        if ( f->guard[0] != 0 && !table_json_guard_holds( base, info, f->guard ) ) { continue; }
        if ( ( seen[i >> 6] & ( (uint64_t) 1 << ( i & 63 ) ) ) == 0 )
        {
            in->report->missing_required++;
            return 0;
        }
    }
    return 1;
}

static SCHEMA_UNUSED int table_json_read_table_members( TableJsonIn * in, void * base, const TableTypeInfo * info, int32_t depth, const char * first_key, int32_t first_length, int64_t first_quote, TableJsonKeys * keys )
{
    /* the fields seen, bounded and allocation-free, for the required check;
       a repeated key, of any field or of none and at any width, is refused
       through the key set (keys) */
    uint64_t seen[8];
    memset( seen, 0, sizeof( seen ) );
    for ( ;; )
    {
        char c = 0;
        char * key = in->key_buf;
        int32_t key_length = 0;
        int64_t quote = first_quote;
        int32_t index = -1;
        int32_t i;
        if ( first_key != NULL ) { if ( first_key != key ) { memcpy(key,first_key,(size_t)first_length); } key[first_length] = 0; key_length = first_length; first_key = NULL; }
        else
        {
            c = table_json_peek(in);
            if ( c == '}' ) { in->pos++; return schema_table_json_require_seen_( in, base, info, seen ); }
            if ( c == 0 ) { in->bad = 1; return 0; }
            quote = in->pos;
            if ( !table_json_scan_text(in,key,kTableJsonMaxKey-1,&key_length) ) { return 0; }
            key[key_length] = 0;
            if ( table_json_peek(in) != ':' ) { in->bad = 1; return 0; }
            in->pos++;
        }
        {
            const int added = table_json_keys_add( in, keys, quote, key, key_length );
            if ( added < 0 ) { return 0; }
            if ( added == 0 ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_WIRE_DAMAGED; }
        }
        for ( i = 0; i < info->num_fields; i++ )
        {
            if ( strcmp( info->fields[i].json, key ) == 0 ) { index = i; break; }
        }
        if ( key[0] == '&' )
        {
            /* THE AMPERSAND PREFIX IS RESERVED TO THE FORM (docs/SPEC-TABLES.md
               16.7): never a field this build lacks, always a construct it
               cannot honor. MALFORMED and refused, never counted as unknown. */
            in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_WIRE_DAMAGED;
            in->bad = 1;
            return 0;
        }
        if ( index < 0 )
        {
            in->report->unknown++;
            if ( !table_json_skip_value( in, depth + 1 ) ) { return 0; }
        }
        else
        {
            const TableFieldInfo * f = &info->fields[index];
            char got;
            if ( index < 512 )
            {
                uint64_t bit = (uint64_t) 1 << ( index & 63 );
                if ( ( seen[index >> 6] & bit ) != 0 ) { in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_WIRE_DAMAGED; }
                seen[index >> 6] |= bit;
            }
            /* PRESENCE OF THE KEY IS THE PRESENCE (§16.2): reaching this line
               is the key being present, so an optional is set present
               whatever its value — with one exception the page names: a JSON
               null, which reads as ABSENT rather than as a value. */
            got = table_json_value_shape( in );
            if ( f->optional && got == 'z' )
            {
                if ( !table_json_literal( in, "null" ) ) { return 0; }
                /* absent, and back at its defaults: a repeated key whose last
                   occurrence is null must not leave an earlier value standing.
                   A MAP'S DEFAULT IS ITS EMPTY SIXTEEN-BYTE SLOT, never the
                   ENTRY table its descriptor names (docs/SPEC-TABLES.md §2.8, §16.2). */
                if ( f->sequence == 2 ) { memset( (uint8_t *) base + f->offset, 0, 16 ); }
                else if ( f->table != NULL ) { f->table->reset( (uint8_t *) base + f->offset ); }
                else { memset( (uint8_t *) base + f->offset, 0, (size_t) f->elem_size ); }
                table_json_set_raw( (uint8_t *) base + f->present_offset, 1, 0 );
            }
            else
            {
                if ( !table_json_shape_accepts( f, got ) && !(f->kind == 17 && !f->is_array && got == 'z') )
                {
                    /* the wrong JSON type for the kind: skipped, never coerced */
                    in->report->refused=1, in->report->refuse_reason=SCHEMA_TABLE_REFUSE_KIND_MISMATCH;
                    if ( !table_json_skip_value( in, depth + 1 ) ) { return 0; }
                }
                else if ( !table_json_read_field( in, base, f, depth ) )
                {
                    return 0;
                }
                if ( f->optional )
                {
                    table_json_set_raw( (uint8_t *) base + f->present_offset, 1, 1 );
                }
            }
        }
        c = table_json_peek( in );
        if ( c == ',' ) { in->pos++; continue; } /* a trailing comma is accepted */
        if ( c == '}' ) { in->pos++; return schema_table_json_require_seen_( in, base, info, seen ); }
        in->bad = 1;
        return 0;
    }
}

/* first_key, when the caller decoded the object's first key already: its
   decoded bytes, their length and its opening quote in the text */
static SCHEMA_UNUSED int table_json_read_table_keys( TableJsonIn * in, void * base, const TableTypeInfo * info, int32_t depth, const char * first_key, int32_t first_length, int64_t first_quote )
{
    TableJsonKeys keys;
    int ok;
    table_json_keys_init( in, &keys );
    ok = table_json_read_table_members( in, base, info, depth, first_key, first_length, first_quote, &keys );
    table_json_keys_free( &keys );
    return ok;
}

/* ---- the two entry points the per-table wrappers name ---- */

static SCHEMA_UNUSED int table_json_read_table( TableJsonIn * in, void * base, const TableTypeInfo * info, int32_t depth )
{
    if ( depth > kTableJsonMaxDepth ) { in->bad = 1; return 0; }
    if ( info->json_array && info->num_fields == 1 )
    {
        if ( table_json_peek(in) != '[' ) { in->bad = 1; return 0; }
        return table_json_read_field( in, base, &info->fields[0], depth );
    }
    if ( table_json_peek(in) != '{' ) { in->bad = 1; return 0; }
    in->pos++;
    return table_json_read_table_keys(in,base,info,depth,NULL,0,-1);
}

static SCHEMA_UNUSED int table_json_read( void * value, const TableTypeInfo * info, const char * text, int64_t bytes, TableReport * report )
{
    TableReport ignored;
    TableJsonIn in;
    TableJsonKeyPool pool;
    int ok;
    int32_t missing_before;
    memset( &ignored, 0, sizeof( ignored ) );
    in.text = text;
    in.size = bytes;
    in.pos = 0;
    in.report = report != NULL ? report : &ignored;
    in.bad = 0;
    in.graph = NULL;
    pool.top = 0;
    in.pool = &pool;
    info->reset( value );
    if ( text == NULL || bytes < 0 )
    {
        in.report->refused=1, in.report->refuse_reason=SCHEMA_TABLE_REFUSE_WIRE_DAMAGED;
        return 0;
    }
    if ( bytes >= 3 && (uint8_t) text[0] == 0xEF && (uint8_t) text[1] == 0xBB && (uint8_t) text[2] == 0xBF ) { in.pos = 3; }
    missing_before = in.report->missing_required;
    ok = table_json_read_table( &in, value, info, 0 );
    if ( ok )
    {
        table_json_space( &in );
        if ( in.pos != in.size ) { in.bad = 1; } /* trailing rubbish is not one text */
    }
    if ( in.bad || !ok )
    {
        if ( in.bad || in.report->missing_required == missing_before ) { in.report->refused=1, in.report->refuse_reason=SCHEMA_TABLE_REFUSE_WIRE_DAMAGED; }
        return 0;
    }
    return 1;
}

static SCHEMA_UNUSED int64_t table_json_write( const void * value, const TableTypeInfo * info, char * buffer, int64_t capacity )
{
    TableJsonOut out;
    out.buffer = buffer;
    out.capacity = capacity;
    out.offset = 0;
    out.overflow = 0;
    out.invalid = 0;
    out.graph = NULL;
    if ( !table_json_write_value( &out, value, info, 0 ) ) { return -1; }
    /* THE CANONICAL TEXT ENDS WITH EXACTLY ONE NEWLINE (docs/SPEC-TABLES.md
       §16.1). Every writer emits it — this walk, the reference's and
       "schema unpack" — and every reader accepts a text with or without one,
       because the trailing whitespace a read already skips is what makes the
       two the same text. It is a byte of the FORM rather than a file
       convention: a text that is written to a file, pasted into a diff and
       handed back through a pipe has to be one text in all three places, and a
       buffer whose last byte is a closing brace is the one shape that is not. */
    table_json_put( &out, '\n' );
    if ( out.overflow || out.invalid ) { return -1; }
    return out.offset;
}

/* ---- json walk: end ---- */
`
