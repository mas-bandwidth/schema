// The TEXT form: JSON in and out of one table, driven by the reflection
// descriptors (docs/SPEC-TABLES.md §16).
//
// ONE generic walk, emitted once per generated header behind the same macro
// guard the primitives use — not a per-table codec. That is the property
// which makes the text form schema's rather than a packer's, and it is a
// gate: the walker's source is the SAME BYTES in every generated header of
// the corpus (`make tables-json-walk`). Everything a walk needs about a
// table is already in §8's descriptors; the per-table surface is three thin
// wrappers that name a descriptor and nothing else.
package cpptable

import (
	"fmt"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// tableJsonWalk wraps the walker in its package guard. The package name is in
// the guard and the namespace and NOWHERE inside the markers, so the gate
// between them is a strict byte comparison across every header of the corpus.
//
// The walk meets a POINTER through three adapters it declares and does not
// define (docs/SPEC-TABLES.md §16.7). Their definitions sit outside the gated
// region and say what the UNIT is: a unit that declares no pointer answers
// with three stubs no field ever reaches, and a pointered unit answers with the
// graph half — the builder's reader, the region's writer and the `&node` map —
// which carries its own gate across the pointered units of the corpus.
func tableJsonWalk(pkg string, variable bool, anyMap bool, anyList bool, anyFloat bool, fieldSeenWords int32, slotSeenWords int32) string {
	guard := strings.ToUpper(pkg) + "_SCHEMA_TABLE_JSON"
	adapters := tableJsonFixedAdapters
	if variable {
		adapters = tableJsonGraphSource
	}
	// the EXTENT accessors both out-of-line halves read, then the MAP half and
	// the LIST half, each on the pointer half's own terms (docs/SPEC-TABLES.md
	// §2.8, §2.9): either construct makes its holder variable-length, so a real
	// half always follows the graph half it names, and a unit without the
	// construct carries the stub.
	extentAdapters := ""
	if anyMap || anyList {
		extentAdapters = tableJsonExtentAdapters
	}
	mapAdapters := tableJsonNoMapAdapters
	if anyMap {
		mapAdapters = tableJsonMapAdapters
	}
	listAdapters := tableJsonNoListAdapters
	if anyList {
		listAdapters = tableJsonListAdapters
	}
	// The include guard is LOAD-BEARING in a .cpp, which is not where a reader
	// expects to find one — hence the comment riding with it. It is what lets
	// several same-package .cpp files be concatenated into one translation
	// unit, the unity build a game project reaches for, without redefining
	// every walker function. The comment sits OUTSIDE the walk's markers, with
	// the guard and the namespace, so the package name never enters the region
	// the generic-walk gate compares.
	return "// The guard is not vestigial. Several " + pkg + " Table.cpp files may be\n" +
		"// concatenated into ONE translation unit — a unity build — and without it\n" +
		"// each would redefine the walk. It is also why the walk's functions may be\n" +
		"// weak (vague linkage) across separate objects: ODR requires their\n" +
		"// definitions to be token-identical, and the generic-walk gate is what\n" +
		"// proves that, byte for byte, across every generated .cpp.\n" +
		"#ifndef " + guard + "\n#define " + guard + "\n\nnamespace " + pkg + " {\n\n" +
		fmt.Sprintf("// A repeated key is tracked in a bitmap on the stack, sized to this unit's\n"+
			"// widest table and widest keyed array: every field index and every slot is\n"+
			"// counted, and an object allocates nothing (docs/SPEC-TABLES.md §16.2).\n"+
			"static const int32_t kTableJsonFieldSeenWords = %d;\n"+
			"static const int32_t kTableJsonSlotSeenWords = %d;\n\n", fieldSeenWords, slotSeenWords) +
		tableJsonAdapterDeclarations +
		tableJsonWalkSourceFor(anyFloat) +
		"\n" + adapters +
		extentAdapters +
		"\n" + mapAdapters +
		"\n" + listAdapters +
		"\n} // namespace " + pkg + "\n\n#endif // " + guard + "\n"
}

// tableJsonAdapterDeclarations is what the walk knows about a pointer: three
// functions it calls at a `*T` slot and at an `&`-prefixed key, declared here
// and defined after the walk by whichever half the unit carries.
const tableJsonAdapterDeclarations = `// ---- the pointer adapters (docs/SPEC-TABLES.md §16.7) ----
//
// The walk below is ONE walk, byte-identical in every generated .cpp, and a
// pointer is the one kind it cannot walk alone: reading one needs the
// builder's arena and writing one needs a region's deref, and neither exists
// in a unit that declares no pointer. So the walk calls these three and does
// not define them. A unit with no pointer defines them as stubs no field ever
// reaches; a pointered unit defines them in the graph half that follows the
// walk.

struct TableJsonIn;
struct TableJsonOut;

// a pointer field's object, or the ` + "`&node`" + ` reference standing in for it, into
// the slot; the cursor is on the opening brace
inline bool TableJsonReadPointer( TableJsonIn & in, void * slot, const TableFieldInfo * f, int32_t depth );
// the node a pointer slot names, in place — or as ` + "`&node`" + ` when it is shared
inline bool TableJsonWritePointer( TableJsonOut & out, const void * slot, const TableFieldInfo * f, int32_t depth );
// the FIRST key of an object the walk is skipping begins with ` + "`&`" + `: the cursor is
// on its value. A dropped definition still takes its label (§16.7); a fixed reader
// skips the value whole, as it skips everything else it does not place.
inline bool TableJsonSkippedAmpersand( TableJsonIn & in, const char * key, int32_t key_length, int32_t depth, char close, uint64_t & opened );
// the object that opened a definition in a skipped value has closed: the label stays, with no node
inline void TableJsonSkippedClose( TableJsonIn & in, uint64_t label );

// ---- the map and list adapters (docs/SPEC-TABLES.md §2.8, §2.9, §16) ----
//
// A MAP and an UNBOUNDED ARRAY are the other constructs the walk cannot walk
// alone: their arrays live behind a TableMap<Entry> or a TableList<T> this
// walk has no name for, reading one needs the builder's arena, and neither
// exists in a unit that declares neither construct. Same shape as the
// pointer's three: declared here, defined after the walk by whichever half
// the unit carries. Both are OUT-OF-LINE ARRAYS to the descriptors (§8.1):
// unbounded_container is the ONE TELL, and the type name says which of the two.

// a map field: an out-of-line array whose type name spells the map
inline bool TableJsonIsMap( const TableFieldInfo * f );
// the map as a plain JSON object keyed by the KEY, in ASCENDING key order
inline bool TableJsonWriteMap( TableJsonOut & out, const void * slot, const TableFieldInfo * f, int32_t depth );
// that object back into the slot, in whatever order the text gives it
inline bool TableJsonReadMap( TableJsonIn & in, void * slot, const TableFieldInfo * f, int32_t depth );
// an unbounded array: the other out-of-line array
inline bool TableJsonIsList( const TableFieldInfo * f );
// the list as a JSON array, in INDEX order
inline bool TableJsonWriteList( TableJsonOut & out, const void * slot, const TableFieldInfo * f, int32_t depth );
// that array back into the slot, every element the text carries
inline bool TableJsonReadList( TableJsonIn & in, void * slot, const TableFieldInfo * f, int32_t depth );
inline bool schema_table_json_read_unbounded_text_( TableJsonIn & in, void * slot, int32_t * out_len = NULL );

`

// tableJsonExtentAdapters is what both out-of-line halves read off a slot
// (docs/SPEC-TABLES.md §7.2, §8.1): the sixteen bytes are an int64
// self-relative reference to the array and the int32 count, the same two
// facts for a map and a list, so one pair of accessors serves both. Emitted
// only into a unit that declares either.
const tableJsonExtentAdapters = `
// ---- the out-of-line array's slot (docs/SPEC-TABLES.md §8.1) ----

inline int32_t TableJsonExtentCount( const void * slot )
{
    int32_t count = 0;
    memcpy( &count, (const uint8_t *) slot + 8, sizeof( count ) );
    return count < 0 ? 0 : count;
}

inline const uint8_t * TableJsonExtentElements( const void * slot )
{
    int64_t delta = 0;
    memcpy( &delta, slot, sizeof( delta ) );
    return delta != 0 ? (const uint8_t *) slot + delta : NULL;
}
`

// tableJsonFixedAdapters answers for a unit that declares no pointer: no field
// has kind 17, so the two slot adapters are never reached, and an `&` key in a
// skipped value is the reserved prefix meeting a reader that cannot honor it.
const tableJsonFixedAdapters = `// ---- this unit declares no pointer ----
//
// Every field's kind is one the walk above places by itself, so the two slot
// adapters are unreachable and say so. The prefix adapter is reachable — a
// text may carry ` + "`&node`" + ` inside a value this reader skips — and the value is
// skipped whole: what a reader does not place it does not police, which is
// §4's tolerance (docs/SPEC-TABLES.md §16.7).

inline bool TableJsonReadPointer( TableJsonIn & in, void *, const TableFieldInfo *, int32_t )
{
    in.report->damaged = true;
    in.bad = true;
    return false;
}

inline bool TableJsonWritePointer( TableJsonOut &, const void *, const TableFieldInfo *, int32_t )
{
    return false;
}

inline bool TableJsonSkippedAmpersand( TableJsonIn & in, const char * key, int32_t key_length, int32_t, char, uint64_t & )
{
    // no pointer, so no label table: the prefix is still held to its grammar
    // (a well-formed first &node), and the value is skipped whole
    if ( !TableJsonKeyEquals( "&node", key, key_length ) )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    TableJsonSpace( in );
    if ( in.pos >= in.size || in.text[in.pos] < '1' || in.text[in.pos] > '9' )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    uint64_t value = 0;
    while ( in.pos < in.size && in.text[in.pos] >= '0' && in.text[in.pos] <= '9' )
    {
        const uint64_t digit = (uint64_t) ( in.text[in.pos] - '0' );
        if ( value > ( UINT64_MAX - digit ) / 10 )
        {
            in.report->damaged = true;
            in.bad = true;
            return false;
        }
        value = value * 10 + digit;
        in.pos++;
    }
    return true;
}

inline void TableJsonSkippedClose( TableJsonIn &, uint64_t ) {}

inline bool schema_table_json_read_unbounded_text_( TableJsonIn & in, void *, int32_t * )
{
    in.report->damaged = true;
    in.bad = true;
    return false;
}
`

// tableJsonMapAdapters is the map half (docs/SPEC-TABLES.md §2.8, §16): the
// text is a plain JSON object keyed by the KEY, the same shape an enum-keyed
// array already takes. It is emitted ONLY into a unit that declares a map, and
// it is one half — the same bytes in every map-bearing .cpp — which is the
// zero-cost property (§2.2) holding for the text form.
const tableJsonMapAdapters = `// ---- json map walk: begin ----

inline bool TableJsonIsMap( const TableFieldInfo * f )
{
    return f->unbounded_container && strncmp( f->type_name, "map[", 4 ) == 0;
}

// the entry's two rows: fields[0] IS the key and fields[1] IS the value, which
// is what makes a user's own table of pairs the same bytes (§2.8)
inline const TableFieldInfo * TableJsonMapKeyField( const TableFieldInfo * f ) { return &f->table->fields[0]; }
inline const TableFieldInfo * TableJsonMapValueField( const TableFieldInfo * f ) { return &f->table->fields[1]; }

inline bool TableJsonMapKeyIsString( const TableFieldInfo * key ) { return key->kind == 12; }
inline bool TableJsonMapKeySigned( const TableFieldInfo * key ) { return key->kind >= 2 && key->kind <= 5; }

// AN INTEGER KEY IS THE INTEGER'S DECIMAL SPELLING, QUOTED, because a JSON
// object's keys are strings. Written digit by digit so no locale can move it.
inline void TableJsonWriteMapIntegerKey( TableJsonOut & out, const void * storage, const TableFieldInfo * key )
{
    uint64_t magnitude = 0;
    bool negative = false;
    if ( TableJsonMapKeySigned( key ) )
    {
        int64_t value = 0;
        switch ( key->kind )
        {
            case 2: value = (int64_t) *(const int8_t *) storage; break;
            case 3: value = (int64_t) *(const int16_t *) storage; break;
            case 4: value = (int64_t) *(const int32_t *) storage; break;
            default: value = *(const int64_t *) storage; break;
        }
        negative = value < 0;
        magnitude = negative ? ( ~(uint64_t) value ) + 1 : (uint64_t) value;
    }
    else
    {
        switch ( key->kind )
        {
            case 6: magnitude = (uint64_t) *(const uint8_t *) storage; break;
            case 7: magnitude = (uint64_t) *(const uint16_t *) storage; break;
            case 8: magnitude = (uint64_t) *(const uint32_t *) storage; break;
            default: magnitude = *(const uint64_t *) storage; break;
        }
    }
    char digits[24];
    int32_t at = (int32_t) sizeof( digits );
    do
    {
        digits[--at] = (char) ( '0' + ( magnitude % 10 ) );
        magnitude /= 10;
    } while ( magnitude != 0 );
    if ( negative ) { digits[--at] = '-'; }
    TableJsonWriteString( out, digits + at, (int32_t) sizeof( digits ) - at );
}

inline void TableJsonWriteMapKey( TableJsonOut & out, const void * entry, const TableFieldInfo * key )
{
    const uint8_t * storage = (const uint8_t *) entry + key->offset;
    if ( TableJsonMapKeyIsString( key ) )
    {
        if ( key->unbounded )
        {
            int32_t len = 0;
            const char * str = schema_table_json_unbounded_text_at_( storage, len );
            TableJsonWriteString( out, str, len );
            return;
        }
        // A STRING KEY IS THE STRING (§2.8): every JSON key of a map object is
        // a KEY OF THE MAP and none is a field key, so the ` + "`&`" + ` prefix §16.7
        // reserves for field keys is ordinary data here.
        TableJsonWriteString( out, (const char *) storage, *(const int32_t *) ( (const uint8_t *) entry + key->count_offset ) );
        return;
    }
    TableJsonWriteMapIntegerKey( out, (const void *) storage, key );
}

// ToJson WRITES ENTRIES IN ASCENDING KEY ORDER, so unpack then pack is
// byte-stable and a diff of two texts is a diff of two maps (§2.8, §17.2).
// A region holds them in that order already, so this is the array in place.
inline int TableJsonMapKeyOrder( const void * ea, const void * eb, const TableFieldInfo * key )
{
    const uint8_t * sa = (const uint8_t *) ea + key->offset;
    const uint8_t * sb = (const uint8_t *) eb + key->offset;
    if ( TableJsonMapKeyIsString( key ) )
    {
        int32_t la = 0, lb = 0;
        const char * pa = NULL;
        const char * pb = NULL;
        if ( key->unbounded )
        {
            pa = schema_table_json_unbounded_text_at_( sa, la );
            pb = schema_table_json_unbounded_text_at_( sb, lb );
        }
        else
        {
            pa = (const char *) sa;
            pb = (const char *) sb;
            la = *(const int32_t *) ( (const uint8_t *) ea + key->count_offset );
            lb = *(const int32_t *) ( (const uint8_t *) eb + key->count_offset );
        }
        if ( la < 0 || lb < 0 ) { return 0; }
        const int32_t n = la < lb ? la : lb;
        const int c = n > 0 ? memcmp( pa, pb, (size_t) n ) : 0;
        if ( c != 0 ) { return c < 0 ? -1 : 1; }
        return la < lb ? -1 : ( la > lb ? 1 : 0 );
    }
    if ( TableJsonMapKeySigned( key ) )
    {
        int64_t a = 0, b = 0;
        switch ( key->kind )
        {
            case 2:
                a = *(const int8_t *) sa;
                b = *(const int8_t *) sb;
                break;
            case 3:
                a = *(const int16_t *) sa;
                b = *(const int16_t *) sb;
                break;
            case 4:
                a = *(const int32_t *) sa;
                b = *(const int32_t *) sb;
                break;
            case 5:
                a = *(const int64_t *) sa;
                b = *(const int64_t *) sb;
                break;
            default: break;
        }
        return a < b ? -1 : ( a > b ? 1 : 0 );
    }
    uint64_t a = 0, b = 0;
    switch ( key->kind )
    {
        case 6:
            a = *(const uint8_t *) sa;
            b = *(const uint8_t *) sb;
            break;
        case 7:
            a = *(const uint16_t *) sa;
            b = *(const uint16_t *) sb;
            break;
        case 8:
            a = *(const uint32_t *) sa;
            b = *(const uint32_t *) sb;
            break;
        case 9:
            a = *(const uint64_t *) sa;
            b = *(const uint64_t *) sb;
            break;
        default: break;
    }
    return a < b ? -1 : ( a > b ? 1 : 0 );
}

inline bool TableJsonWriteMap( TableJsonOut & out, const void * slot, const TableFieldInfo * f, int32_t depth )
{
    // the map's object, {} included, is a container the read counts (§16.14 W2)
    if ( depth > kTableJsonMaxDepth ) { return false; }
    const int32_t count = TableJsonExtentCount( slot );
    if ( count < 0 )
    {
        out.invalid = true;
        return false;
    }
    if ( count == 0 )
    {
        out.raw( "{}", 2 );
        return true;
    }
    const TableFieldInfo * key = TableJsonMapKeyField( f );
    const TableFieldInfo * value = TableJsonMapValueField( f );
    const uint8_t * entries = TableJsonExtentElements( slot );
    if ( entries == NULL )
    {
        out.invalid = true;
        return false;
    }
    out.put( '{' );
    const void * prev = NULL;
    for ( int32_t i = 0; i < count; i++ )
    {
        if ( i > 0 ) { out.put( ',' ); }
        out.line( depth + 1 );
        const void * entry = (const void *) ( entries + (int64_t) i * f->elem_size );
        if ( i > 0 && TableJsonMapKeyOrder( prev, entry, key ) >= 0 )
        {
            out.invalid = true;
            return false;
        }
        prev = entry;
        TableJsonWriteMapKey( out, entry, key );
        out.raw( ": ", 2 );
        // A map entry cannot omit its value: an absent optional is null,
        // while the key remains in the map (§2.8, §16.2).
        if ( value->optional && TableJsonGetRaw( (const uint8_t *) entry + value->present_offset, 1 ) == 0 )
        {
            out.raw( "null", 4 );
        }
        else if ( !TableJsonWriteField( out, entry, value, depth + 1 ) ) { return false; }
    }
    out.line( depth );
    out.put( '}' );
    return true;
}

// AN INTEGER KEY IS READ BY §16.2's INTEGER RULE AND BY NOTHING ELSE: the
// same digits a wide integer field writes, so "2.0", "1e3" and "-0" are not
// keys at all. The token is walked as a JSON number over its own bytes to
// decide whether it is MALFORMED; the integer-token test then refuses a
// fraction, an exponent or -0 as kind_mismatch for that entry, and a value
// outside the key kind's range is kind_mismatch for that entry too.
//
// THE KEY IS THE SPELLING AND NOTHING AROUND IT. The number walk steps over
// leading whitespace and comments, which is right BETWEEN tokens and wrong
// INSIDE one: a key is an identity, and a padded spelling that resolved to the
// same integer would be a second name for one entry. So the walk must begin at
// the token's first byte, and a token with anything before the number is not a
// JSON number at all, which is malformed on the terms "1-2" is.
inline bool TableJsonMapKeyValue( const char * token, int32_t length, const TableFieldInfo * key,
    int64_t & value, bool & fits )
{
    fits = false;
    TableReport scratch;
    TableJsonIn probe{};
    probe.text = token;
    probe.size = (int64_t) length;
    probe.report = &scratch;
    bool integral = false;
    TableJsonSpace( probe );
    if ( probe.pos != 0 ) { return false; } // whitespace is never part of a key
    if ( !TableJsonWalkNumber( probe, &integral ) ) { return false; }
    if ( probe.pos != (int64_t) length ) { return false; } // trailing bytes: not a number
    if ( !TableJsonIntegerTokenOnly( token, length ) ) { return true; } // fraction, exponent or -0: no entry
    // A MAP KEY'S POLICY over the one interpreted value: it REJECTS THE WHOLE
    // ENTRY. A key is an identity, so a out_of_range one is two entries merged, and
    // a value the key kind does not hold is kind_mismatch for that entry,
    // dropped and counted, never out_of_range.
    const TableJsonInteger number = TableJsonInterpretExact( token, length );
    if ( number.fractional || number.saturated ) { return true; }
    bool moved = false;
    value = TableJsonIntegerInDomain( number, TableJsonMapKeySigned( key ), (int32_t) key->elem_size, moved );
    fits = !moved;
    return true;
}

// THE MAP READ'S KEY SET: the hash of every key the read placed, so a key new
// to the map is placed without the builder's linear find, and a map of n keys
// reads in O( n ) in any key order. A hash already held hands the key to the
// find, which settles a true repeat (last-wins) from a collision. It also
// holds the read's one wide key buffer: a counted text key's buffer is its
// declared bound, which may be wider than kTableJsonMaxKey. Both live for one
// map read and go back to the arena's allocator when it ends, on any path.
struct TableJsonMapKeys
{
    const TableAllocator * allocator = NULL;
    uint64_t * slots = NULL; // a key's hash; 0 is an empty slot, so a hash of 0 is held as 1
    int64_t capacity = 0;
    int64_t count = 0;
    char * wide = NULL;
    ~TableJsonMapKeys()
    {
        if ( slots != NULL ) { table_release( *allocator, slots ); }
        if ( wide != NULL ) { table_release( *allocator, wide ); }
    }
};

// 1: the hash is new, so the key is; 0: the hash is held, so the key may be;
// -1: the set could not grow
inline int TableJsonMapKeysAdd( TableJsonMapKeys & keys, const char * bytes, int32_t length, int64_t number )
{
    uint64_t hash = 1469598103934665603ULL;
    if ( bytes != NULL )
    {
        for ( int32_t k = 0; k < length; k++ ) { hash = ( hash ^ (uint64_t) (unsigned char) bytes[k] ) * 1099511628211ULL; }
    }
    else
    {
        for ( int k = 0; k < 8; k++ ) { hash = ( hash ^ ( ( (uint64_t) number >> ( 8 * k ) ) & 0xff ) ) * 1099511628211ULL; }
    }
    if ( hash == 0 ) { hash = 1; }
    if ( ( keys.count + 1 ) * 2 > keys.capacity )
    {
        const int64_t capacity = keys.capacity != 0 ? keys.capacity * 2 : 64;
        uint64_t * grown = (uint64_t *) table_allocate( *keys.allocator, capacity * (int64_t) sizeof( uint64_t ) );
        if ( grown == NULL ) { return -1; }
        memset( grown, 0, (size_t) capacity * sizeof( uint64_t ) );
        for ( int64_t j = 0; j < keys.capacity; j++ )
        {
            if ( keys.slots[j] == 0 ) { continue; }
            int64_t i = (int64_t) ( keys.slots[j] & (uint64_t) ( capacity - 1 ) );
            while ( grown[i] != 0 ) { i = ( i + 1 ) & ( capacity - 1 ); }
            grown[i] = keys.slots[j];
        }
        if ( keys.slots != NULL ) { table_release( *keys.allocator, keys.slots ); }
        keys.slots = grown;
        keys.capacity = capacity;
    }
    const int64_t mask = keys.capacity - 1;
    int64_t i = (int64_t) ( hash & (uint64_t) mask );
    for ( ; keys.slots[i] != 0; i = ( i + 1 ) & mask )
    {
        if ( keys.slots[i] == hash ) { return 0; }
    }
    keys.slots[i] = hash;
    keys.count++;
    return 1;
}

// FromJson READS KEYS IN WHATEVER ORDER THE TEXT GIVES THEM. A repeated key is
// last-wins and counted repeated, the object rule (§16.2) applied inside the
// map. An empty object is an empty map, and null is kind_mismatch.
inline bool TableJsonReadMap( TableJsonIn & in, void * slot, const TableFieldInfo * f, int32_t depth )
{
    TableJsonGraphIn * graph = (TableJsonGraphIn *) in.graph;
    if ( graph == NULL )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    if ( TableJsonPeek( in ) != '{' )
    {
        in.bad = true;
        return false;
    }
    if ( depth + 1 > kTableJsonMaxDepth )
    {
        in.bad = true;
        return false;
    }
    in.pos++;
    const TableFieldInfo * key = TableJsonMapKeyField( f );
    const TableFieldInfo * value = TableJsonMapValueField( f );
    TableJsonMapKeys held;
    held.allocator = &graph->worker->arena->allocator;
    // a counted text key's buffer is its declared bound, which may be wider
    // than kTableJsonMaxKey: a string(300) key of 280 bytes is a key, not an
    // overflow
    int32_t key_capacity = kTableJsonMaxKey - 1;
    if ( TableJsonMapKeyIsString( key ) && !key->unbounded && key->array_bound >= (int64_t) kTableJsonMaxKey )
    {
        held.wide = (char *) table_allocate( *held.allocator, (int64_t) key->array_bound + 1 );
        if ( held.wide == NULL )
        {
            in.report->damaged = true;
            in.bad = true;
            return false;
        }
        key_capacity = (int32_t) key->array_bound;
    }
    for ( ;; )
    {
        char c = TableJsonPeek( in );
        if ( c == '}' )
        {
            in.pos++;
            break;
        }
        if ( c == 0 )
        {
            in.bad = true;
            return false;
        }
        char token[kTableJsonMaxKey];
        char * key_heap = NULL;
        const char * key_str = token;
        int32_t token_length = 0;
        bool key_over = false; // longer than THIS buffer: never truncated into a key
        if ( TableJsonMapKeyIsString( key ) && ( key->unbounded || key->array_bound >= kTableJsonMaxKey ) )
        {
            const int64_t mark = in.pos;
            if ( !TableJsonScanString( in, NULL, 0, &token_length, NULL, true ) ) { return false; }
            in.pos = mark;
            if ( (int64_t) token_length > kTableBlobMaxLength )
            {
                in.report->damaged = true;
                in.bad = true;
                return false;
            }
            if ( token_length < kTableJsonMaxKey )
            {
                if ( !TableJsonScanString( in, token, token_length, &token_length, NULL, true ) ) { return false; }
                token[token_length] = 0;
            }
            else
            {
                key_heap = (char *) table_allocate( graph->worker->arena->allocator, (int64_t) token_length + 1 );
                if ( key_heap == NULL )
                {
                    in.report->damaged = true;
                    in.bad = true;
                    return false;
                }
                if ( !TableJsonScanString( in, key_heap, token_length, &token_length, NULL, true ) )
                {
                    table_release( graph->worker->arena->allocator, key_heap );
                    return false;
                }
                key_heap[token_length] = 0;
                key_str = key_heap;
            }
        }
        else
        {
            char * into = held.wide != NULL ? held.wide : token;
            if ( !TableJsonScanString( in, into, key_capacity, &token_length, &key_over, true ) ) { return false; }
            into[token_length] = 0;
            key_str = into;
        }
        if ( TableJsonPeek( in ) != ':' )
        {
            if ( key_heap != NULL ) { table_release( graph->worker->arena->allocator, key_heap ); }
            in.bad = true;
            return false;
        }
        in.pos++;
        int64_t key_value = 0;
        bool place = true;
        if ( !TableJsonMapKeyIsString( key ) )
        {
            // AN INTEGER KEY PAST THIS SCAN'S BUFFER DROPS AS kind_mismatch,
            // here and in the tool's walker. The bytes kept are a PREFIX, and a
            // prefix is a different token, so the entry drops rather than a
            // truncation being read as a value. The length alone does not
            // settle it: a token that long can still spell a number an integer
            // kind holds, "1" padded by an exponent of zeroes for one, and this
            // read declines to find out.
            bool fits = false;
            if ( key_over )
            {
                in.report->refused = true;
                in.report->refuse_reason = kind_mismatch;
                place = false;
            }
            else if ( !TableJsonMapKeyValue( key_str, token_length, key, key_value, fits ) )
            {
                // A MALFORMED KEY STOPS THE READ where §16.1's rule stops it,
                // and the whole read is discarded (§4).
                in.report->damaged = true;
                in.bad = true;
                return false;
            }
            else if ( !fits )
            {
                in.report->refused = true;
                in.report->refuse_reason = kind_mismatch;
                place = false;
            }
        }
        else if ( !key->unbounded && ( key_over || token_length > key->array_bound ) )
        {
            // A KEY LONGER THAN N DROPS ITS ENTRY AND COUNTS out_of_range, the
            // wire's rule, because a out_of_range key is a merged entry (§2.8). The
            // BOUND IS THE WALKER'S, tested here against the key field's own
            // descriptor, so placement is left with one failure to report. A
            // key past this scan's own buffer is the SAME event, because a
            // truncated key is the merged entry the rule exists to prevent.
            in.report->refused = true;
            in.report->refuse_reason = out_of_range;
            place = false;
        }
        bool fresh = false;
        if ( place )
        {
            const int added = TableJsonMapKeysAdd( held, TableJsonMapKeyIsString( key ) ? key_str : NULL, token_length, key_value );
            if ( added < 0 )
            {
                if ( key_heap != NULL ) { table_release( graph->worker->arena->allocator, key_heap ); }
                in.report->damaged = true;
                in.bad = true;
                return false;
            }
            fresh = added == 1;
        }
        const int32_t before = TableJsonExtentCount( (const void *) slot );
        void * entry = place ? f->place( *graph->worker, slot, key_str, token_length, key_value, fresh ) : NULL;
        if ( key_heap != NULL ) { table_release( graph->worker->arena->allocator, key_heap ); }
        if ( place && entry == NULL )
        {
            // AN ALLOCATION FAILURE IS NOT AN OVERSIZED KEY (§2.8, §16.1). The
            // key was checked above, so the arena is what refused, and the read
            // stops where the list, blob and pointer paths stop on one rather
            // than handing back an instance short of entries the text spelled
            // and calling itself clean.
            in.report->damaged = true;
            in.bad = true;
            return false;
        }
        else if ( entry != NULL && TableJsonExtentCount( (const void *) slot ) == before )
        {
            in.report->refused = true;
            in.report->refuse_reason = malformed; // last-wins, the object rule inside the map
        }
        const char got = TableJsonValueShape( in );
        if ( entry == NULL )
        {
            if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
        }
        else if ( value->optional && got == 'z' )
        {
            // Place resets the value, including a replaced entry, so null
            // leaves it absent at its defaults just as a field's null does.
            if ( !TableJsonLiteral( in, "null" ) ) { return false; }
            TableJsonSetRaw( (uint8_t *) entry + value->present_offset, 1, 0 );
        }
        else if ( value->kind == 17 && !value->is_array )
        {
            // A POINTER VALUE IS SHARED EXACTLY AS A POINTER FIELD IS (§2.8):
            // null is a null slot, an object is the pointee in place or an
            // &node reference to one (§16.7), anything else is the wrong shape —
            // the same three the field-key loop gives a pointer field, because
            // an entry's value IS a field line.
            if ( got == 'z' )
            {
                if ( !TableJsonLiteral( in, "null" ) ) { return false; }
                TableJsonSetRaw( (uint8_t *) entry + value->offset, value->elem_size, 0 );
            }
            else if ( !TableJsonFieldShapeFits( value, got ) )
            {
                in.report->refused = true;
                in.report->refuse_reason = kind_mismatch;
                if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
            }
            else if ( !TableJsonReadPointer( in, (uint8_t *) entry + value->offset, value, depth + 1 ) )
            {
                return false;
            }
        }
        else if ( !TableJsonFieldShapeFits( value, got ) )
        {
            in.report->refused = true;
            in.report->refuse_reason = kind_mismatch;
            // As for an optional field, a non-null key supplies presence
            // even when its value is refused back to the declared defaults.
            if ( value->optional ) { TableJsonSetRaw( (uint8_t *) entry + value->present_offset, 1, 1 ); }
            if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
        }
        else
        {
            if ( !TableJsonReadField( in, entry, value, depth + 1 ) ) { return false; }
            if ( value->optional ) { TableJsonSetRaw( (uint8_t *) entry + value->present_offset, 1, 1 ); }
        }
        c = TableJsonPeek( in );
        if ( c == ',' )
        {
            in.pos++;
            continue;
        } // a trailing comma is accepted
        if ( c == '}' )
        {
            in.pos++;
            break;
        }
        in.bad = true;
        return false;
    }
    return true;
}

// ---- json map walk: end ----
`

// tableJsonNoMapAdapters answers for a unit that declares no MAP: no field
// carries an entry descriptor, so the classifier is a constant false and the
// two halves are unreachable and say so.
const tableJsonNoMapAdapters = `// ---- this unit declares no map ----
//
// No field carries a generated entry, so the classifier below is a constant
// and the two halves are never reached (docs/SPEC-TABLES.md §2.8).

inline bool TableJsonIsMap( const TableFieldInfo * ) { return false; }

inline bool TableJsonWriteMap( TableJsonOut &, const void *, const TableFieldInfo *, int32_t )
{
    return false;
}

inline bool TableJsonReadMap( TableJsonIn & in, void *, const TableFieldInfo *, int32_t )
{
    in.report->damaged = true;
    in.bad = true;
    return false;
}
`

// tableJsonListAdapters is the list half (docs/SPEC-TABLES.md §2.9, §16): the
// JSON array a bounded array already takes, with every element the text
// carries read, because there is no bound to drop a tail against. It is
// emitted ONLY into a unit that declares an unbounded array, and it is one
// half, the same bytes in every list-bearing .cpp, which is the generic-walk
// gate's property holding for the construct.
const tableJsonListAdapters = `// ---- json list walk: begin ----

// an unbounded array is the out-of-line array that is not a map (§8.1)
inline bool TableJsonIsList( const TableFieldInfo * f )
{
    return f->unbounded_container && !TableJsonIsMap( f );
}

// ToJson WRITES THE ELEMENTS IN INDEX ORDER, which is the only order there is,
// so unpack then pack is byte-stable without a rule of its own (§2.9, §17.2).
// A region holds the array in place, so this steps it at the descriptor's pitch.
inline bool TableJsonWriteList( TableJsonOut & out, const void * slot, const TableFieldInfo * f, int32_t depth )
{
    // the list, [] included, is a container the read counts (§16.14 W2)
    if ( depth > kTableJsonMaxDepth ) { return false; }
    const int32_t count = TableJsonExtentCount( slot );
    if ( count == 0 )
    {
        out.raw( "[]", 2 );
        return true;
    }
    const uint8_t * elements = TableJsonExtentElements( slot );
    out.put( '[' );
    for ( int32_t i = 0; i < count; i++ )
    {
        if ( i > 0 ) { out.put( ',' ); }
        out.line( depth + 1 );
        const uint8_t * element = elements + (int64_t) i * f->elem_size;
        if ( f->text_list != 0 )
        {
            if ( !schema_table_json_write_text_element_( out, element, f ) ) { return false; }
        }
        else if ( f->kind == 17 )
        {
            // a []*T's elements take the pointer row (§16.7): the pointee's
            // object in place, null, or ` + "`&node`" + ` for a shared one
            if ( !TableJsonWritePointer( out, element, f, depth + 1 ) ) { return false; }
        }
        else if ( !TableJsonWriteScalar( out, element, f, depth + 1 ) ) { return false; }
    }
    out.line( depth );
    out.put( ']' );
    return true;
}

// FromJson READS EVERY ELEMENT THE TEXT CARRIES, appending each through the
// descriptor's place resolver: ` + "`[]`" + ` is an empty list, and null is
// kind_mismatch, the array row's own rule (§16.2). LAST WINS holds for a
// repeated key: the list goes back to EMPTY before this occurrence's elements
// land, the builder's storage being reclaimed at reset (§2.9).
inline bool TableJsonReadList( TableJsonIn & in, void * slot, const TableFieldInfo * f, int32_t depth )
{
    TableJsonGraphIn * graph = (TableJsonGraphIn *) in.graph;
    if ( graph == NULL )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    if ( TableJsonPeek( in ) != '[' )
    {
        in.bad = true;
        return false;
    }
    if ( depth + 1 > kTableJsonMaxDepth )
    {
        in.bad = true;
        return false;
    }
    in.pos++;
    TableJsonSetRaw( (uint8_t *) slot, 8, 0 );
    TableJsonSetRaw( (uint8_t *) slot + 8, 4, 0 );
    int64_t spent = 0;
    bool total_oor_flag = false;
    for ( ;; )
    {
        char c = TableJsonPeek( in );
        if ( c == ']' )
        {
            in.pos++;
            break;
        }
        if ( c == 0 )
        {
            in.bad = true;
            return false;
        }
        if ( total_oor_flag )
        {
            if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
            c = TableJsonPeek( in );
            if ( c == ',' )
            {
                in.pos++;
                continue;
            }
            if ( c == ']' )
            {
                in.pos++;
                break;
            }
            in.bad = true;
            return false;
        }
        void * element = f->place( *graph->worker, slot, NULL, 0, 0, false );
        if ( element == NULL )
        {
            // NOT ADDED: the arena could not carve another segment, or the
            // count met the int32 cap. The text cannot be placed whole, and
            // the read stops where §16.1's rule stops it.
            in.report->damaged = true;
            in.bad = true;
            return false;
        }
        if ( f->text_list != 0 )
        {
            int32_t elem_bytes = 0;
            if ( !schema_table_json_read_text_element_( in, (uint8_t *) element, f, depth, elem_bytes ) ) { return false; }
            if ( f->text_total > 0 && spent + (int64_t) elem_bytes > f->text_total )
            {
                in.report->refused = true;
                in.report->refuse_reason = out_of_range;
                f->place( *graph->worker, slot, NULL, 0, -1, false );
                total_oor_flag = true;
            }
            else
            {
                spent += (int64_t) elem_bytes;
            }
        }
        else if ( f->kind == 17 )
        {
            // an element of a []*T (§2.9): null is a null slot, an object is the
            // pointee in place or an ` + "`&node`" + ` reference (§16.7)
            char got = TableJsonValueShape( in );
            if ( got == 'z' )
            {
                if ( !TableJsonLiteral( in, "null" ) ) { return false; }
                TableJsonSetRaw( (uint8_t *) element, f->elem_size, 0 );
            }
            else if ( got != 'o' )
            {
                in.report->refused = true;
                in.report->refuse_reason = kind_mismatch;
                if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
            }
            else if ( !TableJsonReadPointer( in, element, f, depth + 1 ) ) { return false; }
        }
        else if ( !TableJsonElementShapeFits( f, TableJsonValueShape( in ) ) )
        {
            // the wrong shape for the element kind: the slot keeps its
            // defaults and the event counts, the array row's rule (§16.2)
            in.report->refused = true;
            in.report->refuse_reason = kind_mismatch;
            if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
        }
        else if ( !TableJsonReadScalar( in, element, f, depth + 1 ) ) { return false; }
        c = TableJsonPeek( in );
        if ( c == ',' )
        {
            in.pos++;
            continue;
        } // a trailing comma is accepted
        if ( c == ']' )
        {
            in.pos++;
            break;
        }
        in.bad = true;
        return false;
    }
    return true;
}

// ---- json list walk: end ----
`

// tableJsonNoListAdapters answers for a unit that declares no UNBOUNDED ARRAY:
// no field is one, so the two slot adapters are never reached, and a unit
// with no list carries no list machinery (§2.2, §2.9).
const tableJsonNoListAdapters = `// ---- this unit declares no unbounded array ----
//
// No descriptor of this unit is an out-of-line array that is not a map, so the
// two slot adapters are unreachable and say so.

inline bool TableJsonIsList( const TableFieldInfo * ) { return false; }

inline bool TableJsonWriteList( TableJsonOut &, const void *, const TableFieldInfo *, int32_t )
{
    return false;
}

inline bool TableJsonReadList( TableJsonIn & in, void *, const TableFieldInfo *, int32_t )
{
    in.report->damaged = true;
    in.bad = true;
    return false;
}
`

// emitJsonDeclarations puts one closure member's text-form surface in the

// HEADER: three declarations and nothing else. The definitions, and the walker
// they call, live in the generated <Base>Table.cpp — so a translation unit
// that includes the header to use the wire codecs or the descriptors pays
// nothing for a form it never calls (docs/SPEC-TABLES.md §16.1, owner's ruling).
//
// A VARIABLE-LENGTH member is never held by value, so its three take the forms
// the class is held in (§16.7): FromJson reads into a BUILDER, whose arena is
// where every node comes from, and ToJson writes from the CONST root of a
// region, which is what Lock and Load both produce — with the allocator its
// identity map uses, defaulted to the program's pair as Measure and Save are.
func (g *tableGen) emitJsonDeclarations(st *ir.Struct) {
	if st.IsMapEntry() {
		// a map's ENTRY is not a ROOT (docs/SPEC-TABLES.md §2.8): it is reached
		// only through the map that generates it, so it has no text of its own.
		// Its two fields ride inside the map's JSON object, which is the
		// holder's walk (§16).
		return
	}
	if g.isVar(st.Name) {
		g.pf("// %s in and out of a JSON text (docs/SPEC-TABLES.md §16.7): read into a\n", st.Name)
		g.pf("// builder, written from a region's const root. A node named more than once\n")
		g.pf("// carries `&node` in the text. Defined in %sTable.cpp; link it to use them.\n", g.file.Base)
		g.pf("bool %sFromJson( %sBuilder & builder, const char * text, int64_t bytes, TableReport * report );\n", st.Name, st.Name)
		g.pf("int64_t %sToJsonMeasure( const %s * root, TableAllocator allocator = TableDefaultAllocator() );\n", st.Name, st.Name)
		g.pf("int64_t %sToJson( const %s * root, char * buffer, int64_t capacity, TableAllocator allocator = TableDefaultAllocator() );\n\n", st.Name, st.Name)
		return
	}
	g.pf("// %s in and out of a JSON text — one instance, one text, the generic\n", st.Name)
	g.pf("// walk over this type's descriptors (docs/SPEC-TABLES.md §16). Defined in\n")
	g.pf("// %sTable.cpp; link it to use them.\n", g.file.Base)
	g.pf("bool %sFromJson( %s & value, const char * text, int64_t bytes, TableReport * report );\n", st.Name, st.Name)
	g.pf("int64_t %sToJsonMeasure( const %s & value );\n", st.Name, st.Name)
	g.pf("int64_t %sToJson( const %s & value, char * buffer, int64_t capacity );\n\n", st.Name, st.Name)
}

// emitJsonDefinitions puts the same member's three definitions in the .cpp,
// each a thin wrapper naming a descriptor and nothing else.
func (g *tableGen) emitJsonDefinitions(st *ir.Struct) {
	if st.IsMapEntry() {
		// a map's ENTRY is not a ROOT (docs/SPEC-TABLES.md §2.8): it is reached
		// only through the map that generates it, so it has no text of its own.
		// Its two fields ride inside the map's JSON object, which is the
		// holder's walk (§16).
		return
	}
	if g.isVar(st.Name) {
		// The STRICT read keeps BASE's signature and answers (docs/SPEC-TABLES.md
		// §16.2): it counts clamps, kind mismatches and repeateds onto the
		// report and answers true for a whole read. DAMAGE DISCARDS THE WHOLE
		// LOAD (§4): malformed text answers false with the root reset to its
		// declared defaults.
		// The plain read is STRICT (docs/SPEC-TABLES.md §6.5, §16.2): it answers
		// false for a text whose report holds a clamp, a kind mismatch, a
		// malformed value, resets the root to defaults, and overwrites the
		// supplied report with this read's report. A builder already locked
		// answers false before it reads, leaving the report empty. On a refusal
		// the report's typed reason is filled in the order Go's TableReport.Err
		// runs its clauses (internal/codegen/gotable/refusal.go): malformed,
		// then out_of_range, then kind_mismatch; a clean read answers ok.
		g.pf("bool %sFromJson( %sBuilder & builder, const char * text, int64_t bytes, TableReport * report )\n{\n", st.Name, st.Name)
		g.pf("    %s * root = builder.GetRoot();\n", st.Name)
		g.pf("    if ( root == NULL )\n    {\n        if ( report != NULL ) { *report = TableReport(); }\n        return false;\n    } // locked: the report stays empty\n")
		g.pf("    TableReport read;\n")
		g.pf("    bool ok = TableJsonReadGraph( builder.main, root, %sTableType(), text, bytes, &read );\n", st.Name)
		g.pf("    if ( !ok || read.refused || read.damaged || read.missing_required != 0 )\n")
		g.pf("    {\n")
		g.pf("        // the walk names the condition it refused where it met it; what it\n")
		g.pf("        // left unnamed is malformed text or a missing required field\n")
		g.pf("        if ( read.refuse_reason == TableRefuseReason::ok )\n        {\n")
		g.pf("            read.refuse_reason = read.missing_required != 0 && !read.damaged ? TableRefuseReason::missing_required : TableRefuseReason::malformed;\n")
		g.pf("        }\n")
		g.pf("        %sTableType()->reset( root );\n", st.Name)
		g.pf("        if ( report != NULL ) { *report = read; }\n")
		g.pf("        return false;\n")
		g.pf("    }\n")
		g.pf("    read.refuse_reason = TableRefuseReason::ok;\n")
		g.pf("    if ( report != NULL ) { *report = read; }\n")
		g.pf("    return true;\n}\n\n")
		g.pf("int64_t %sToJsonMeasure( const %s * root, TableAllocator allocator )\n{\n", st.Name, st.Name)
		g.pf("    return TableJsonWriteGraph( root, %sTableType(), NULL, 0, allocator );\n}\n\n", st.Name)
		g.pf("int64_t %sToJson( const %s * root, char * buffer, int64_t capacity, TableAllocator allocator )\n{\n", st.Name, st.Name)
		g.pf("    return TableJsonWriteGraph( root, %sTableType(), buffer, capacity, allocator );\n}\n\n", st.Name)
		return
	}
	// The STRICT read counts clamps, kind mismatches and repeateds and
	// answers true for a whole read. DAMAGE DISCARDS THE WHOLE LOAD
	// (docs/SPEC-TABLES.md §4): malformed text answers false with the value
	// reset to its declared defaults.
	// The plain read is STRICT (docs/SPEC-TABLES.md §6.5, §16.2): it answers false
	// for a text whose report holds a clamp, a kind mismatch or malformed text,
	// resets the value to its declared defaults
	// and overwrites the supplied report with this read's report. On a refusal
	// the report's typed reason is filled in the order Go's TableReport.Err
	// runs its clauses (internal/codegen/gotable/refusal.go): malformed, then
	// out_of_range, then kind_mismatch; a clean read answers ok.
	g.pf("bool %sFromJson( %s & value, const char * text, int64_t bytes, TableReport * report )\n{\n", st.Name, st.Name)
	g.pf("    TableReport read;\n")
	g.pf("    bool ok = TableJsonRead( &value, %sTableType(), text, bytes, &read );\n", st.Name)
	g.pf("    if ( !ok || read.refused || read.damaged || read.missing_required != 0 )\n")
	g.pf("    {\n")
	g.pf("        // the walk names the condition it refused where it met it; what it\n")
	g.pf("        // left unnamed is malformed text or a missing required field\n")
	g.pf("        if ( read.refuse_reason == TableRefuseReason::ok )\n        {\n")
	g.pf("            read.refuse_reason = read.missing_required != 0 && !read.damaged ? TableRefuseReason::missing_required : TableRefuseReason::malformed;\n")
	g.pf("        }\n")
	g.pf("        %sTableType()->reset( &value );\n", st.Name)
	g.pf("        if ( report != NULL ) { *report = read; }\n")
	g.pf("        return false;\n")
	g.pf("    }\n")
	g.pf("    read.refuse_reason = TableRefuseReason::ok;\n")
	g.pf("    if ( report != NULL ) { *report = read; }\n")
	g.pf("    return true;\n}\n\n")
	g.pf("int64_t %sToJsonMeasure( const %s & value )\n{\n", st.Name, st.Name)
	g.pf("    return TableJsonWrite( &value, %sTableType(), NULL, 0 );\n}\n\n", st.Name)
	g.pf("int64_t %sToJson( const %s & value, char * buffer, int64_t capacity )\n{\n", st.Name, st.Name)
	g.pf("    return TableJsonWrite( &value, %sTableType(), buffer, capacity );\n}\n\n", st.Name)
}

// tableJsonWalkSource is the walker. It reads and writes ONLY the columns
// every generated header carries, so its text never varies with the unit —
// which is what the generic-walk gate asserts.
const tableJsonWalkSource = `// ---- json walk: begin ----
//
// The TEXT form (docs/SPEC-TABLES.md §16): one table, one text, one walk over the
// reflection descriptors (§8). Reading fills ONE caller-owned instance and
// allocates nothing beyond it; writing targets a caller buffer with the
// wire's measure/write symmetry. Everything AROUND this — which file goes
// with which instance, what key an instance is filed under, how instances
// link into a root table's collections — is a packer's opinion and stays
// with the tool that holds it.
//
// The dialect: trailing commas are accepted on read (the authoring files
// this exists for carry them) and never written; comments are not JSON and
// are refused; unknown keys are skipped and counted; a repeated key is
// last-wins and counted; a key present with the wrong JSON type is skipped
// and counted, never coerced.

static const int32_t kTableJsonMaxDepth = 128;

// A key longer than this cannot name a field, so it is skipped as unknown.
static const int32_t kTableJsonMaxKey = 256;

// The conversion's working buffer. A number's value does not depend on how
// many bytes spell its mantissa (§16.2), so a token of any length is read
// from the document's own extent; a long mantissa keeps its significant
// digits and folds the rest into the exponent. This bounds the KEPT digits,
// never the token.
static const int32_t kTableJsonMaxNumber = 1024;

// Number conversion is the one locale-sensitive corner of the grammar: JSON's
// point is always '.', the runtime's is whatever the program set, and it may
// be more than one byte. The walk never reads that setting and never swaps
// bytes of a number's text. Each conversion runs with THIS THREAD's locale
// switched to the "C" locale for the call and restored after it, so a number
// reads and writes the same under any locale the program set, and another
// thread's locale (or the global one) is never touched.
#if defined( _WIN32 )
inline _locale_t TableJsonCLocale()
{
    static _locale_t c = _create_locale( LC_ALL, "C" );
    return c;
}
inline double TableJsonStrtod( const char * text ) { return _strtod_l( text, NULL, TableJsonCLocale() ); }
inline float TableJsonStrtof( const char * text ) { return _strtof_l( text, NULL, TableJsonCLocale() ); }
inline int TableJsonFormatG( char * text, size_t size, int digits, double value )
{
    return _snprintf_s_l( text, size, _TRUNCATE, "%.*g", TableJsonCLocale(), digits, value );
}
#else
inline locale_t TableJsonCLocale()
{
    static locale_t c = newlocale( LC_ALL_MASK, "C", locale_t() );
    return c;
}
struct TableJsonCNumbers
{
    locale_t previous;
    bool swapped;
    TableJsonCNumbers() : previous( locale_t() ), swapped( false )
    {
        const locale_t c = TableJsonCLocale();
        if ( c != locale_t() )
        {
            previous = uselocale( c );
            swapped = previous != locale_t();
        }
    }
    ~TableJsonCNumbers()
    {
        if ( swapped ) { uselocale( previous ); }
    }
    TableJsonCNumbers( const TableJsonCNumbers & ) = delete;
    TableJsonCNumbers & operator=( const TableJsonCNumbers & ) = delete;
};
inline double TableJsonStrtod( const char * text )
{
    TableJsonCNumbers scope;
    return strtod( text, NULL );
}
inline float TableJsonStrtof( const char * text )
{
    TableJsonCNumbers scope;
    return strtof( text, NULL );
}
inline int TableJsonFormatG( char * text, size_t size, int digits, double value )
{
    TableJsonCNumbers scope;
    return snprintf( text, size, "%.*g", digits, value );
}
#endif

// ---- storage access: the descriptors give an offset and a width, and the
// ---- storage is the HOST's, so every load and store goes through a width
// ---- switch rather than a memcpy into the low bytes of a wider word

// finite: not a NaN, not an infinity. Written without <cmath> — the walk's
// runtime surface stays the handful of functions it already names.
// A vocabulary entry the descriptor could not spell. The generated name
// functions answer "???" for a value outside the declared set, and that is
// not a name — writing it would put a spelling in the text that the reader
// then counts as unknown, turning a refusal into a silent loss.
inline bool TableJsonNamed( const char * name )
{
    return name != NULL && strcmp( name, "???" ) != 0;
}

inline bool TableJsonFinite( double v )
{
    return v == v && v <= 1.7976931348623157e308 && v >= -1.7976931348623157e308;
}

inline uint64_t TableJsonGetRaw( const void * storage, uint32_t width )
{
    switch ( width )
    {
        case 1:
        {
            uint8_t v = 0;
            memcpy( &v, storage, 1 );
            return v;
        }
        case 2:
        {
            uint16_t v = 0;
            memcpy( &v, storage, 2 );
            return v;
        }
        case 4:
        {
            uint32_t v = 0;
            memcpy( &v, storage, 4 );
            return v;
        }
        case 8:
        {
            uint64_t v = 0;
            memcpy( &v, storage, 8 );
            return v;
        }
    }
    return 0;
}

inline void TableJsonSetRaw( void * storage, uint32_t width, uint64_t value )
{
    switch ( width )
    {
        case 1:
        {
            uint8_t v = (uint8_t) value;
            memcpy( storage, &v, 1 );
            break;
        }
        case 2:
        {
            uint16_t v = (uint16_t) value;
            memcpy( storage, &v, 2 );
            break;
        }
        case 4:
        {
            uint32_t v = (uint32_t) value;
            memcpy( storage, &v, 4 );
            break;
        }
        case 8:
        {
            uint64_t v = value;
            memcpy( storage, &v, 8 );
            break;
        }
    }
}

inline int64_t TableJsonGetSigned( const void * storage, uint32_t width )
{
    uint64_t raw = TableJsonGetRaw( storage, width );
    if ( width < 8 )
    {
        uint64_t sign = uint64_t( 1 ) << ( width * 8 - 1 );
        if ( ( raw & sign ) != 0 )
        {
            raw |= ~( ( sign << 1 ) - 1 );
        }
    }
    return (int64_t) raw;
}

// ---- the WIDE kinds (docs/SPEC-TABLES.md §3, §16.2) ----
//
// The 128-bit integers and the fixed-point family convert EXACTLY, over two
// 64-bit lanes: a 128-bit integer is a decimal integer, a fixed value a
// decimal in WHOLE UNITS (1.0, -0.25, 3.0000152587890625) and nothing
// on either path passes through a double. Nothing here needs a 128-bit type
// either, which is what keeps this walk one text for every unit.
struct TableJsonWide
{
    uint64_t lo;
    uint64_t hi;
};

inline bool TableJsonKindWide( uint8_t kind ) { return kind >= 18 && kind <= 29; }
inline bool TableJsonKindWideSigned( uint8_t kind ) { return kind == 18 || ( kind >= 20 && kind <= 24 ); }
inline bool TableJsonKindFixed( uint8_t kind ) { return kind >= 20 && kind <= 29; }
inline bool TableJsonKindInteger( uint8_t kind ) { return ( kind >= 2 && kind <= 9 ) || kind == 18 || kind == 19; }

// A kind whose storage is WIDER THAN 32 BITS is written as a JSON STRING of
// decimal digits and reads as a string only (docs/SPEC-TABLES.md §16.2,
// docs/rulings.json json-wide-integers-refuse-number-token): int64, uint64, int128,
// uint128, and a fixed or ufixed kind of 64 or 128 bits. A kind of 32 bits and
// under stays a JSON number.
inline bool TableJsonKindWideText( const TableFieldInfo * f )
{
    if ( !TableJsonKindInteger( f->kind ) && !TableJsonKindFixed( f->kind ) ) { return false; }
    return f->elem_size > 4;
}

inline bool TableJsonWideZero( TableJsonWide v ) { return v.lo == 0 && v.hi == 0; }
inline bool TableJsonWideNegative( TableJsonWide v ) { return ( v.hi >> 63 ) != 0; }

inline int TableJsonWideCompare( TableJsonWide a, TableJsonWide b, bool is_signed )
{
    if ( is_signed && TableJsonWideNegative( a ) != TableJsonWideNegative( b ) ) { return TableJsonWideNegative( a ) ? -1 : 1; }
    if ( a.hi != b.hi ) { return a.hi < b.hi ? -1 : 1; }
    if ( a.lo != b.lo ) { return a.lo < b.lo ? -1 : 1; }
    return 0;
}

inline TableJsonWide TableJsonWideShl( TableJsonWide v, int n )
{
    TableJsonWide r = { 0, 0 };
    if ( n <= 0 ) { return v; }
    if ( n >= 128 ) { return r; }
    if ( n >= 64 )
    {
        r.hi = v.lo << ( n - 64 );
        return r;
    }
    r.hi = ( v.hi << n ) | ( v.lo >> ( 64 - n ) );
    r.lo = v.lo << n;
    return r;
}

inline TableJsonWide TableJsonWideShr( TableJsonWide v, int n )
{
    TableJsonWide r = { 0, 0 };
    if ( n <= 0 ) { return v; }
    if ( n >= 128 ) { return r; }
    if ( n >= 64 )
    {
        r.lo = v.hi >> ( n - 64 );
        return r;
    }
    r.lo = ( v.lo >> n ) | ( v.hi << ( 64 - n ) );
    r.hi = v.hi >> n;
    return r;
}

inline TableJsonWide TableJsonWideNeg( TableJsonWide v )
{
    TableJsonWide r;
    r.lo = ~v.lo + 1;
    r.hi = ~v.hi + ( r.lo == 0 ? 1 : 0 );
    return r;
}

// v = v * m + a; the return is the carry out of 128 bits
inline uint32_t TableJsonWideMulAdd( TableJsonWide * v, uint32_t m, uint32_t a )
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
inline uint32_t TableJsonWideDiv( TableJsonWide * v, uint32_t d )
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
inline TableJsonWide TableJsonWideLoad( const void * storage, uint32_t width, bool is_signed )
{
    TableJsonWide v = { 0, 0 };
    if ( width == 16 )
    {
        uint64_t half[2];
        memcpy( half, storage, 16 );
        uint16_t probe = 1;
        bool little = *(const uint8_t *) &probe == 1;
        v.lo = little ? half[0] : half[1];
        v.hi = little ? half[1] : half[0];
        return v;
    }
    v.lo = is_signed ? (uint64_t) TableJsonGetSigned( storage, width ) : TableJsonGetRaw( storage, width );
    v.hi = ( is_signed && ( v.lo >> 63 ) != 0 ) ? ~uint64_t( 0 ) : 0;
    return v;
}

inline void TableJsonWideStore( void * storage, uint32_t width, TableJsonWide v )
{
    if ( width == 16 )
    {
        uint16_t probe = 1;
        bool little = *(const uint8_t *) &probe == 1;
        uint64_t half[2];
        half[0] = little ? v.lo : v.hi;
        half[1] = little ? v.hi : v.lo;
        memcpy( storage, half, 16 );
        return;
    }
    TableJsonSetRaw( storage, width, v.lo );
}

// a counted field's companion: a string's length, a bytes' length, a counted
// array's count. Bounded by the declared extent on the way out, so a storage
// invariant a caller broke cannot walk off the end of the array.
inline bool TableJsonCountInContract( const void * base, const TableFieldInfo * f )
{
    if ( !f->counted || f->unbounded || f->unbounded_container )
    {
        return true;
    }
    int32_t count = 0;
    memcpy( &count, (const uint8_t *) base + f->count_offset, sizeof( count ) );
    // a [A..B]T count below its declared Min is outside the contract too
    // (docs/SPEC.md §5.1 row 3); array_min is 0 on every other field
    return count >= f->array_min && count <= f->array_bound;
}

inline bool TableJsonWideInContract( const void * storage, const TableFieldInfo * f )
{
    if ( f->wide == NULL )
    {
        return true;
    }
    const bool is_signed = TableJsonKindWideSigned( f->kind );
    const TableJsonWide raw = TableJsonWideLoad( storage, f->elem_size, is_signed );
    const TableJsonWide lo = { f->wide->lo[0], f->wide->lo[1] };
    const TableJsonWide hi = { f->wide->hi[0], f->wide->hi[1] };
    return TableJsonWideCompare( raw, lo, is_signed ) >= 0 && TableJsonWideCompare( raw, hi, is_signed ) <= 0;
}

inline int32_t TableJsonCount( const void * base, const TableFieldInfo * f )
{
    if ( !f->counted )
    {
        return f->array_bound;
    }
    int32_t count = 0;
    memcpy( &count, (const uint8_t *) base + f->count_offset, sizeof( count ) );
    if ( count < 0 ) { count = 0; }
    if ( count > f->array_bound ) { count = f->array_bound; }
    return count;
}

inline void TableJsonSetCount( void * base, const TableFieldInfo * f, int32_t count )
{
    if ( f->counted )
    {
        memcpy( (uint8_t *) base + f->count_offset, &count, sizeof( count ) );
    }
}

// ---- what a field's kind expects to see in the text ----
//
// One classifier, consulted by both directions, so a reader and a writer can
// never disagree about a kind's JSON form. 'o' object, 'a' array, 's'
// string, 'n' number, 'b' boolean.
//
// A vocabulary field is spelled by NAME: an enum is one name, a flags mask
// is the array of the names of its set bits. The two are told apart by the
// id column — an enum variant rides under a wire id, a flags BIT never does
// (docs/SPEC-TABLES.md §4), so a name function with no id function is flags.
//
// bytes(N) is the one kind whose element kind does not decide its form: it
// shares u8 with a plain array of u8, and rides as base64. The schema type
// name settles it, and "bytes" is a keyword no declaration can claim.
inline bool TableJsonIsBytes( const TableFieldInfo * f )
{
    return f->is_array && f->kind == 6 && strcmp( f->type_name, "bytes" ) == 0;
}

// An ENUM-KEYED array (docs/SPEC-TABLES.md §2.4): its JSON form is an OBJECT
// keyed by variant name, not a positional array, because that is what the
// storage is — one slot per variant, addressed by the variant.
inline bool TableJsonIsKeyed( const TableFieldInfo * f )
{
    return f->key_name != NULL;
}

// THE KEY A STORAGE SLOT HOLDS (§2.4, §8): the storage shifts left, so slot i
// holds the key i + 1 and nothing is stored for None. This is the ONE place
// the walker spells the shift.
inline uint64_t TableJsonKeyedSlotKey( int64_t slot )
{
    return (uint64_t) ( slot + 1 );
}

// A slot whose key names a variant of the keying enum. Every slot in
// [0, array_bound) does, unless the enum carries max-headroom variants outside
// a table closure, where a reserved value names nothing and its key id is 0 —
// the reserved id no declared name can fold to (§5).
inline bool TableJsonKeyedSlotValid( const TableFieldInfo * f, int64_t slot )
{
    return f->key_id( TableJsonKeyedSlotKey( slot ) ) != 0;
}

inline bool TableJsonIsFlags( const TableFieldInfo * f )
{
    return f->enum_name != NULL && f->variant_id == NULL;
}

inline bool TableJsonIsEnum( const TableFieldInfo * f )
{
    return f->variant_id != NULL && f->arms == NULL;
}

inline char TableJsonShape( const TableFieldInfo * f )
{
    if ( TableJsonIsMap( f ) ) return 'o';     // a MAP: an object keyed by the KEY (§2.8)
    if ( f->text_list != 0 ) return 'a';       // a TEXT LIST: the plain array of strings (§2.13)
    if ( f->kind == 12 ) return 's';           // string
    if ( TableJsonIsBytes( f ) ) return 's';   // bytes: base64
    if ( TableJsonIsKeyed( f ) ) return 'o';   // an object keyed by variant NAME
    if ( f->is_array ) return 'a';
    if ( f->arms != NULL ) return 'o';         // union: an object with ONE key
    // an ARRAY ROOT held by value is its one field's array (§16.10), so a
    // field naming it reads and writes an array rather than an object.
    if ( f->kind == 13 && f->table != NULL && f->table->json_array ) return 'a';
    if ( f->kind == 13 ) return 'o';           // nested table or type
    if ( f->kind == 17 ) return f->table != NULL ? 'o' : 's'; // a pointer: the pointee's object in place, or null (§16.7); a byte buffer's string (§2.5)
    if ( TableJsonIsEnum( f ) ) return 's';
    if ( TableJsonIsFlags( f ) ) return 'a';
    if ( f->kind == 36 ) return 's';          // timestamp: an RFC 3339 string (§2.11, §16.2)
    if ( f->kind == 1 ) return 'b';
    return 'n';
}

// the ELEMENT shape of an array field — the same classifier one level down
inline char TableJsonElementShape( const TableFieldInfo * f )
{
    if ( f->text_list != 0 ) return 's';
    if ( f->arms != NULL ) return 'o';        // an element of an array of unions: one key, the arm (§2.6)
    // an element that is an ARRAY ROOT is its field's array (§16.10)
    if ( f->kind == 13 && f->table != NULL && f->table->json_array ) return 'a';
    if ( f->kind == 13 ) return 'o';
    if ( TableJsonIsEnum( f ) ) return 's';
    if ( TableJsonIsFlags( f ) ) return 'a';
    if ( f->kind == 36 ) return 's';          // timestamp: an RFC 3339 string (§2.11, §16.2)
    if ( f->kind == 1 ) return 'b';
    return 'n';
}

// A wide integer or fixed field takes only a string (§16.2); all other
// fields keep their declared shape. Map keys remain JSON strings.
inline bool TableJsonFieldShapeFits( const TableFieldInfo * f, char got )
{
    const char want = TableJsonShape( f );
    if ( want == 'n' && TableJsonKindWideText( f ) ) { return got == 's'; }
    return got == want;
}

inline bool TableJsonElementShapeFits( const TableFieldInfo * f, char got )
{
    const char want = TableJsonElementShape( f );
    if ( want == 'n' && TableJsonKindWideText( f ) ) { return got == 's'; }
    return got == want;
}

// A guarded group rides only when its guard reads true — the wire's own
// elision (§4), carried into the text so a text and a wire written from one
// instance say the same thing. The guard is spelled as its branch condition
// over bool fields of the SAME type ("at_rest", "!at_rest",
// "active && has_target"), so evaluating it is a walk of the same
// descriptor. Nothing is inferred in the other direction: reading places
// every key it can name, and the guard is a plain bool key (§16.2).
inline bool TableJsonGuardHolds( const void * base, const TableTypeInfo * info, const char * guard )
{
    const char * p = guard;
    for ( ;; )
    {
        while ( *p == ' ' || *p == '&' ) { p++; }
        if ( *p == 0 ) { return true; }
        bool want = true;
        if ( *p == '!' )
        {
            want = false;
            p++;
        }
        const char * start = p;
        while ( *p != 0 && *p != ' ' && *p != '&' ) { p++; }
        size_t length = (size_t) ( p - start );
        bool value = false;
        for ( int32_t i = 0; i < info->num_fields; i++ )
        {
            const TableFieldInfo * f = &info->fields[i];
            if ( strlen( f->name ) == length && strncmp( f->name, start, length ) == 0 )
            {
                value = TableJsonGetRaw( (const uint8_t *) base + f->offset, f->elem_size ) != 0;
                break;
            }
        }
        if ( value != want ) { return false; }
    }
}

// ---- writing ----

// The writer sink MEASURES when the buffer is NULL and WRITES when it is
// not, over one code path — so measure and write agree byte for byte, the
// wire's invariant (§9) carried across.
struct TableJsonOut
{
    char * buffer;
    int64_t capacity;
    int64_t offset;
    bool overflow;
    // storage that is not text (ill-formed UTF-8, a zero byte, an unpaired
    // surrogate) refuses the whole write (docs/SPEC-TABLES.md §16.14 W0)
    bool invalid;
    void * graph; // the pointered write's identity map (§16.7); NULL for a fixed table

    void raw( const char * data, int64_t count )
    {
        if ( buffer != NULL )
        {
            if ( offset + count > capacity )
            {
                overflow = true;
                return;
            }
            memcpy( buffer + offset, data, (size_t) count );
        }
        offset += count;
    }
    void put( char c ) { raw( &c, 1 ); }
    void text( const char * s ) { raw( s, (int64_t) strlen( s ) ); }
    void line( int32_t depth )
    {
        put( '\n' );
        for ( int32_t i = 0; i < depth; i++ ) { raw( "  ", 2 ); }
    }
};

inline const char * TableJsonBase64Alphabet()
{
    return "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
}

// Byte-indexed sextets avoid an alphabet scan for every input character.
// -1 preserves the text reader's invalid-character verdict, including NUL.
inline int32_t TableJsonBase64Value( uint8_t c )
{
    static const int8_t values[256] = {
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        62,
        -1,
        -1,
        -1,
        63,
        52,
        53,
        54,
        55,
        56,
        57,
        58,
        59,
        60,
        61,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        0,
        1,
        2,
        3,
        4,
        5,
        6,
        7,
        8,
        9,
        10,
        11,
        12,
        13,
        14,
        15,
        16,
        17,
        18,
        19,
        20,
        21,
        22,
        23,
        24,
        25,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        26,
        27,
        28,
        29,
        30,
        31,
        32,
        33,
        34,
        35,
        36,
        37,
        38,
        39,
        40,
        41,
        42,
        43,
        44,
        45,
        46,
        47,
        48,
        49,
        50,
        51,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
    };
    return values[c];
}

inline void TableJsonWriteBase64( TableJsonOut & out, const uint8_t * data, int32_t length )
{
    const char * alphabet = TableJsonBase64Alphabet();
    out.put( '"' );
    int32_t i = 0;
    for ( ; length - i >= 3; i += 3 )
    {
        uint32_t triple = ( uint32_t( data[i] ) << 16 ) | ( uint32_t( data[i + 1] ) << 8 ) | uint32_t( data[i + 2] );
        char quad[4] = { alphabet[( triple >> 18 ) & 0x3f], alphabet[( triple >> 12 ) & 0x3f],
            alphabet[( triple >> 6 ) & 0x3f], alphabet[triple & 0x3f] };
        out.raw( quad, 4 );
    }
    if ( i < length )
    {
        int32_t left = length - i;
        uint32_t triple = uint32_t( data[i] ) << 16;
        if ( left == 2 ) { triple |= uint32_t( data[i + 1] ) << 8; }
        char quad[4] = { alphabet[( triple >> 18 ) & 0x3f], alphabet[( triple >> 12 ) & 0x3f], '=', '=' };
        if ( left == 2 ) { quad[2] = alphabet[( triple >> 6 ) & 0x3f]; }
        out.raw( quad, 4 );
    }
    out.put( '"' );
}

// One UTF-8 sequence at s, or -1 when the bytes there are not one. Rejects
// the lot: a stray continuation, an overlong form, a surrogate half, and
// anything past U+10FFFF.
inline int32_t TableJsonUtf8( const char * s, int32_t remaining, int32_t * width )
{
    unsigned char lead = (unsigned char) s[0];
    int32_t want = 0;
    int32_t code = 0;
    if ( lead < 0x80 )
    {
        *width = 1;
        return lead;
    }
    else if ( lead >= 0xc2 && lead <= 0xdf )
    {
        want = 2;
        code = lead & 0x1f;
    }
    else if ( lead >= 0xe0 && lead <= 0xef )
    {
        want = 3;
        code = lead & 0x0f;
    }
    else if ( lead >= 0xf0 && lead <= 0xf4 )
    {
        want = 4;
        code = lead & 0x07;
    }
    else
    {
        return -1;
    }
    if ( remaining < want ) { return -1; }
    for ( int32_t i = 1; i < want; i++ )
    {
        unsigned char next = (unsigned char) s[i];
        if ( ( next & 0xc0 ) != 0x80 ) { return -1; }
        code = ( code << 6 ) | ( next & 0x3f );
    }
    if ( want == 3 && code < 0x800 ) { return -1; }          // overlong
    if ( want == 4 && code < 0x10000 ) { return -1; }        // overlong
    if ( code >= 0xd800 && code <= 0xdfff ) { return -1; }   // a surrogate half
    if ( code > 0x10ffff ) { return -1; }
    *width = want;
    return code;
}

// The inverse: one code point encoded as UTF-8 into unit, its length
// answered. Both text kinds' writers reach it, and so does the escape
// grammar. An ill-formed sequence is refused, never replaced with U+FFFD
// (docs/SPEC-TABLES.md §16.14 W0).
inline int32_t TableJsonEncodeUtf8( uint32_t code, char * unit )
{
    if ( code < 0x80 )
    {
        unit[0] = (char) code;
        return 1;
    }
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

// A JSON text MUST be valid UTF-8 (RFC 8259 §8.1). No wire and no text can
// put ill-formed UTF-8 into a narrow field, so storage that holds it was put
// there by a program, and the WRITE REFUSES (docs/SPEC-TABLES.md §16.14 W0):
// a silent U+FFFD would make two different strings one text. A zero byte is
// storage that is not text here too: the reader refuses a placed U+0000
// (§16.3), so the writer refuses it rather than spelling a text its own
// reader refuses. The sink is marked invalid and the write answers -1;
// nothing it wrote is a text.
inline void TableJsonWriteString( TableJsonOut & out, const char * s, int32_t length )
{
    static const char hex[] = "0123456789abcdef";
    out.put( '"' );
    for ( int32_t i = 0; i < length; i++ )
    {
        unsigned char c = (unsigned char) s[i];
        switch ( c )
        {
            case '"': out.raw( "\\\"", 2 ); break;
            case '\\': out.raw( "\\\\", 2 ); break;
            case '\b': out.raw( "\\b", 2 ); break;
            case '\f': out.raw( "\\f", 2 ); break;
            case '\n': out.raw( "\\n", 2 ); break;
            case '\r': out.raw( "\\r", 2 ); break;
            case '\t': out.raw( "\\t", 2 ); break;
            default:
                if ( c == 0 )
                {
                    out.invalid = true; // not text: the write refuses (§16.14 W0)
                    out.put( '"' );
                    return;
                }
                if ( c < 0x20 )
                {
                    char escape[6] = { '\\', 'u', '0', '0', hex[c >> 4], hex[c & 0xf] };
                    out.raw( escape, 6 );
                }
                else if ( c < 0x80 )
                {
                    out.put( (char) c );
                }
                else
                {
                    int32_t width = 0;
                    if ( TableJsonUtf8( s + i, length - i, &width ) < 0 )
                    {
                        out.invalid = true; // not text: the write refuses (§16.14 W0)
                        out.put( '"' );
                        return;
                    }
                    else
                    {
                        out.raw( s + i, width );
                        i += width - 1;
                    }
                }
                break;
        }
    }
    out.put( '"' );
}

inline void TableJsonWriteUnsigned( TableJsonOut & out, uint64_t value )
{
    char digits[24];
    int32_t n = 0;
    do
    {
        digits[n++] = (char) ( '0' + (int) ( value % 10 ) );
        value /= 10;
    } while ( value != 0 );
    char text[24];
    for ( int32_t i = 0; i < n; i++ ) { text[i] = digits[n - 1 - i]; }
    out.raw( text, n );
}

inline void TableJsonWriteSigned( TableJsonOut & out, int64_t value )
{
    if ( value < 0 )
    {
        out.put( '-' );
        TableJsonWriteUnsigned( out, uint64_t( 0 ) - (uint64_t) value );
        return;
    }
    TableJsonWriteUnsigned( out, (uint64_t) value );
}

// A wide kind writes its raw storage as §16.2's text: a 128-bit integer as a
// decimal integer; a fixed value in WHOLE UNITS as the shortest exact decimal
// with at least one fractional digit (1.0, -0.25), the spelling the schema text
// gives a fixed default. The fraction terminates because a dyadic fraction has
// a finite decimal expansion — at most F digits.
inline void TableJsonWriteWide( TableJsonOut & out, const void * storage, const TableFieldInfo * f )
{
    bool is_signed = TableJsonKindWideSigned( f->kind );
    TableJsonWide v = TableJsonWideLoad( storage, f->elem_size, is_signed );
    if ( is_signed && TableJsonWideNegative( v ) )
    {
        out.put( '-' );
        v = TableJsonWideNeg( v );
    }
    int frac = f->frac_bits;
    TableJsonWide whole = TableJsonWideShr( v, frac );
    char digits[40];
    int32_t n = 0;
    do
    {
        digits[n++] = (char) ( '0' + (int) TableJsonWideDiv( &whole, 10 ) );
    } while ( !TableJsonWideZero( whole ) );
    char text[40];
    for ( int32_t i = 0; i < n; i++ ) { text[i] = digits[n - 1 - i]; }
    out.raw( text, n );
    if ( !TableJsonKindFixed( f->kind ) ) { return; }
    out.put( '.' );
    // the fraction bits alone: v with everything at and above bit F cleared
    TableJsonWide fraction = v;
    if ( frac < 64 )
    {
        fraction.hi = 0;
        fraction.lo &= ( uint64_t( 1 ) << frac ) - 1;
    }
    else
    {
        fraction.hi &= ( uint64_t( 1 ) << ( frac - 64 ) ) - 1;
    }
    if ( frac == 0 ) { fraction.lo = 0; }
    if ( TableJsonWideZero( fraction ) )
    {
        out.put( '0' );
        return;
    }
    while ( !TableJsonWideZero( fraction ) )
    {
        // ×10: the digit is what lands at and above bit F, including the
        // carry out of 128 bits when F leaves no room for it below
        uint32_t carry = TableJsonWideMulAdd( &fraction, 10, 0 );
        uint64_t digit = TableJsonWideShr( fraction, frac ).lo;
        if ( frac > 64 ) { digit |= uint64_t( carry ) << ( 128 - frac ); }
        out.put( (char) ( '0' + (int) digit ) );
        if ( frac < 64 )
        {
            fraction.hi = 0;
            fraction.lo &= ( uint64_t( 1 ) << frac ) - 1;
        }
        else
        {
            fraction.hi &= ( uint64_t( 1 ) << ( frac - 64 ) ) - 1;
        }
    }
}

// A float writes at the SHORTEST precision that reads back as the same value
// at the field's own width, so a round trip is exact and a text stays
// readable. Non-finite values have no JSON spelling at all, and the writer
// REFUSES rather than losing one silently — the same rule measure and save
// already apply to an enum value no variant names (§5).
inline bool TableJsonWriteFloat( TableJsonOut & out, double value, bool single )
{
    if ( !TableJsonFinite( value ) ) { return false; }
    char text[64];
    int low = single ? 6 : 15;
    int high = single ? 9 : 17;
    int length = 0;
    for ( int digits = low;; digits++ )
    {
        length = TableJsonFormatG( text, sizeof( text ), digits, value );
        if ( length <= 0 || length >= (int) sizeof( text ) ) { return false; }
        if ( digits >= high ) { break; }
        if ( single )
        {
            if ( (double) TableJsonStrtof( text ) == value ) { break; }
        }
        else
        {
            if ( TableJsonStrtod( text ) == value ) { break; }
        }
    }
    out.raw( text, length );
    return true;
}

// ---- the timestamp's text (docs/SPEC-TABLES.md §2.11, §16.2) ----
//
// A timestamp is an int64 count of nanoseconds since the Unix epoch and its
// JSON text is exactly RFC 3339 §5.6's date-time, in UTC with a Z offset.
// The writer emits the canonical form Go's time.RFC3339Nano emits — a
// nine-digit fraction with trailing zeros removed, and none when the count is
// whole — so the text a read accepted writes back as the same instant. The
// rule this port carries is internal/rfc3339's; the source of truth for the
// accepted and refused spellings is internal/rfc3339/rfc3339_test.go and
// internal/codegen/gotable/timestampstrict_test.go.

// civil_from_days: the inverse of the civil-days algorithm the reader uses,
// Hinnant's exact form, good for the four-digit years RFC 3339 allows.
inline void TableJsonCivilFromDays( int64_t z, int * year, int * month, int * day )
{
    z += 719468;
    const int64_t era = ( z >= 0 ? z : z - 146096 ) / 146097;
    const int64_t doe = z - era * 146097;
    const int64_t yoe = ( doe - doe / 1460 + doe / 36524 - doe / 146096 ) / 365;
    const int64_t y = yoe + era * 400;
    const int64_t doy = doe - ( 365 * yoe + yoe / 4 - yoe / 100 );
    const int64_t mp = ( 5 * doy + 2 ) / 153;
    const int64_t d = doy - ( 153 * mp + 2 ) / 5 + 1;
    const int64_t m = mp < 10 ? mp + 3 : mp - 9;
    *year = (int) ( y + ( m <= 2 ? 1 : 0 ) );
    *month = (int) m;
    *day = (int) d;
}

inline bool TableJsonWriteTimestamp( TableJsonOut & out, const void * storage )
{
    int64_t nanos = 0;
    memcpy( &nanos, storage, sizeof( nanos ) );
    // floor division, so a negative count before the epoch keeps its fraction
    int64_t seconds = nanos / 1000000000;
    int64_t fraction = nanos % 1000000000;
    if ( fraction < 0 )
    {
        fraction += 1000000000;
        seconds -= 1;
    }
    int64_t days = seconds / 86400;
    int64_t second_of_day = seconds % 86400;
    if ( second_of_day < 0 )
    {
        second_of_day += 86400;
        days -= 1;
    }
    int year = 0, month = 0, day = 0;
    TableJsonCivilFromDays( days, &year, &month, &day );
    const int hour = (int) ( second_of_day / 3600 );
    const int minute = (int) ( ( second_of_day / 60 ) % 60 );
    const int second = (int) ( second_of_day % 60 );
    char text[48];
    const int length = snprintf( text, sizeof( text ), "%04d-%02d-%02dT%02d:%02d:%02d", year, month, day, hour, minute, second );
    if ( length <= 0 || length >= (int) sizeof( text ) ) { return false; }
    out.put( '"' );
    out.raw( text, length );
    if ( fraction != 0 )
    {
        char digits[32];
        snprintf( digits, sizeof( digits ), "%09lld", (long long) fraction );
        int placed = 9;
        while ( placed > 1 && digits[placed - 1] == '0' ) { placed--; }
        out.put( '.' );
        out.raw( digits, placed );
    }
    out.put( 'Z' );
    out.put( '"' );
    return true;
}

inline bool TableJsonWriteValue( TableJsonOut & out, const void * base, const TableTypeInfo * info, int32_t depth );
// a UNION ARM that names no declaration writes through the field walk one key
// down (docs/SPEC-TABLES.md §2.6, §16.2), which is defined below
inline const char * schema_table_json_unbounded_text_at_( const void * slot, int32_t & len )
{
    int64_t delta = 0;
    memcpy( &delta, slot, 8 );
    if ( delta == 0 )
    {
        len = 0;
        return "";
    }
    const uint8_t * raw = (const uint8_t *) ( (uintptr_t) slot + (uintptr_t) delta );
    uint32_t u = 0;
    memcpy( &u, raw, 4 );
    len = (int32_t) u;
    return (const char *) ( raw + 8 );
}

inline bool schema_table_json_write_text_element_( TableJsonOut & out, const uint8_t * element, const TableFieldInfo * f )
{
    const TableFieldInfo * value = &f->table->fields[0];
    if ( f->text_list == 2 && TableJsonGetRaw( element + value->present_offset, 1 ) == 0 )
    {
        out.raw( "null", 4 );
        return true;
    }
    const uint8_t * val_storage = element + value->offset;
    if ( value->unbounded )
    {
        int32_t len = 0;
        const char * s = schema_table_json_unbounded_text_at_( val_storage, len );
        TableJsonWriteString( out, s, len );
        return true;
    }
    if ( !TableJsonCountInContract( element, value ) )
    {
        return false;
    }
    TableJsonWriteString( out, (const char *) val_storage, TableJsonCount( element, value ) );
    return true;
}

inline bool TableJsonWriteField( TableJsonOut & out, const void * base, const TableFieldInfo * f, int32_t depth );

// one scalar, at one storage address: a nested object, a union, a
// vocabulary, or a number
inline bool TableJsonWriteScalar( TableJsonOut & out, const void * storage, const TableFieldInfo * f, int32_t depth )
{
    if ( f->arms != NULL )
    {
        // a union is an object with ONE key, the arm's name; None is {}
        const TableUnionInfo * arms = f->arms();
        uint64_t tag = TableJsonGetRaw( (const uint8_t *) storage + arms->tag_offset, arms->tag_size );
        // the union's object, None's {} included, is a container the read
        // counts, so the write refuses it past the cap (§16.14 W2)
        if ( depth > kTableJsonMaxDepth ) { return false; }
        if ( tag == 0 )
        {
            out.raw( "{}", 2 );
            return true;
        }
        if ( (int64_t) tag > f->enum_max )
        {
            return false; // a tag no arm names, exactly as measure refuses it
        }
        const char * arm = f->enum_name( tag );
        // and refuse on the NAME, not merely on the bound: §16.2 says a value
        // no variant NAMES is refused, so the check is the name. Writing
        // whatever came back would emit "???", a spelling the reader counts
        // as unknown — a silent round-trip loss in place of a refusal.
        if ( !TableJsonNamed( arm ) ) { return false; }
        out.put( '{' );
        out.line( depth + 1 );
        TableJsonWriteString( out, arm, (int32_t) strlen( arm ) );
        out.raw( ": ", 2 );
        // THE ARM'S VALUE TAKES THE ARM'S OWN ROW (§16.2): an arm that names
        // no declaration carries the FIELD descriptor a field of its type
        // would carry, offsets taken inside the union storage (§2.6), so the
        // value walks through the field writer one key down.
        if ( arms->arms[tag].field != NULL )
        {
            // R10: a counted [A..B] arm holds its minimum wherever it sits, and
            // the write contract is a debug assert on this leg (docs/SPEC.md
            // §5.1, row 3); the refusal below stays for a release build
#ifdef schema_assert
            schema_assert( TableJsonCountInContract( storage, arms->arms[tag].field ) );
#endif
            if ( !TableJsonWriteField( out, storage, arms->arms[tag].field, depth + 1 ) )
            {
                return false;
            }
        }
        else if ( arms->arms[tag].table == NULL )
        {
            out.raw( "null", 4 ); // a payload-free arm: the name selects it (§2.6)
        }
        else if ( !TableJsonWriteValue( out, (const uint8_t *) storage + arms->arms[tag].offset, arms->arms[tag].table, depth + 1 ) )
        {
            return false;
        }
        out.line( depth );
        out.put( '}' );
        return true;
    }
    if ( f->kind == 13 )
    {
        return TableJsonWriteValue( out, storage, f->table, depth );
    }
    if ( TableJsonIsEnum( f ) )
    {
        uint64_t value = TableJsonGetRaw( storage, f->elem_size );
        // a value no variant names has no text spelling, exactly as it has no
        // wire identity: the writer REFUSES rather than writing None over it,
        // the rule measure and save already apply (docs/SPEC-TABLES.md §5)
        if ( (int64_t) value > f->enum_max ) { return false; }
        // A DEPRECATED VARIANT IS NEVER WRITTEN (docs/SPEC-TABLES.md §2.15):
        // a write-side check, so a debug assert in this language (SPEC.md §5.1)
#ifdef schema_assert
        schema_assert( f->enum_deprecated == NULL || !f->enum_deprecated( value ) );
#endif
        if ( value != 0 && f->variant_id( value ) == 0 ) { return false; }
        const char * name = f->enum_name( value );
        if ( !TableJsonNamed( name ) ) { return false; }
        TableJsonWriteString( out, name, (int32_t) strlen( name ) );
        return true;
    }
    if ( TableJsonIsFlags( f ) )
    {
        // a flags value is an array of names, a container the read counts,
        // [] included, so the write refuses it past the cap (§16.14 W2)
        if ( depth > kTableJsonMaxDepth ) { return false; }
        uint64_t bits = TableJsonGetRaw( storage, f->elem_size );
        if ( bits == 0 )
        {
            out.raw( "[]", 2 );
            return true;
        }
        out.put( '[' );
        bool first = true;
        for ( int64_t bit = 0; bit < 64; bit++ )
        {
            if ( ( bits & ( uint64_t( 1 ) << bit ) ) == 0 ) { continue; }
            if ( bit > f->enum_max )
            {
                return false; // a bit no variant names has no text spelling
            }
            const char * name = f->enum_name( (uint64_t) bit );
            if ( !TableJsonNamed( name ) ) { return false; }
            if ( !first ) { out.put( ',' ); }
            first = false;
            out.line( depth + 1 );
            TableJsonWriteString( out, name, (int32_t) strlen( name ) );
        }
        out.line( depth );
        out.put( ']' );
        return true;
    }
    if ( f->has_range && f->kind >= 2 && f->kind <= 9 )
    {
        if ( f->kind <= 5 )
        {
            const int64_t val = TableJsonGetSigned( storage, f->elem_size );
            if ( val < f->range_int_min || val > f->range_int_max ) { return false; }
        }
        else
        {
            const uint64_t val = TableJsonGetRaw( storage, f->elem_size );
            if ( val < f->range_uint_min || val > f->range_uint_max ) { return false; }
        }
    }
    switch ( f->kind )
    {
        case 36: // a timestamp: RFC 3339 §5.6's date-time, in UTC (§2.11, §16.2)
            return TableJsonWriteTimestamp( out, storage );
        case 1:
            out.text( TableJsonGetRaw( storage, f->elem_size ) != 0 ? "true" : "false" );
            return true;
        case 10:
        {
            float v = 0.0f;
            memcpy( &v, storage, sizeof( v ) );
            if ( f->has_range && ( v < (float) f->range_min || v > (float) f->range_max ) ) { return false; }
            // A COMPRESSED FLOAT'S -0 IS WRITTEN AS +0 (docs/SPEC-TABLES.md
            // §3.3; docs/rulings.json fixed-compressed-negzero), tested on the
            // bits so a NaN still reaches the writer's refusal
            uint32_t bits = 0;
            memcpy( &bits, &v, sizeof( bits ) );
            if ( f->has_range && bits == 0x80000000u ) { v = 0.0f; }
            return TableJsonWriteFloat( out, (double) v, true );
        }
        case 11:
        {
            double v = 0.0;
            memcpy( &v, storage, sizeof( v ) );
            if ( f->has_range && ( v < f->range_min || v > f->range_max ) ) { return false; }
            uint64_t bits = 0;
            memcpy( &bits, &v, sizeof( bits ) );
            if ( f->has_range && bits == 0x8000000000000000ull ) { v = 0.0; } // a compressed float's -0 is written as +0 (§3.3)
            return TableJsonWriteFloat( out, v, false );
        }
        case 2:
        case 3:
        case 4:
            TableJsonWriteSigned( out, TableJsonGetSigned( storage, f->elem_size ) );
            return true;
        case 5:
            // int64: WIDER THAN 32 BITS, so it is written as a STRING of
            // decimal digits (docs/SPEC-TABLES.md §16.2, §16.14 W10)
            out.put( '"' );
            TableJsonWriteSigned( out, TableJsonGetSigned( storage, f->elem_size ) );
            out.put( '"' );
            return true;
        default:
            if ( TableJsonKindWide( f->kind ) )
            {
                if ( !TableJsonWideInContract( storage, f ) ) { return false; }
                const bool string = TableJsonKindWideText( f );
                if ( string ) { out.put( '"' ); }
                TableJsonWriteWide( out, storage, f );
                if ( string ) { out.put( '"' ); }
                return true;
            }
            if ( f->kind == 9 )
            {
                // uint64: the unsigned wide row, the string form's digits
                out.put( '"' );
                TableJsonWriteUnsigned( out, TableJsonGetRaw( storage, f->elem_size ) );
                out.put( '"' );
                return true;
            }
            TableJsonWriteUnsigned( out, TableJsonGetRaw( storage, f->elem_size ) );
            return true;
    }
}

inline bool TableJsonWriteField( TableJsonOut & out, const void * base, const TableFieldInfo * f, int32_t depth )
{
    const uint8_t * storage = (const uint8_t *) base + f->offset;
    if ( TableJsonIsMap( f ) )
    {
        return TableJsonWriteMap( out, (const void *) storage, f, depth );
    }
    if ( TableJsonIsList( f ) )
    {
        return TableJsonWriteList( out, (const void *) storage, f, depth );
    }
    if ( !TableJsonCountInContract( base, f ) )
    {
        return false;
    }
    if ( f->text_list != 0 )
    {
        // the text list, [] included, is a container the read counts (§16.14 W2)
        if ( depth > kTableJsonMaxDepth ) { return false; }
        const int32_t count = TableJsonCount( base, f );
        if ( count == 0 )
        {
            out.raw( "[]", 2 );
            return true;
        }
        out.put( '[' );
        for ( int32_t i = 0; i < count; i++ )
        {
            if ( i > 0 ) { out.put( ',' ); }
            out.line( depth + 1 );
            if ( !schema_table_json_write_text_element_( out, storage + (int64_t) i * f->elem_size, f ) ) { return false; }
        }
        out.line( depth );
        out.put( ']' );
        return true;
    }
    if ( f->kind == 17 && !f->is_array )
    {
        return TableJsonWritePointer( out, storage, f, depth );
    }
    if ( f->kind == 17 )
    {
        // an ARRAY OF POINTERS (§2.1): the pointer row per element — the
        // pointee's object in place, null, or ` + "`&node`" + ` for a shared one (§16.7);
        // the array, [] included, is a container the read counts (§16.14 W2)
        if ( depth > kTableJsonMaxDepth ) { return false; }
        int32_t count = TableJsonCount( base, f );
        if ( count == 0 )
        {
            out.raw( "[]", 2 );
            return true;
        }
        out.put( '[' );
        for ( int32_t i = 0; i < count; i++ )
        {
            if ( i > 0 ) { out.put( ',' ); }
            out.line( depth + 1 );
            if ( !TableJsonWritePointer( out, storage + (int64_t) i * f->elem_size, f, depth + 1 ) ) { return false; }
        }
        out.line( depth );
        out.put( ']' );
        return true;
    }
    if ( f->kind == 12 )
    {
        if ( f->unbounded )
        {
            int32_t len = 0;
            const char * str = schema_table_json_unbounded_text_at_( storage, len );
            TableJsonWriteString( out, str, len );
            return true;
        }
        TableJsonWriteString( out, (const char *) storage, TableJsonCount( base, f ) );
        return true;
    }
    if ( TableJsonIsBytes( f ) )
    {
        TableJsonWriteBase64( out, storage, TableJsonCount( base, f ) );
        return true;
    }
    if ( TableJsonIsKeyed( f ) )
    {
        // one entry per SLOT, keyed by the variant that owns it, so inserting
        // a variant next season moves nothing in the text either. Slot i holds
        // the key i + 1: nothing is stored for None, so nothing is written for it.
        // The keyed object, {} included, is a container the read counts (§16.14 W2).
        if ( depth > kTableJsonMaxDepth ) { return false; }
        out.put( '{' );
        bool first = true;
        for ( int64_t slot = 0; slot < f->array_bound; slot++ )
        {
            if ( !TableJsonKeyedSlotValid( f, slot ) ) { continue; }
            if ( !first ) { out.put( ',' ); }
            first = false;
            out.line( depth + 1 );
            const char * key = f->key_name( TableJsonKeyedSlotKey( slot ) );
            TableJsonWriteString( out, key, (int32_t) strlen( key ) );
            out.raw( ": ", 2 );
            if ( !TableJsonWriteScalar( out, storage + slot * f->elem_size, f, depth + 1 ) )
            {
                return false;
            }
        }
        if ( first )
        {
            out.raw( "}", 1 );
            return true;
        }
        out.line( depth );
        out.put( '}' );
        return true;
    }
    if ( f->is_array )
    {
        // the array, [] included, is a container the read counts (§16.14 W2)
        if ( depth > kTableJsonMaxDepth ) { return false; }
        int32_t count = TableJsonCount( base, f );
        if ( count == 0 )
        {
            out.raw( "[]", 2 );
            return true;
        }
        out.put( '[' );
        for ( int32_t i = 0; i < count; i++ )
        {
            if ( i > 0 ) { out.put( ',' ); }
            out.line( depth + 1 );
            if ( !TableJsonWriteScalar( out, storage + (int64_t) i * f->elem_size, f, depth + 1 ) )
            {
                return false;
            }
        }
        out.line( depth );
        out.put( ']' );
        return true;
    }
    return TableJsonWriteScalar( out, storage, f, depth );
}

// One instance's fields, in DECLARATION ORDER, defaults included — a text is
// for people and tools, and a text that elides is a text a reader has to know
// the schema to complete. ` + "`any`" + ` says whether the object is already open on
// entry — a shared node's ` + "`&node`" + ` opens it before the fields (§16.7) — and
// whether it is open on return.
inline bool TableJsonWriteFields( TableJsonOut & out, const void * base, const TableTypeInfo * info, int32_t depth, bool & any )
{
    for ( int32_t i = 0; i < info->num_fields; i++ )
    {
        const TableFieldInfo * f = &info->fields[i];
        if ( f->guard[0] != 0 && !TableJsonGuardHolds( base, info, f->guard ) ) { continue; }
        // an ABSENT optional writes no key: presence of the key IS the
        // presence (§16.2), so an absent field is an absent key and nothing
        // else would read back as absent
        if ( f->optional &&
            TableJsonGetRaw( (const uint8_t *) base + f->present_offset, 1 ) == 0 )
        {
            continue;
        }
        if ( !any ) { out.put( '{' ); }
        else
        {
            out.put( ',' );
        }
        any = true;
        out.line( depth + 1 );
        TableJsonWriteString( out, f->json, (int32_t) strlen( f->json ) );
        out.raw( ": ", 2 );
        if ( !TableJsonWriteField( out, base, f, depth + 1 ) ) { return false; }
    }
    return true;
}

// One instance as one object. The writer carries the reader's depth cap
// (§16.2): a pointer chain nests as deep as it is long (§16.7), and a text the
// writer produced past the cap would be a text the reader refuses.
inline bool TableJsonWriteValue( TableJsonOut & out, const void * base, const TableTypeInfo * info, int32_t depth )
{
    if ( depth > kTableJsonMaxDepth ) { return false; }
    // json = "array" (§16.10): the text is the one field's array, not an
    // object keyed by that field.
    if ( info->json_array && info->num_fields == 1 ) { return TableJsonWriteField( out, base, &info->fields[0], depth ); }
    bool any = false;
    if ( !TableJsonWriteFields( out, base, info, depth, any ) ) { return false; }
    if ( !any )
    {
        out.raw( "{}", 2 );
        return true;
    }
    out.line( depth );
    out.put( '}' );
    return true;
}

// ---- reading ----

struct TableJsonIn
{
    const char * text;
    int64_t size;
    int64_t pos;
    TableReport * report;
    bool bad;     // the text is not JSON: the walk stops and the read is discarded whole
    void * graph; // the pointered read's builder and label map (§16.7); NULL for a fixed table
    // EVERY KEY OF EVERY OBJECT THE TEXT WALKS (docs/SPEC-TABLES.md §16.2,
    // §16.12), decoded into one stack: an object marks the count when it opens,
    // compares only the keys above its mark, and cuts the stack back when it
    // closes, so a key repeated in one object refuses while the same key in two
    // objects, or in an object and one nested inside it, does not. The arrays
    // grow with the text and never past it.
    char * key_bytes;
    int64_t key_bytes_size;
    int64_t key_bytes_used;
    int64_t * key_offset;
    int32_t * key_length;
    int64_t key_count;
    int64_t key_capacity;
    int64_t key_mark; // the first key of the object being walked
    // THE KEY INDEX: every key on the stack, by its hash, in an open-addressed
    // table of stack positions plus one (zero is an empty slot), so a key is
    // checked against its object in expected constant time and never against
    // every key the object holds, which made one object of n keys n^2/2
    // compares. The table is at least twice the keys it holds, and the keys
    // leave it in the reverse of the order they came, which restores a linear
    // probe table exactly. The hash is seeded per read from addresses the
    // process chose, so a text cannot be written against one fixed function.
    int64_t * key_index;
    int64_t key_index_size; // a power of two
    uint64_t key_seed;
    static constexpr int64_t kInlineKeys = 128;
    static constexpr int64_t kInlineKeyBytes = 4096;
    static constexpr int64_t kInlineKeyIndex = 256;
    int64_t key_inline_offset[kInlineKeys];
    int32_t key_inline_length[kInlineKeys];
    char key_inline_bytes[kInlineKeyBytes];
    int64_t key_inline_index[kInlineKeyIndex];
};

inline void TableJsonKeysInit( TableJsonIn & in )
{
    in.key_bytes = in.key_inline_bytes;
    in.key_bytes_size = TableJsonIn::kInlineKeyBytes;
    in.key_bytes_used = 0;
    in.key_offset = in.key_inline_offset;
    in.key_length = in.key_inline_length;
    in.key_count = 0;
    in.key_capacity = TableJsonIn::kInlineKeys;
    in.key_mark = 0;
    in.key_index = in.key_inline_index;
    in.key_index_size = TableJsonIn::kInlineKeyIndex;
    for ( int64_t i = 0; i < TableJsonIn::kInlineKeyIndex; i++ ) { in.key_inline_index[i] = 0; }
    uint64_t seed = (uint64_t) (uintptr_t) &in * 0x9E3779B97F4A7C15ull ^ (uint64_t) (uintptr_t) in.text ^ 0xCBF29CE484222325ull;
    seed ^= seed >> 33;
    seed *= 0xFF51AFD7ED558CCDull;
    seed ^= seed >> 33;
    in.key_seed = seed;
}

inline void TableJsonKeysShutdown( TableJsonIn & in )
{
    if ( in.key_bytes != NULL && in.key_bytes != in.key_inline_bytes ) { free( in.key_bytes ); }
    if ( in.key_offset != NULL && in.key_offset != in.key_inline_offset ) { free( in.key_offset ); }
    if ( in.key_length != NULL && in.key_length != in.key_inline_length ) { free( in.key_length ); }
    if ( in.key_index != NULL && in.key_index != in.key_inline_index ) { free( in.key_index ); }
    TableJsonKeysInit( in );
}

// TableJsonKeyHash is a key's slot in the KEY INDEX, under this read's seed.
inline uint64_t TableJsonKeyHash( const TableJsonIn & in, const char * key, int32_t length )
{
    uint64_t h = in.key_seed ^ ( (uint64_t) (uint32_t) length * 0x9E3779B97F4A7C15ull );
    for ( int32_t i = 0; i < length; i++ ) { h = ( h ^ (uint8_t) key[i] ) * 0x100000001B3ull; }
    h ^= h >> 33;
    h *= 0xFF51AFD7ED558CCDull;
    h ^= h >> 33;
    h *= 0xC4CEB9FE1A85EC53ull;
    h ^= h >> 33;
    return h;
}

// places stack position i in the KEY INDEX, at the first empty slot of its probe
inline void TableJsonKeyIndexPlace( TableJsonIn & in, int64_t i )
{
    const uint64_t mask = (uint64_t) in.key_index_size - 1;
    uint64_t slot = TableJsonKeyHash( in, in.key_bytes + in.key_offset[i], in.key_length[i] ) & mask;
    while ( in.key_index[slot] != 0 ) { slot = ( slot + 1 ) & mask; }
    in.key_index[slot] = i + 1;
}

// TableJsonKeysCut takes the stack back to count keys, the newest first, which
// leaves the KEY INDEX exactly as it stood before they came.
inline void TableJsonKeysCut( TableJsonIn & in, int64_t count )
{
    const uint64_t mask = (uint64_t) in.key_index_size - 1;
    for ( int64_t i = in.key_count - 1; i >= count; i-- )
    {
        uint64_t slot = TableJsonKeyHash( in, in.key_bytes + in.key_offset[i], in.key_length[i] ) & mask;
        while ( in.key_index[slot] != i + 1 ) { slot = ( slot + 1 ) & mask; }
        in.key_index[slot] = 0;
    }
    in.key_count = count;
}

// ONE OBJECT's key window: the stack's mark at its opening is where it must be
// when the object closes, so a nested object's keys never stand among its own,
// and its own window starts there, so its enclosing objects' keys never stand
// among a nested object's.
struct TableJsonKeyScope
{
    TableJsonIn & in;
    int64_t count;
    int64_t used;
    int64_t mark;
    TableJsonKeyScope( TableJsonIn & owner ) : in( owner ), count( owner.key_count ), used( owner.key_bytes_used ), mark( owner.key_mark )
    {
        in.key_mark = in.key_count;
    }
    ~TableJsonKeyScope()
    {
        TableJsonKeysCut( in, count );
        in.key_bytes_used = used;
        in.key_mark = mark;
    }
};

inline bool TableJsonKeysGrow( TableJsonIn & in, int64_t count, int64_t bytes )
{
    if ( count > in.key_capacity )
    {
        int64_t capacity = in.key_capacity != 0 ? in.key_capacity : TableJsonIn::kInlineKeys;
        while ( capacity < count ) { capacity *= 2; }
        int64_t * offset = NULL;
        if ( in.key_offset == in.key_inline_offset )
        {
            offset = (int64_t *) malloc( (size_t) capacity * sizeof( int64_t ) );
            if ( offset == NULL ) { return false; }
            if ( in.key_count > 0 ) { memcpy( offset, in.key_inline_offset, (size_t) in.key_count * sizeof( int64_t ) ); }
        }
        else
        {
            offset = (int64_t *) realloc( in.key_offset, (size_t) capacity * sizeof( int64_t ) );
            if ( offset == NULL ) { return false; }
        }
        in.key_offset = offset;
        int32_t * length = NULL;
        if ( in.key_length == in.key_inline_length )
        {
            length = (int32_t *) malloc( (size_t) capacity * sizeof( int32_t ) );
            if ( length == NULL ) { return false; }
            if ( in.key_count > 0 ) { memcpy( length, in.key_inline_length, (size_t) in.key_count * sizeof( int32_t ) ); }
        }
        else
        {
            length = (int32_t *) realloc( in.key_length, (size_t) capacity * sizeof( int32_t ) );
            if ( length == NULL ) { return false; }
        }
        in.key_length = length;
        in.key_capacity = capacity;
    }
    if ( count * 2 > in.key_index_size )
    {
        int64_t size = in.key_index_size;
        while ( count * 2 > size ) { size *= 2; }
        int64_t * index = (int64_t *) malloc( (size_t) size * sizeof( int64_t ) );
        if ( index == NULL ) { return false; }
        for ( int64_t i = 0; i < size; i++ ) { index[i] = 0; }
        if ( in.key_index != in.key_inline_index ) { free( in.key_index ); }
        in.key_index = index;
        in.key_index_size = size;
        // the live keys go back in in stack order, so the newest still leaves first
        for ( int64_t i = 0; i < in.key_count; i++ ) { TableJsonKeyIndexPlace( in, i ); }
    }
    if ( bytes > in.key_bytes_size )
    {
        int64_t size = in.key_bytes_size != 0 ? in.key_bytes_size : TableJsonIn::kInlineKeyBytes;
        while ( size < bytes ) { size *= 2; }
        char * grown = NULL;
        if ( in.key_bytes == in.key_inline_bytes )
        {
            grown = (char *) malloc( (size_t) size );
            if ( grown == NULL ) { return false; }
            if ( in.key_bytes_used > 0 ) { memcpy( grown, in.key_inline_bytes, (size_t) in.key_bytes_used ); }
        }
        else
        {
            grown = (char *) realloc( in.key_bytes, (size_t) size );
            if ( grown == NULL ) { return false; }
        }
        in.key_bytes = grown;
        in.key_bytes_size = size;
    }
    return true;
}

// A key the object has already decoded refuses the read with the verdict a
// repeated field key takes; the first one is remembered for the rest of the
// object.
inline bool TableJsonKeyTrack( TableJsonIn & in, const char * key, int32_t length )
{
    // only a key at or above the object's mark is its own: the same key in an
    // enclosing object stands in the index too and is stepped past
    const uint64_t mask = (uint64_t) in.key_index_size - 1;
    for ( uint64_t slot = TableJsonKeyHash( in, key, length ) & mask; in.key_index[slot] != 0; slot = ( slot + 1 ) & mask )
    {
        const int64_t i = in.key_index[slot] - 1;
        if ( i >= in.key_mark && in.key_length[i] == length && ( length == 0 || memcmp( in.key_bytes + in.key_offset[i], key, (size_t) length ) == 0 ) )
        {
            in.report->refused = true;
            in.report->refuse_reason = malformed;
            return true;
        }
    }
    const int64_t count = in.key_count + 1;
    const int64_t bytes = in.key_bytes_used + (int64_t) length;
    if ( !TableJsonKeysGrow( in, count, bytes ) )
    {
        in.bad = true;
        return false;
    }
    if ( length != 0 ) { memcpy( in.key_bytes + in.key_bytes_used, key, (size_t) length ); }
    in.key_offset[in.key_count] = in.key_bytes_used;
    in.key_length[in.key_count] = length;
    in.key_count = count;
    in.key_bytes_used = bytes;
    TableJsonKeyIndexPlace( in, count - 1 );
    return true;
}

// TableJsonRequireSeen closes ONE object: every field marked required
// (docs/SPEC-TABLES.md §2.3; oracle internal/codegen/gotable/json.go
// tableJsonRequireSeen) must have been named, and one that was not is refused
// as missing_required, in declaration order, exactly as the binary reader
// refuses a record that omitted it. A required field inside an if guard is
// demanded only while its guard holds: with the branch off it is absent and
// no refusal is owed. The seen bitmap is the presence tracker, sized to every
// field the table declares, so no index is past its window.
inline bool TableJsonRequireSeen( TableJsonIn & in, const void * base, const TableTypeInfo * info, const uint64_t * seen )
{
    bool missing = false;
    for ( int32_t i = 0; i < info->num_fields; i++ )
    {
        const TableFieldInfo * f = &info->fields[i];
        if ( !f->required ) { continue; }
        if ( f->guard[0] != 0 && !TableJsonGuardHolds( base, info, f->guard ) ) { continue; }
        if ( ( seen[i >> 6] & ( uint64_t( 1 ) << ( i & 63 ) ) ) != 0 ) { continue; }
        if ( !missing ) { in.report->missing_required_fields[0] = 0; }
        if ( missing && strlen( in.report->missing_required_fields ) + 2 + strlen( f->name ) < sizeof( in.report->missing_required_fields ) )
        {
            TableAppendText( in.report->missing_required_fields, ", " );
        }
        if ( strlen( in.report->missing_required_fields ) + strlen( f->name ) < sizeof( in.report->missing_required_fields ) )
        {
            TableAppendText( in.report->missing_required_fields, f->name );
        }
        missing = true;
    }
    if ( !missing ) { return true; }
    in.report->missing_required++;
    return false;
}

inline void TableJsonSpace( TableJsonIn & in )
{
    while ( in.pos < in.size )
    {
        char c = in.text[in.pos];
        if ( c == ' ' || c == '\t' || c == '\n' || c == '\r' )
        {
            in.pos++;
            continue;
        }
        // COMMENTS ARE ACCEPTED ON READ AND NEVER WRITTEN (docs/SPEC-TABLES.md
        // §16.2): a line comment runs to the end of the line or of the input,
        // a block comment to its closing delimiter, which does not nest, and
        // an UNCLOSED block comment is malformed on the terms an unclosed
        // string is. Both are legal wherever whitespace is; a lone slash is not JSON.
        // THE BYTES INSIDE A COMMENT, LINE OR BLOCK, ARE WELL-FORMED UTF-8 AND
        // HOLD NO NUL (§16.2), held to §16.3's content rule as a string site
        // is: TableUtf8Valid refuses both, and the comment's length does not
        // change the cost beyond reading it once.
        if ( c == '/' && in.pos + 1 < in.size && in.text[in.pos + 1] == '/' )
        {
            const int64_t start = in.pos + 2;
            in.pos = start;
            while ( in.pos < in.size && in.text[in.pos] != '\n' ) { in.pos++; }
            if ( !TableUtf8Valid( (const uint8_t *) in.text + start, (uint64_t) ( in.pos - start ) ) )
            {
                in.bad = true;
                return;
            }
            continue;
        }
        if ( c == '/' && in.pos + 1 < in.size && in.text[in.pos + 1] == '*' )
        {
            const int64_t start = in.pos + 2;
            int64_t at = start;
            while ( at + 1 < in.size && !( in.text[at] == '*' && in.text[at + 1] == '/' ) ) { at++; }
            if ( at + 1 >= in.size )
            {
                in.bad = true;
                in.pos = in.size;
                return;
            }
            if ( !TableUtf8Valid( (const uint8_t *) in.text + start, (uint64_t) ( at - start ) ) )
            {
                in.bad = true;
                return;
            }
            in.pos = at + 2;
            continue;
        }
        if ( c == '/' ) { in.bad = true; }
        return;
    }
}

inline char TableJsonPeek( TableJsonIn & in )
{
    TableJsonSpace( in );
    return in.pos < in.size ? in.text[in.pos] : 0;
}

// the shape of the value sitting at the cursor, without consuming it
inline char TableJsonValueShape( TableJsonIn & in )
{
    char c = TableJsonPeek( in );
    switch ( c )
    {
        case '{': return 'o';
        case '[': return 'a';
        case '"': return 's';
        case 't':
        case 'f': return 'b';
        case 'n': return 'z';
        case 0: return 0;
        default: return 'n';
    }
}

inline bool TableJsonLiteral( TableJsonIn & in, const char * word )
{
    int64_t length = (int64_t) strlen( word );
    if ( in.pos + length > in.size || memcmp( in.text + in.pos, word, (size_t) length ) != 0 )
    {
        in.bad = true;
        return false;
    }
    in.pos += length;
    return true;
}

// one \uXXXX escape body; -1 when the four hex digits are not there
inline int TableJsonHex4( TableJsonIn & in )
{
    if ( in.pos + 4 > in.size ) { return -1; }
    int value = 0;
    for ( int i = 0; i < 4; i++ )
    {
        char c = in.text[in.pos + i];
        int digit;
        if ( c >= '0' && c <= '9' ) { digit = c - '0'; }
        else if ( c >= 'a' && c <= 'f' ) { digit = c - 'a' + 10; }
        else if ( c >= 'A' && c <= 'F' ) { digit = c - 'A' + 10; }
        else
        {
            return -1;
        }
        value = ( value << 4 ) | digit;
    }
    in.pos += 4;
    return value;
}


// One STRING BODY CHARACTER at the cursor, encoded into unit as UTF-8 and
// its length answered: an escape's code point, or a UTF-8 sequence read
// whole, so the escape table, the lone-surrogate rule and the ill-formed
// UTF-8 refusal are stated once. false means the text is not JSON and in.bad says so; a returned
// length of 0 means the closing quote was consumed and the string is done.
inline bool TableJsonScanUnit( TableJsonIn & in, char * unit, int32_t * unit_length_out )
{
    int32_t unit_length = 0;
    *unit_length_out = 0;
    {
        if ( in.pos >= in.size )
        {
            in.bad = true;
            return false;
        }
        char c = in.text[in.pos];
        if ( c == '"' )
        {
            in.pos++;
            return true;
        }
        if ( c == '\\' )
        {
            in.pos++;
            if ( in.pos >= in.size )
            {
                in.bad = true;
                return false;
            }
            char escape = in.text[in.pos++];
            switch ( escape )
            {
                case '"':
                    unit[0] = '"';
                    unit_length = 1;
                    break;
                case '\\':
                    unit[0] = '\\';
                    unit_length = 1;
                    break;
                case '/':
                    unit[0] = '/';
                    unit_length = 1;
                    break;
                case 'b':
                    unit[0] = '\b';
                    unit_length = 1;
                    break;
                case 'f':
                    unit[0] = '\f';
                    unit_length = 1;
                    break;
                case 'n':
                    unit[0] = '\n';
                    unit_length = 1;
                    break;
                case 'r':
                    unit[0] = '\r';
                    unit_length = 1;
                    break;
                case 't':
                    unit[0] = '\t';
                    unit_length = 1;
                    break;
                case 'u':
                {
                    int high = TableJsonHex4( in );
                    if ( high < 0 )
                    {
                        in.bad = true;
                        return false;
                    }
                    uint32_t code = (uint32_t) high;
                    if ( high >= 0xd800 && high <= 0xdbff && in.pos + 2 <= in.size &&
                        in.text[in.pos] == '\\' && in.text[in.pos + 1] == 'u' )
                    {
                        int64_t mark = in.pos;
                        in.pos += 2;
                        int low = TableJsonHex4( in );
                        if ( low >= 0xdc00 && low <= 0xdfff )
                        {
                            code = 0x10000 + ( ( (uint32_t) high - 0xd800 ) << 10 ) + ( (uint32_t) low - 0xdc00 );
                        }
                        else
                        {
                            in.pos = mark; // a lone lead surrogate rides as itself
                        }
                    }
                    // A LONE OR OUT-OF-ORDER SURROGATE ESCAPE REFUSES
                    // (docs/SPEC-TABLES.md §16.3): it has no UTF-8 encoding, and
                    // a replacement character would make two texts one value
                    if ( code >= 0xd800 && code <= 0xdfff )
                    {
                        in.bad = true;
                        return false;
                    }
                    unit_length = TableJsonEncodeUtf8( code, unit );
                    break;
                }
                default: in.bad = true; return false;
            }
        }
        else if ( (unsigned char) c < 0x20 )
        {
            in.bad = true; // a raw control character is not a JSON string body
            return false;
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
            in.pos++;
            unit_length = 1;
            while ( unit_length < want && in.pos < in.size &&
                ( (unsigned char) in.text[in.pos] & 0xc0 ) == 0x80 )
            {
                unit[unit_length++] = in.text[in.pos++];
            }
            // A SEQUENCE THAT IS NOT A CODE POINT REFUSES (docs/SPEC-TABLES.md
            // §16.14 W0): §16.3's rule applies at the point the defect
            // ENTERS rather than at the point it leaves, and a replacement
            // would make two different strings one text. A lone surrogate
            // escape already refuses above, RFC 8259 requires a JSON text to
            // be valid UTF-8, and a kind 12 payload is well-formed UTF-8 (§3),
            // so storage the text form built has to be storage the wire can
            // carry (§5).
            if ( !TableUtf8Valid( (const uint8_t *) unit, unit_length ) )
            {
                in.bad = true;
                return false;
            }
        }
    }
    *unit_length_out = unit_length;
    return true;
}

// Scan one JSON string into a caller buffer. Bytes are appended ONE CODE
// POINT AT A TIME — an escape's encoding, or a UTF-8 sequence read whole —
// so a string longer than the field is refused as length_over_bound without
// cutting through a multi-byte character (§4, §16.2). A NULL destination scans
// past a string without keeping it.
//
// A CALLER THAT TAKES oor_out OWNS THE OVERFLOW. Value paths leave it NULL,
// so a bounded value reports length_over_bound here. A MAP KEY takes it,
// because a key this buffer could not hold whole is never truncated into a
// different key; the enclosing map handles the overflow under its key rule (§2.8).
inline bool TableJsonScanString( TableJsonIn & in, char * out, int32_t capacity, int32_t * length,
    bool * oor_out = NULL, bool text = false )
{
    if ( TableJsonPeek( in ) != '"' )
    {
        in.bad = true;
        return false;
    }
    in.pos++;
    int32_t placed = 0;
    bool oor_flag = false;
    for ( ;; )
    {
        char unit[4];
        int32_t unit_length = 0;
        if ( !TableJsonScanUnit( in, unit, &unit_length ) ) { return false; }
        if ( unit_length == 0 ) { break; }
        if ( text && unit[0] == 0 )
        {
            in.bad = true;
            return false;
        }
        if ( out == NULL )
        {
            placed += unit_length; // measured and not kept: a byte buffer's read sizes its node this way (§2.5)
        }
        else if ( !oor_flag && placed + unit_length <= capacity )
        {
            memcpy( out + placed, unit, (size_t) unit_length );
            placed += unit_length;
        }
        else
        {
            // A CLAMP IS A PREFIX. Once one code point does not fit, the scan
            // stops placing: a later SHORTER code point sliding into the room
            // the long one left would store a string the input never spelled,
            // and one out_of_range count cannot tell the two apart.
            oor_flag = true;
        }
    }
    if ( oor_out != NULL ) { *oor_out = oor_flag; }
    else if ( oor_flag )
    {
        in.report->refused = true;
        in.report->refuse_reason = length_over_bound;
    }
    if ( length != NULL ) { *length = placed; }
    return true;
}

// THE STRING FORM of a wide integer or fixed value (docs/SPEC-TABLES.md
// §16.2): the body is validated as a JSON string first — its escapes and its
// UTF-8 — and its bytes are then handed on as the token the number path reads.
// Escapes are decoded before the number grammar is applied. A body that is
// not well-formed JSON leaves in.bad set, rather than a wrong-value refusal.
inline bool TableJsonScanWideString( TableJsonIn & in, const char ** token, int32_t * length, std::string & decoded_text )
{
    const int64_t mark = in.pos;
    int32_t decoded = 0;
    if ( !TableJsonScanString( in, NULL, 0, &decoded ) ) { return false; }
    const int64_t end = in.pos; // just past the closing quote
    const int64_t start = mark + 1;
    for ( int64_t k = start; k < end - 1; k++ )
    {
        if ( in.text[k] == '\\' )
        {
            decoded_text.resize( (size_t) decoded );
            in.pos = mark;
            if ( !TableJsonScanString( in, decoded ? &decoded_text[0] : NULL, decoded, &decoded ) ) { return false; }
            *token = decoded_text.data();
            *length = decoded;
            return true;
        }
    }
    *token = in.text + start;
    *length = (int32_t) ( end - 1 - start );
    return true;
}

// A NAME MATCHES WHOLE (docs/SPEC-TABLES.md §16.2): a scanned key may hold a
// U+0000 escape, so the bytes after its first zero are still part of the key.
// Compare the key's LENGTH and its bytes; strcmp would stop at a zero byte.
inline bool TableJsonKeyEquals( const char * name, const char * key, int32_t key_length )
{
    return name != NULL && (int32_t) strlen( name ) == key_length && memcmp( name, key, (size_t) key_length ) == 0;
}

// One CHARACTER of a base64 body, after the JSON layer has had its say
// (docs/SPEC-TABLES.md §16.2): a bytes field is a JSON string whose DECODED
// value is base64, so an escape is undone first and the character it names
// is what the alphabet sees. The JSON layer decides FIRST, so a raw byte
// below 0x20, a backslash that begins no escape and a byte at or above 0x80
// that does not begin a well-formed UTF-8 sequence (string_not_utf8, §16.3)
// make the read malformed: false, with in.bad set. A well-formed character
// past ASCII is valid JSON and no base64 symbol, so it comes back as 0x7f,
// which is neither in the alphabet nor '=' (a char-typed marker that every
// compiler holds without a truncating cast). *done is true at the closing quote,
// which is consumed.
inline bool TableJsonBase64Char( TableJsonIn & in, char * c, bool * done )
{
    *done = false;
    *c = 0;
    if ( in.pos >= in.size )
    {
        in.bad = true;
        return false;
    }
    const unsigned char lead = (unsigned char) in.text[in.pos];
    if ( lead >= 0x80 )
    {
        const int64_t remaining = in.size - in.pos;
        int32_t width = 0;
        if ( TableJsonUtf8( in.text + in.pos, (int32_t) ( remaining < 4 ? remaining : 4 ), &width ) < 0 )
        {
            in.bad = true;
            return false;
        }
        in.pos += width;
        *c = '\x7f';
        return true;
    }
    char unit[4];
    int32_t unit_length = 0;
    if ( !TableJsonScanUnit( in, unit, &unit_length ) ) { return false; }
    if ( unit_length == 0 )
    {
        *done = true;
        return true;
    }
    *c = unit_length == 1 ? unit[0] : '\x7f';
    return true;
}

// A base64 body's FIRST pass, the cursor just past its opening quote: the
// JSON layer over every character, then the walk's grammar (§16.2):
// standard-alphabet symbols, then zero, one or two '=', and nothing after; a
// padded body's length is a multiple of four, and a lone final symbol is not
// base64. false means the text is not JSON (in.bad says so); *base64 false
// means a valid string that is not base64, the field's kind_mismatch. The
// cursor ends past the closing quote either way, so the caller reads on.
inline bool TableJsonScanBase64( TableJsonIn & in, int64_t * symbols_out, bool * base64 )
{
    int64_t symbols = 0;
    int64_t pad = 0;
    int32_t last = -1;
    bool shape = true;
    for ( ;; )
    {
        char c = 0;
        bool done = false;
        if ( !TableJsonBase64Char( in, &c, &done ) ) { return false; }
        if ( done ) { break; }
        if ( !shape ) { continue; }
        if ( c == '=' )
        {
            pad++;
            continue;
        }
        if ( pad > 0 )
        {
            shape = false;
            continue;
        }
        const int32_t value = TableJsonBase64Value( (uint8_t) c );
        if ( value < 0 )
        {
            shape = false;
            continue;
        }
        last = value;
        symbols++;
    }
    if ( shape )
    {
        // CANONICAL base64 (docs/SPEC-TABLES.md §16.2, §16.8): the standard
        // alphabet, padded, pad bits zero, and exactly the spelling the writer
        // writes. A body that decodes but is unpadded, or whose final symbol
        // leaves pad bits set, is not that spelling.
        bool canonical = false;
        if ( pad > 0 )
        {
            if ( pad > 2 || ( symbols + pad ) % 4 != 0 || symbols % 4 < 2 ) { shape = false; }
            const int32_t mask = pad == 1 ? 0x03 : 0x0f;
            canonical = last >= 0 && ( last & mask ) == 0;
        }
        else
        {
            canonical = symbols % 4 == 0;
        }
        if ( !canonical ) { shape = false; }
    }
    *symbols_out = symbols;
    *base64 = shape;
    return true;
}

// The SECOND pass over a body the first pass called base64, from mark (just
// past its opening quote): six bits a symbol into out, at most capacity
// bytes placed, the count answered, and *oor_flag set when more were
// spelled. The cursor is restored to where the first pass left it.
inline int64_t TableJsonDecodeBase64( TableJsonIn & in, int64_t mark, uint8_t * out, int64_t capacity, bool * oor_flag )
{
    const int64_t end = in.pos;
    in.pos = mark;
    int64_t placed = 0;
    uint32_t accumulator = 0;
    int32_t held = 0;
    *oor_flag = false;
    for ( ;; )
    {
        char c = 0;
        bool done = false;
        if ( !TableJsonBase64Char( in, &c, &done ) || done || c == '=' ) { break; }
        const int32_t symbol = TableJsonBase64Value( (uint8_t) c );
        accumulator = ( accumulator << 6 ) | (uint32_t) symbol;
        held += 6;
        if ( held >= 8 )
        {
            held -= 8;
            if ( placed < capacity ) { out[placed++] = (uint8_t) ( ( accumulator >> held ) & 0xff ); }
            else
            {
                *oor_flag = true;
            }
        }
    }
    in.pos = end;
    return placed;
}

// the numeric token at the cursor, copied out whole; false = not a number
// Scan one number, to JSON's OWN grammar (RFC 8259 §6) and not to a run of
// number-ish characters:
//
//     number = [ "-" ] int [ frac ] [ exp ]
//     int    = "0" / ( digit1-9 *digit )
//     frac   = "." 1*digit
//     exp    = ( "e" / "E" ) [ "-" / "+" ] 1*digit
//
// Scanning the production is what makes a typo in an authoring file a
// DIAGNOSTIC rather than a value: "1-2" scans as 1 and leaves "-2" where the
// object expects a comma, so the text is malformed — which is what §16.2
// already promises. A permissive scan would hand "1-2" to a digit loop and
// report a clamp, and a config pipeline would never hear about it. Leading
// "+", leading zeros, ".5" and "3." are not JSON either.
inline bool TableJsonWalkNumber( TableJsonIn & in, bool * integral )
{
    TableJsonSpace( in );
    bool whole = true;
    if ( in.pos < in.size && in.text[in.pos] == '-' ) { in.pos++; }
    // int: a lone zero, or a non-zero digit and any digits after it
    if ( in.pos >= in.size ) { return false; }
    if ( in.text[in.pos] == '0' )
    {
        in.pos++;
    }
    else if ( in.text[in.pos] >= '1' && in.text[in.pos] <= '9' )
    {
        while ( in.pos < in.size && in.text[in.pos] >= '0' && in.text[in.pos] <= '9' ) { in.pos++; }
    }
    else
    {
        return false;
    }
    // frac
    if ( in.pos < in.size && in.text[in.pos] == '.' )
    {
        in.pos++;
        if ( in.pos >= in.size || in.text[in.pos] < '0' || in.text[in.pos] > '9' ) { return false; }
        while ( in.pos < in.size && in.text[in.pos] >= '0' && in.text[in.pos] <= '9' ) { in.pos++; }
        whole = false;
    }
    // exp
    if ( in.pos < in.size && ( in.text[in.pos] == 'e' || in.text[in.pos] == 'E' ) )
    {
        in.pos++;
        if ( in.pos < in.size && ( in.text[in.pos] == '-' || in.text[in.pos] == '+' ) ) { in.pos++; }
        if ( in.pos >= in.size || in.text[in.pos] < '0' || in.text[in.pos] > '9' ) { return false; }
        while ( in.pos < in.size && in.text[in.pos] >= '0' && in.text[in.pos] <= '9' ) { in.pos++; }
        whole = false;
    }
    *integral = whole;
    return true;
}

// the same production, with the token kept for conversion. The token is a
// VIEW of the document: its length is bounded by the input, never by a
// conversion buffer (§16.2).
inline bool TableJsonScanNumber( TableJsonIn & in, const char ** token, int32_t * length, bool * integral )
{
    TableJsonSpace( in );
    int64_t start = in.pos;
    if ( !TableJsonWalkNumber( in, integral ) ) { return false; }
    int64_t count = in.pos - start;
    if ( count <= 0 ) { return false; }
    *token = in.text + start;
    *length = (int32_t) count;
    return true;
}

// AN INTEGER FIELD TAKES AN INTEGER TOKEN ONLY (docs/SPEC-TABLES.md §16.2
// Numbers, docs/rulings.json json-integer-token-only): digits with an
// optional minus, no fraction, no exponent, and not -0. A token that rule
// calls malformed was already refused by the walk above; this is the stricter
// spelling test on top of it, and what a wide kind's string holds inside its
// quotes.
inline bool TableJsonIntegerTokenOnly( const char * token, int32_t length )
{
    if ( length <= 0 ) { return false; }
    int32_t i = 0;
    bool negative = false;
    if ( token[0] == '-' )
    {
        negative = true;
        i = 1;
    }
    if ( i >= length ) { return false; }
    if ( token[i] == '0' )
    {
        if ( i + 1 != length ) { return false; } // no leading zeros
        return !negative;                       // -0 is not an integer token
    }
    if ( token[i] < '1' || token[i] > '9' ) { return false; }
    for ( i++; i < length; i++ )
    {
        if ( token[i] < '0' || token[i] > '9' ) { return false; }
    }
    return true;
}

// the token's exact double, through the runtime's own converter run in the
// "C" locale (TableJsonStrtod), so the token's '.' is read as written.
//
// A MANTISSA LONGER THAN THE WORKING BUFFER IS NORMALIZED, not refused: the
// value does not depend on how many bytes spell it (§16.2), so the significant
// digits are kept and the digits dropped (trailing zeros, and a sticky digit
// past the limit) fold into the exponent. What reaches strtod is the same
// value the whole token spells.
inline double TableJsonTokenDouble( const char * token, int32_t length, bool single )
{
    char work[kTableJsonMaxNumber];
    int32_t n = 0;
    if ( length < kTableJsonMaxNumber )
    {
        memcpy( work, token, (size_t) length );
        n = length;
    }
    else
    {
        const int32_t limit = kTableJsonMaxNumber - 32;
        char kept[kTableJsonMaxNumber - 32];
        int32_t kept_len = 0;
        int32_t i = 0;
        bool negative = false;
        if ( i < length && token[i] == '-' )
        {
            negative = true;
            i++;
        }
        int32_t fraction = 0;
        bool after_point = false;
        int32_t digits = 0;
        int32_t trailing = 0;
        bool nonzero = false;
        for ( ; i < length; i++ )
        {
            char c = token[i];
            if ( c == '.' )
            {
                after_point = true;
                continue;
            }
            if ( c == 'e' || c == 'E' ) { break; }
            if ( after_point ) { fraction++; }
            if ( !nonzero )
            {
                if ( c == '0' ) { continue; }
                nonzero = true;
            }
            digits++;
            if ( c == '0' ) { trailing++; }
            else
            {
                trailing = 0;
            }
            if ( kept_len < limit ) { kept[kept_len++] = c; }
        }
        int64_t exponent = 0;
        if ( i < length && ( token[i] == 'e' || token[i] == 'E' ) )
        {
            i++;
            bool exp_negative = false;
            if ( i < length && ( token[i] == '-' || token[i] == '+' ) )
            {
                exp_negative = token[i] == '-';
                i++;
            }
            while ( i < length && token[i] >= '0' && token[i] <= '9' )
            {
                if ( exponent < 1000000 ) { exponent = exponent * 10 + ( token[i] - '0' ); }
                i++;
            }
            if ( exp_negative ) { exponent = -exponent; }
        }
        if ( !nonzero )
        {
            // an all-zero mantissa is a zero of the token's own sign: -0.000... is -0 (§16.2)
            if ( negative ) { work[n++] = '-'; }
            work[n++] = '0';
        }
        else
        {
            const int32_t significant = digits - trailing;
            int64_t scale = exponent - fraction + trailing;
            int32_t sig = significant;
            const bool sticky = significant > limit;
            if ( sticky )
            {
                scale += significant - limit;
                sig = limit;
            }
            if ( negative ) { work[n++] = '-'; }
            for ( int32_t k = 0; k < sig; k++ ) { work[n++] = kept[k]; }
            if ( sticky )
            {
                work[n++] = '1';
                scale--;
            }
            work[n++] = 'e';
            if ( scale < 0 )
            {
                work[n++] = '-';
                scale = -scale;
            }
            char reversed[24];
            int32_t rn = 0;
            if ( scale == 0 ) { reversed[rn++] = '0'; }
            while ( scale > 0 )
            {
                reversed[rn++] = (char) ( '0' + (int32_t) ( scale % 10 ) );
                scale /= 10;
            }
            while ( rn > 0 ) { work[n++] = reversed[--rn]; }
        }
    }
    work[n] = 0;
    if ( single ) { return (double) TableJsonStrtof( work ); }
    return TableJsonStrtod( work );
}

// ---- ONE CHECKED NUMERIC INTERPRETATION (docs/SPEC-TABLES.md §16.2) ----
//
// JSON HAS ONE NUMBER TYPE, so every integer target reads a token the same way
// and the VALUE decides rather than the spelling: 2, 2.0 and 1e3 are the
// integers 2, 2 and 1000. What comes out of a token is a SIGN, a MAGNITUDE and
// a STATUS, and nothing on the way is cast through a type that cannot hold what
// it is handed. A uint64 magnitude past INT64_MAX is a magnitude and never a
// negative, and a double is consulted only for a spelling the digit path cannot
// read exactly.
//
// TWO POLICIES SIT ON TOP OF THE ONE VALUE and neither reinterprets the token:
// an ordinary FIELD clamps to its domain and counts, and a MAP KEY rejects the
// whole entry, because a key is an identity and a out_of_range one is two entries
// merged. That difference is the only difference between them.
//
// THE KEY READS ITS TOKEN EXACTLY AND A FIELD READS IT THROUGH THE DOUBLE, and
// that is the one place the two interpretations part. A key is an IDENTITY, so
// two spellings a 53-bit mantissa cannot tell apart are two keys and the key
// path carries TableJsonInterpretExact below. A field's value is a quantity
// under a clamp, and its interpretation is the one the C, Go and Rust ports
// read the same texts with, so it lives here and reads as they read.
struct TableJsonInteger
{
    uint64_t magnitude; // |value|, exact for every integral token 64 bits hold
    bool negative;
    bool fractional;    // a genuinely fractional VALUE: the wrong shape for an integer
    bool saturated;     // a magnitude past what 64 bits hold, held at that edge
    bool finite;        // false: no integer target holds it at all
};

// THE FIELD'S INTERPRETATION: the token, parsed digit by digit so no width and
// no locale can move it, and through the runtime's converter only where the
// spelling carries a fraction or an exponent
inline TableJsonInteger TableJsonInterpret( const char * token, int32_t length, bool integral )
{
    TableJsonInteger out;
    out.magnitude = 0;
    out.negative = false;
    out.fractional = false;
    out.saturated = false;
    out.finite = true;
    if ( integral )
    {
        int32_t i = 0;
        if ( i < length && token[i] == '-' ) // WalkNumber refuses a leading plus
        {
            out.negative = true;
            i++;
        }
        for ( ; i < length; i++ )
        {
            const uint64_t digit = (uint64_t) ( token[i] - '0' );
            if ( out.magnitude > ( UINT64_MAX - digit ) / 10 )
            {
                out.magnitude = UINT64_MAX;
                out.saturated = true;
                break;
            }
            out.magnitude = out.magnitude * 10 + digit;
        }
        if ( out.magnitude == 0 ) { out.negative = false; } // -0 IS zero
        return out;
    }
    const double d = TableJsonTokenDouble( token, length, false );
    if ( !TableJsonFinite( d ) )
    {
        out.finite = false;
        return out;
    }
    out.negative = d < 0;
    const double whole = out.negative ? -d : d;
    // THE DOMAIN IS ESTABLISHED BEFORE THE CAST: a magnitude past what sixty-four
    // bits hold is answered here, so no value ever reaches a conversion that is
    // undefined for it
    if ( whole >= 18446744073709551616.0 )
    {
        out.magnitude = UINT64_MAX;
        out.saturated = true;
        return out;
    }
    const uint64_t truncated = (uint64_t) whole;
    if ( (double) truncated != whole )
    {
        out.fractional = true;
        return out;
    }
    out.magnitude = truncated;
    if ( out.magnitude == 0 ) { out.negative = false; }
    return out;
}

// THE DECIMAL BAND a token is answered in without arithmetic: 10^20 is above
// UINT64_MAX whatever the digits are, so a point past it saturates and a token
// spelling 1e999999999 costs nothing to refuse.
const int64_t kTableJsonDecimalBand = 20;

// THE MAP KEY'S INTERPRETATION, and no other path's: the token's own digits,
// read where they stand, so no 53-bit mantissa decides the identity of a 64-bit
// key. The int and frac runs are one digit string with the point after "point"
// of them, and the exponent moves the point rather than the digits, which is
// the normalization the wide kinds already use over one 64-bit lane. A zero
// fraction is the integer the token spells at every magnitude the kind holds,
// so 9007199254740993.0 is that key rather than the one a double rounds it to.
// No exact reader has an infinity, so finite is true here always.
inline TableJsonInteger TableJsonInterpretExact( const char * token, int32_t length )
{
    TableJsonInteger out;
    out.magnitude = 0;
    out.negative = false;
    out.fractional = false;
    out.saturated = false;
    out.finite = true;
    int32_t i = 0;
    if ( i < length && token[i] == '-' )
    {
        out.negative = true;
        i++;
    } // WalkNumber refuses a leading plus
    const char * int_digits = token + i;
    int32_t int_len = 0;
    while ( i < length && token[i] >= '0' && token[i] <= '9' )
    {
        int_len++;
        i++;
    }
    const char * frac_digits = token + i;
    int32_t frac_len = 0;
    if ( i < length && token[i] == '.' )
    {
        i++;
        frac_digits = token + i;
        while ( i < length && token[i] >= '0' && token[i] <= '9' )
        {
            frac_len++;
            i++;
        }
    }
    int64_t exp = 0;
    if ( i < length && ( token[i] == 'e' || token[i] == 'E' ) )
    {
        i++;
        bool exp_negative = false;
        if ( i < length && ( token[i] == '-' || token[i] == '+' ) )
        {
            exp_negative = token[i] == '-';
            i++;
        }
        while ( i < length && token[i] >= '0' && token[i] <= '9' )
        {
            if ( exp < 100000 ) { exp = exp * 10 + ( token[i] - '0' ); }
            i++;
        }
        if ( exp_negative ) { exp = -exp; }
    }
    // leading and trailing zeros stripped, so the last digit kept is significant
    int32_t start = 0, end = int_len + frac_len;
    int64_t point = (int64_t) int_len + exp;
    while ( start < end && ( start < int_len ? int_digits[start] : frac_digits[start - int_len] ) == '0' )
    {
        start++;
        point--;
    }
    while ( end > start && ( end - 1 < int_len ? int_digits[end - 1] : frac_digits[end - 1 - int_len] ) == '0' ) { end--; }
    const int64_t digits = end - start;
    if ( digits == 0 )
    {
        out.negative = false;
        return out;
    } // the value is zero, and -0 IS zero
    if ( point < digits )
    {
        out.fractional = true;
        return out;
    } // a significant digit below the point
    if ( point > kTableJsonDecimalBand )
    {
        out.magnitude = UINT64_MAX;
        out.saturated = true;
        return out;
    }
    for ( int32_t k = start; k < end; k++ )
    {
        const uint64_t digit = (uint64_t) ( ( k < int_len ? int_digits[k] : frac_digits[k - int_len] ) - '0' );
        if ( out.magnitude > ( UINT64_MAX - digit ) / 10 )
        {
            out.magnitude = UINT64_MAX;
            out.saturated = true;
            return out;
        }
        out.magnitude = out.magnitude * 10 + digit;
    }
    for ( int64_t k = digits; k < point; k++ ) // the point's own zeros, which no digit spells
    {
        if ( out.magnitude > UINT64_MAX / 10 )
        {
            out.magnitude = UINT64_MAX;
            out.saturated = true;
            return out;
        }
        out.magnitude *= 10;
    }
    return out;
}

// a declared range bound as the same value. A bound is inside the field's own
// domain by construction, so nothing here saturates.
inline TableJsonInteger TableJsonIntegerOf( double bound )
{
    TableJsonInteger out;
    out.magnitude = 0;
    out.negative = bound < 0;
    out.fractional = false;
    out.saturated = false;
    out.finite = true;
    const double whole = out.negative ? -bound : bound;
    out.magnitude = whole >= 18446744073709551616.0 ? UINT64_MAX : (uint64_t) whole;
    if ( out.magnitude == 0 ) { out.negative = false; }
    return out;
}

// THE TARGET DOMAIN, established before the value reaches storage: the bytes of
// storage, signed or not. Answers what the target holds and whether the domain
// MOVED it. An unsigned magnitude above INT64_MAX rides out as its bit pattern,
// which is the storage's own image of it and not a negative number.
inline int64_t TableJsonIntegerInDomain( const TableJsonInteger & number, bool is_signed, int32_t bytes, bool & moved )
{
    moved = false;
    uint64_t magnitude = number.magnitude;
    if ( is_signed )
    {
        const uint64_t high = bytes >= 8 ? (uint64_t) INT64_MAX : ( ( uint64_t( 1 ) << ( bytes * 8 - 1 ) ) - 1 );
        if ( number.negative )
        {
            const uint64_t low = high + 1; // the floor's magnitude
            if ( magnitude > low )
            {
                magnitude = low;
                moved = true;
            }
            return (int64_t) ( ~magnitude + 1 ); // two's complement, INT64_MIN included
        }
        if ( magnitude > high )
        {
            magnitude = high;
            moved = true;
        }
        return (int64_t) magnitude;
    }
    // A NEGATIVE TOKEN IN AN UNSIGNED FIELD CLAMPS TO ZERO, and -0 is zero,
    // which is why the sign is dropped at a zero magnitude above
    if ( number.negative )
    {
        moved = true;
        return 0;
    }
    const uint64_t high = bytes >= 8 ? UINT64_MAX : ( ( uint64_t( 1 ) << ( bytes * 8 ) ) - 1 );
    if ( magnitude > high )
    {
        magnitude = high;
        moved = true;
    }
    return (int64_t) magnitude;
}

// A number token into a wide kind's raw storage (docs/SPEC-TABLES.md §16.2). A
// 128-bit integer takes any token whose VALUE is integral; a fixed field any
// token whose value is EXACTLY representable in its Q I.F — a finer fraction
// is the wrong shape for the field, counted as a kind mismatch and never
// rounded, the rule SPEC.md §4.6 gives a fixed default. A magnitude past 128
// bits saturates and counts as a clamp, as an int64 field saturates at
// INT64_MAX; the declared range clamps after it, on the RAW scale, as it does
// for every bounded scalar.
//
// The token is normalized to its digits with the decimal point after "point"
// of them. An integer part past 40 digits is above 2^128 whatever the digits
// are, and a value below 10^-40 is finer than 2^-127, the finest fraction any
// F can spell — so outside that band the answer is known without the
// arithmetic, and a token spelling 1e999999999 costs nothing to refuse.
inline bool TableJsonReadWide( TableJsonIn & in, const char * token, int32_t length, void * storage, const TableFieldInfo * f )
{
    bool is_signed = TableJsonKindWideSigned( f->kind );
    int frac = f->frac_bits;
    int32_t i = 0;
    bool negative = false;
    if ( i < length && ( token[i] == '-' || token[i] == '+' ) )
    {
        negative = token[i] == '-';
        i++;
    }
    const char * int_digits = token + i;
    int32_t int_len = 0;
    while ( i < length && token[i] >= '0' && token[i] <= '9' )
    {
        int_len++;
        i++;
    }
    const char * frac_digits = token + i;
    int32_t frac_len = 0;
    if ( i < length && token[i] == '.' )
    {
        i++;
        frac_digits = token + i;
        while ( i < length && token[i] >= '0' && token[i] <= '9' )
        {
            frac_len++;
            i++;
        }
    }
    int64_t exp = 0;
    if ( i < length && ( token[i] == 'e' || token[i] == 'E' ) )
    {
        i++;
        bool exp_negative = false;
        if ( i < length && ( token[i] == '-' || token[i] == '+' ) )
        {
            exp_negative = token[i] == '-';
            i++;
        }
        while ( i < length && token[i] >= '0' && token[i] <= '9' )
        {
            if ( exp < 100000 ) { exp = exp * 10 + ( token[i] - '0' ); }
            i++;
        }
        if ( exp_negative ) { exp = -exp; }
    }
    // the digits, with the point after "point" of them; leading and trailing
    // zeros stripped. digit( k ) reads the k-th of the int and frac runs.
    int32_t start = 0, end = int_len + frac_len;
    int64_t point = int_len + exp;
    while ( start < end && ( start < int_len ? int_digits[start] : frac_digits[start - int_len] ) == '0' )
    {
        start++;
        point--;
    }
    while ( end > start && ( end - 1 < int_len ? int_digits[end - 1] : frac_digits[end - 1 - int_len] ) == '0' ) { end--; }

    TableJsonWide raw = { 0, 0 };
    bool saturated = false;
    TableJsonWide signed_max = { ~uint64_t( 0 ), ~uint64_t( 0 ) >> 1 };
    TableJsonWide signed_min = { 0, uint64_t( 1 ) << 63 };
    TableJsonWide unsigned_max = { ~uint64_t( 0 ), ~uint64_t( 0 ) };
    if ( start == end )
    {
        // zero, and -0 IS zero
    }
    else if ( point > 40 )
    {
        saturated = true;
        if ( !negative ) { raw = is_signed ? signed_max : unsigned_max; }
        else if ( is_signed ) { raw = signed_min; }
    }
    else if ( point < -40 )
    {
        in.report->refused = true;
        in.report->refuse_reason = kind_mismatch; // finer than any F can spell
        return true;
    }
    else
    {
        // the fraction FIRST, so an inexact value is the wrong shape whatever
        // its magnitude: its digits, with the zeros a negative point puts in
        // front, doubled F times; each doubling's carry is the next bit, and
        // the value is exact iff nothing is left after the last one
        char fd[kTableJsonMaxNumber + 48];
        int32_t fn = 0;
        for ( int64_t z = point; z < 0; z++ ) { fd[fn++] = 0; }
        // A dyadic fraction at F bits has at most F decimal places. A nonzero
        // digit past that point is inexact, so arbitrary trailing zeros need
        // no buffer space and the input length remains unrestricted.
        const int64_t first = ( point > 0 ? point : 0 ) + start;
        const int64_t last = (int64_t) start + point + frac - 1;
        for ( int64_t k = first; k < end && k <= last; k++ )
        {
            fd[fn++] = (char) ( ( k < int_len ? int_digits[k] : frac_digits[k - int_len] ) - '0' );
        }
        for ( int64_t k = ( last + 1 > first ? last + 1 : first ); k < end; k++ )
        {
            if ( ( k < int_len ? int_digits[k] : frac_digits[k - int_len] ) != '0' )
            {
                in.report->refused = true;
                in.report->refuse_reason = kind_mismatch;
                return true;
            }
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
            fraction = TableJsonWideShl( fraction, 1 );
            fraction.lo |= (uint64_t) carry;
        }
        for ( int32_t k = 0; k < fn; k++ )
        {
            if ( fd[k] != 0 )
            {
                in.report->refused = true;
                in.report->refuse_reason = kind_mismatch;
                return true;
            }
        }
        // then the whole part, saturating past 128 bits
        TableJsonWide whole = { 0, 0 };
        for ( int64_t k = start; k < start + point && !saturated; k++ )
        {
            uint32_t digit = k < end ? (uint32_t) ( ( k < int_len ? int_digits[k] : frac_digits[k - int_len] ) - '0' ) : 0;
            if ( TableJsonWideMulAdd( &whole, 10, digit ) != 0 ) { saturated = true; }
        }
        if ( !saturated && frac > 0 && !TableJsonWideZero( TableJsonWideShr( whole, 128 - frac ) ) ) { saturated = true; }
        if ( !saturated )
        {
            raw = TableJsonWideShl( whole, frac );
            raw.lo |= fraction.lo;
            raw.hi |= fraction.hi;
        }
        if ( is_signed )
        {
            if ( !saturated && !negative && TableJsonWideNegative( raw ) ) { saturated = true; }
            if ( !saturated && negative && TableJsonWideCompare( raw, signed_min, false ) > 0 ) { saturated = true; }
            if ( saturated ) { raw = negative ? signed_min : signed_max; }
            else if ( negative ) { raw = TableJsonWideNeg( raw ); }
        }
        else
        {
            if ( saturated ) { raw = unsigned_max; }
            if ( negative && !TableJsonWideZero( raw ) )
            {
                raw.lo = 0;
                raw.hi = 0;
                saturated = true;
            }
        }
    }
    if ( saturated )
    {
        in.report->refused = true;
        in.report->refuse_reason = out_of_range;
    }
    if ( f->wide != NULL )
    {
        TableJsonWide lo = { f->wide->lo[0], f->wide->lo[1] };
        TableJsonWide hi = { f->wide->hi[0], f->wide->hi[1] };
        if ( TableJsonWideCompare( raw, lo, is_signed ) < 0 )
        {
            raw = lo;
            in.report->refused = true;
            in.report->refuse_reason = out_of_range;
        }
        else if ( TableJsonWideCompare( raw, hi, is_signed ) > 0 )
        {
            raw = hi;
            in.report->refused = true;
            in.report->refuse_reason = out_of_range;
        }
    }
    TableJsonWideStore( storage, f->elem_size, raw );
    return true;
}

inline bool TableJsonSkipValue( TableJsonIn & in, int32_t depth );

inline bool TableJsonSkipContainer( TableJsonIn & in, char close, int32_t depth )
{
    if ( depth > kTableJsonMaxDepth )
    {
        in.bad = true;
        return false;
    }
    in.pos++; // the opening bracket
    TableJsonKeyScope keys( in ); // this object's keys, bounded by the text's own length
    bool first = true;
    uint64_t opened = 0; // the label this object defines, open until it closes
    for ( ;; )
    {
        char c = TableJsonPeek( in );
        if ( c == close )
        {
            in.pos++;
            if ( opened != 0 ) { TableJsonSkippedClose( in, opened ); }
            return true;
        }
        if ( c == 0 )
        {
            in.bad = true;
            return false;
        }
        if ( close == '}' )
        {
            // the key is kept, because a skipped OBJECT may still be a
            // pointer's: an ` + "`&node`" + ` opening it names a node the storage could
            // not hold, and the numbering has to survive the drop (§16.7).
            // Anywhere but first, the prefix is the reserved key out of place
            // — in a pointered unit; a fixed unit skips the value whole.
            char key[kTableJsonMaxKey];
            int32_t key_length = 0;
            if ( !TableJsonScanString( in, key, kTableJsonMaxKey - 1, &key_length, NULL, true ) ) { return false; }
            key[key_length] = 0;
            if ( TableJsonPeek( in ) != ':' )
            {
                in.bad = true;
                return false;
            }
            in.pos++;
            if ( !TableJsonKeyTrack( in, key, key_length ) ) { return false; }
            if ( key[0] == '&' )
            {
                if ( !first )
                {
                    in.report->damaged = true;
                    in.bad = true;
                    return false;
                }
                if ( !TableJsonSkippedAmpersand( in, key, key_length, depth, close, opened ) ) { return false; }
                first = false;
                c = TableJsonPeek( in );
                if ( c == ',' )
                {
                    in.pos++;
                    continue;
                }
                if ( c == close )
                {
                    in.pos++;
                    return true;
                }
                in.bad = true;
                return false;
            }
        }
        first = false;
        if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
        c = TableJsonPeek( in );
        if ( c == ',' )
        {
            in.pos++;
            continue;
        }   // a trailing comma is accepted
        if ( c == close )
        {
            in.pos++;
            if ( opened != 0 ) { TableJsonSkippedClose( in, opened ); }
            return true;
        }
        in.bad = true;
        return false;
    }
}

inline bool TableJsonSkipValue( TableJsonIn & in, int32_t depth )
{
    char c = TableJsonPeek( in );
    switch ( c )
    {
        case '{': return TableJsonSkipContainer( in, '}', depth );
        case '[': return TableJsonSkipContainer( in, ']', depth );
        case '"': return TableJsonScanString( in, NULL, 0, NULL, NULL, true );
        case 't': return TableJsonLiteral( in, "true" );
        case 'f': return TableJsonLiteral( in, "false" );
        case 'n': return TableJsonLiteral( in, "null" );
        case 0: in.bad = true; return false;
        default:
        {
            // consumed, never converted: skipping needs no buffer, and this
            // is the one walk a hostile text drives to the depth cap. It is
            // the SAME production the value path scans, so an unknown key
            // cannot smuggle past a number a named key would refuse.
            bool integral = false;
            if ( !TableJsonWalkNumber( in, &integral ) )
            {
                in.bad = true;
                return false;
            }
            return true;
        }
    }
}

inline bool TableJsonReadTable( TableJsonIn & in, void * base, const TableTypeInfo * info, int32_t depth );
// a UNION ARM that names no declaration reads through the field walk one key
// down (docs/SPEC-TABLES.md §2.6, §16.2), which is defined below
inline bool TableJsonReadField( TableJsonIn & in, void * base, const TableFieldInfo * f, int32_t depth );

// ---- the timestamp's text (docs/SPEC-TABLES.md §2.11, §16.2) ----
//
// ONE strict RFC 3339 §5.6 date-time parser, the rule internal/rfc3339
// implements in Go and internal/rfc3339/rfc3339_test.go pins. It is streamed
// over the JSON string's decoded bytes, so a fraction of any length is
// truncated to nanoseconds without a buffer. Month is 01-12, the day is valid
// for that month and year, the hour is 00-23, the minute 00-59 and the second
// 00-59 (second 60 is a leap second this kind refuses). The offset is Z, z or
// sign HH:MM with both fields in range. Nothing may precede or follow the
// production. An instant outside int64's nanosecond range is refused too,
// which is Time.UnixNano's domain (1678 through 2262).
inline int TableJsonTimestampDigit( char c )
{
    return ( c >= '0' && c <= '9' ) ? (int) ( c - '0' ) : -1;
}

inline bool TableJsonTimestampLeap( int year )
{
    return year % 4 == 0 && ( year % 100 != 0 || year % 400 == 0 );
}

inline int TableJsonTimestampMonthDays( int year, int month )
{
    switch ( month )
    {
        case 1:
        case 3:
        case 5:
        case 7:
        case 8:
        case 10:
        case 12: return 31;
        case 4:
        case 6:
        case 9:
        case 11: return 30;
        case 2: return TableJsonTimestampLeap( year ) ? 29 : 28;
    }
    return 0;
}

// the civil-days algorithm, exact for the four-digit years RFC 3339 allows
inline int64_t TableJsonTimestampDays( int year, int month, int day )
{
    int64_t y = (int64_t) year;
    const int64_t m = (int64_t) month;
    if ( m <= 2 ) { y--; }
    int64_t era = y / 400;
    if ( y < 0 && y % 400 != 0 ) { era--; }
    const int64_t year_of_era = y - era * 400;
    int64_t month_of_year = m + 9;
    if ( m > 2 ) { month_of_year = m - 3; }
    const int64_t day_of_year = ( 153 * month_of_year + 2 ) / 5 + (int64_t) day - 1;
    const int64_t day_of_era = year_of_era * 365 + year_of_era / 4 - year_of_era / 100 + day_of_year;
    return era * 146097 + day_of_era - 719468;
}

inline bool TableJsonTimestampParse( TableJsonIn & in, int64_t * out )
{
    if ( TableJsonPeek( in ) != '"' )
    {
        in.bad = true;
        return false;
    }
    in.pos++;
    int year = 0, month = 0, day = 0, hour = 0, minute = 0, second = 0;
    int index = 0;              // 0..18 over "YYYY-MM-DDTHH:MM:SS"
    int64_t fraction = 0;
    int digits = 0;
    int offset_sign = 0, offset_hour = 0, offset_minute = 0;
    int phase = 0;              // 0 fixed, 1 after seconds, 2 fraction, 4 offset, 10 done
    for ( ;; )
    {
        char unit[4];
        int32_t unit_length = 0;
        if ( !TableJsonScanUnit( in, unit, &unit_length ) ) { return false; }
        if ( unit_length == 0 ) { break; }
        if ( unit_length != 1 ) { return false; } // not ASCII, so not RFC 3339
        const char c = unit[0];
        if ( phase == 0 )
        {
            const int digit = TableJsonTimestampDigit( c );
            if ( index == 4 || index == 7 )
            {
                if ( c != '-' ) { return false; }
            }
            else if ( index == 10 )
            {
                if ( c != 'T' && c != 't' ) { return false; }
            }
            else if ( index == 13 || index == 16 )
            {
                if ( c != ':' ) { return false; }
            }
            else
            {
                if ( digit < 0 ) { return false; }
                if ( index < 4 ) { year = year * 10 + digit; }
                else if ( index < 7 ) { month = month * 10 + digit; }
                else if ( index < 10 ) { day = day * 10 + digit; }
                else if ( index < 13 ) { hour = hour * 10 + digit; }
                else if ( index < 16 ) { minute = minute * 10 + digit; }
                else
                {
                    second = second * 10 + digit;
                }
            }
            index++;
            if ( index == 19 ) { phase = 1; }
            continue;
        }
        if ( phase == 1 )
        {
            if ( c == '.' )
            {
                phase = 2;
                continue;
            }
            if ( c == 'Z' || c == 'z' )
            {
                phase = 10;
                continue;
            }
            if ( c == '+' || c == '-' )
            {
                offset_sign = c == '-' ? -1 : 1;
                phase = 4;
                continue;
            }
            return false;
        }
        if ( phase == 2 )
        {
            const int digit = TableJsonTimestampDigit( c );
            if ( digit >= 0 )
            {
                if ( digits < 9 ) { fraction = fraction * 10 + digit; }
                digits++;
                continue;
            }
            if ( digits == 0 ) { return false; }
            if ( c == 'Z' || c == 'z' )
            {
                phase = 10;
                continue;
            }
            if ( c == '+' || c == '-' )
            {
                offset_sign = c == '-' ? -1 : 1;
                phase = 4;
                continue;
            }
            return false;
        }
        if ( phase == 4 )
        {
            const int digit = TableJsonTimestampDigit( c );
            if ( digit < 0 ) { return false; }
            offset_hour = digit * 10;
            phase = 5;
            continue;
        }
        if ( phase == 5 )
        {
            const int digit = TableJsonTimestampDigit( c );
            if ( digit < 0 ) { return false; }
            offset_hour += digit;
            phase = 6;
            continue;
        }
        if ( phase == 6 )
        {
            if ( c != ':' ) { return false; }
            phase = 7;
            continue;
        }
        if ( phase == 7 )
        {
            const int digit = TableJsonTimestampDigit( c );
            if ( digit < 0 ) { return false; }
            offset_minute = digit * 10;
            phase = 8;
            continue;
        }
        if ( phase == 8 )
        {
            const int digit = TableJsonTimestampDigit( c );
            if ( digit < 0 ) { return false; }
            offset_minute += digit;
            phase = 10;
            continue;
        }
        return false; // anything after the production
    }
    if ( phase != 10 ) { return false; }
    if ( month < 1 || month > 12 ) { return false; }
    if ( day < 1 || day > TableJsonTimestampMonthDays( year, month ) ) { return false; }
    if ( hour > 23 || minute > 59 || second > 59 ) { return false; }
    if ( phase != 10 ) { return false; }
    if ( offset_sign != 0 && ( offset_hour > 23 || offset_minute > 59 ) ) { return false; }
    for ( ; digits < 9; digits++ ) { fraction *= 10; }
    const int64_t offset = offset_sign == 0 ? 0 : (int64_t) offset_sign * ( (int64_t) offset_hour * 3600 + (int64_t) offset_minute * 60 );
    const int64_t seconds = TableJsonTimestampDays( year, month, day ) * 86400 +
        (int64_t) hour * 3600 + (int64_t) minute * 60 + (int64_t) second - offset;
    const int64_t min_second = -9223372037LL;
    const int64_t max_second = 9223372036LL;
    const int64_t min_nanos = 145224192LL;
    const int64_t max_nanos = 854775807LL;
    if ( seconds < min_second || seconds > max_second ) { return false; }
    if ( seconds == min_second && fraction < min_nanos ) { return false; }
    if ( seconds == max_second && fraction > max_nanos ) { return false; }
    // unsigned arithmetic: the validated interval is representable, and the
    // intermediate product is not allowed to overflow a signed int64
    const uint64_t total = (uint64_t) seconds * 1000000000ULL + (uint64_t) fraction;
    *out = (int64_t) total;
    return true;
}

// place one scalar at one storage address
inline bool TableJsonReadScalar( TableJsonIn & in, void * storage, const TableFieldInfo * f, int32_t depth )
{
    if ( f->arms != NULL )
    {
        // a union is an object with ONE key, the arm's name; {} is None, and
        // two keys is a text this walk will not guess at
        const TableUnionInfo * arms = f->arms();
        if ( TableJsonPeek( in ) != '{' )
        {
            in.bad = true;
            return false;
        }
        if ( depth + 1 > kTableJsonMaxDepth )
        {
            // THE READ CAP COUNTS EVERY CONTAINER, placed or skipped (§16.2): the union object is one
            in.bad = true;
            return false;
        }
        in.pos++;
        TableJsonSetRaw( (uint8_t *) storage + arms->tag_offset, arms->tag_size, 0 );
        if ( TableJsonPeek( in ) == '}' )
        {
            in.pos++;
            return true;
        }
        char key[kTableJsonMaxKey];
        int32_t key_length = 0;
        if ( !TableJsonScanString( in, key, kTableJsonMaxKey - 1, &key_length, NULL, true ) ) { return false; }
        key[key_length] = 0;
        if ( TableJsonPeek( in ) != ':' )
        {
            in.bad = true;
            return false;
        }
        in.pos++;
        int64_t tag = 0;
        for ( int64_t t = 1; t <= f->enum_max; t++ )
        {
            if ( TableJsonKeyEquals( f->enum_name( (uint64_t) t ), key, key_length ) )
            {
                tag = t;
                break;
            }
        }
        // DEPTH (§16.2): the union's holder is at depth, the union object at
        // depth+1, and the arm's value at depth+2, where it is read or
        // skipped; a field or pointer arm reads at depth+1, whose own walk
        // adds the level, as a by-value field's does
        if ( tag == 0 )
        {
            in.report->unknown++;
            if ( !TableJsonSkipValue( in, depth + 2 ) ) { return false; }
        }
        else
        {
            void * payload = (uint8_t *) storage + arms->arms[tag].offset;
            const TableFieldInfo * arm = arms->arms[tag].field;
            bool placed = true;
            if ( arm != NULL )
            {
                // THE ARM'S VALUE TAKES THE ARM'S OWN ROW (§16.2). A value of
                // the wrong shape for that row is a KIND MISMATCH: the union
                // reads None, the event is counted, and the enclosing object
                // continues — the rule a FIELD's value lives under, one key
                // down. A pointer arm's null is a null pointer, not a shape
                // error, exactly as a pointer field's is (§16.7).
                char got = TableJsonValueShape( in );
                if ( arm->kind == 17 && !arm->is_array && got == 'z' )
                {
                    if ( !TableJsonLiteral( in, "null" ) ) { return false; }
                    memset( payload, 0, (size_t) arms->arms[tag].size );
                }
                else if ( !TableJsonFieldShapeFits( arm, got ) )
                {
                    in.report->refused = true;
                    in.report->refuse_reason = kind_mismatch;
                    if ( !TableJsonSkipValue( in, depth + 2 ) ) { return false; }
                    placed = false;
                }
                else if ( arm->kind == 17 && !arm->is_array )
                {
                    // A POINTER ARM'S VALUE IS THE POINTEE IN PLACE, or a
                    // node reference to one (§16.7) — the read a pointer
                    // FIELD takes, which is not the scalar walk
                    memset( payload, 0, (size_t) arms->arms[tag].size );
                    if ( !TableJsonReadPointer( in, payload, arm, depth + 1 ) ) { return false; }
                }
                else
                {
                    // SELECTION ZERO-ESTABLISHES THE ARM (SPEC §5): an arm
                    // takes no specified default, so zero is the establish
                    memset( payload, 0, (size_t) arms->arms[tag].size );
                    if ( !TableJsonReadField( in, storage, arm, depth + 1 ) ) { return false; }
                }
            }
            else if ( arms->arms[tag].table != NULL )
            {
                if ( TableJsonValueShape( in ) != 'o' )
                {
                    in.report->refused = true;
                    in.report->refuse_reason = kind_mismatch;
                    if ( !TableJsonSkipValue( in, depth + 2 ) ) { return false; }
                    placed = false;
                }
                else
                {
                    arms->arms[tag].table->reset( payload );
                    if ( !TableJsonReadTable( in, payload, arms->arms[tag].table, depth + 2 ) ) { return false; }
                }
            }
            else
            {
                // A PAYLOAD-FREE ARM'S VALUE IS null (§2.6): the arm name
                // selects it and there is nothing to place
                if ( TableJsonValueShape( in ) != 'z' )
                {
                    in.report->refused = true;
                    in.report->refuse_reason = kind_mismatch;
                    if ( !TableJsonSkipValue( in, depth + 2 ) ) { return false; }
                    placed = false;
                }
                else if ( !TableJsonLiteral( in, "null" ) )
                {
                    return false;
                }
            }
            if ( placed )
            {
                TableJsonSetRaw( (uint8_t *) storage + arms->tag_offset, arms->tag_size, (uint64_t) tag );
            }
        }
        char c = TableJsonPeek( in );
        if ( c == ',' )
        {
            in.pos++;
            c = TableJsonPeek( in );
        }
        if ( c == '}' )
        {
            in.pos++;
            return true;
        }
        in.bad = true; // a second key: a one-of with two arms is not a value
        return false;
    }
    if ( f->kind == 13 )
    {
        f->table->reset( storage );
        return TableJsonReadTable( in, storage, f->table, depth + 1 );
    }
    if ( TableJsonIsEnum( f ) )
    {
        char name[kTableJsonMaxKey];
        int32_t name_length = 0;
        if ( !TableJsonScanString( in, name, kTableJsonMaxKey - 1, &name_length ) ) { return false; }
        name[name_length] = 0;
        for ( int64_t v = 0; v <= f->enum_max; v++ )
        {
            if ( TableJsonKeyEquals( f->enum_name( (uint64_t) v ), name, name_length ) )
            {
                // A DEPRECATED VARIANT READS AS THE FIELD'S DECLARED DEFAULT,
                // and an element's as None (docs/SPEC-TABLES.md §2.15); it is
                // never counted unknown
                const bool retired = f->enum_deprecated != NULL && f->enum_deprecated( (uint64_t) v );
                TableJsonSetRaw( storage, f->elem_size, retired ? f->enum_default : (uint64_t) v );
                return true;
            }
        }
        // a name this build cannot name reads as None and counts as unknown,
        // exactly as an unknown variant id does on the wire (§4)
        TableJsonSetRaw( storage, f->elem_size, 0 );
        in.report->unknown++;
        return true;
    }
    if ( TableJsonIsFlags( f ) )
    {
        if ( TableJsonPeek( in ) != '[' )
        {
            in.bad = true;
            return false;
        }
        in.pos++;
        uint64_t bits = 0;
        for ( ;; )
        {
            char c = TableJsonPeek( in );
            if ( c == ']' )
            {
                in.pos++;
                break;
            }
            if ( c == 0 )
            {
                in.bad = true;
                return false;
            }
            if ( c != '"' )
            {
                in.report->refused = true;
                in.report->refuse_reason = kind_mismatch;
                if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
            }
            else
            {
                char name[kTableJsonMaxKey];
                int32_t name_length = 0;
                if ( !TableJsonScanString( in, name, kTableJsonMaxKey - 1, &name_length ) ) { return false; }
                name[name_length] = 0;
                bool found = false;
                for ( int64_t bit = 0; bit <= f->enum_max; bit++ )
                {
                    if ( TableJsonKeyEquals( f->enum_name( (uint64_t) bit ), name, name_length ) )
                    {
                        // A FLAGS NAME TWICE IN ONE ARRAY IS DAMAGE (§16.2): a
                        // repeated name is a repeated key, and refuses malformed
                        if ( ( bits & ( uint64_t( 1 ) << bit ) ) != 0 )
                        {
                            in.report->refused = true;
                            in.report->refuse_reason = malformed;
                        }
                        bits |= uint64_t( 1 ) << bit;
                        found = true;
                        break;
                    }
                }
                if ( !found ) { in.report->unknown++; }
            }
            c = TableJsonPeek( in );
            if ( c == ',' )
            {
                in.pos++;
                continue;
            }
            if ( c == ']' )
            {
                in.pos++;
                break;
            }
            in.bad = true;
            return false;
        }
        TableJsonSetRaw( storage, f->elem_size, bits );
        return true;
    }
    if ( f->kind == 1 )
    {
        char c = TableJsonPeek( in );
        if ( c == 't' )
        {
            if ( !TableJsonLiteral( in, "true" ) ) { return false; }
            TableJsonSetRaw( storage, f->elem_size, 1 );
            return true;
        }
        if ( !TableJsonLiteral( in, "false" ) ) { return false; }
        TableJsonSetRaw( storage, f->elem_size, 0 );
        return true;
    }
    if ( f->kind == 36 )
    {
        // a timestamp is not number storage (docs/SPEC-TABLES.md §2.11, §16.2):
        // its text is exactly RFC 3339 §5.6's date-time, and anything else is
        // refused by name (timestamp_not_rfc3339) — the whole text is refused,
        // so the read is malformed and no value lands.
        int64_t nanos = 0;
        if ( !TableJsonTimestampParse( in, &nanos ) )
        {
            in.bad = true;
            return false;
        }
        TableJsonSetRaw( storage, f->elem_size, (uint64_t) nanos );
        return true;
    }
    const char * token = NULL;
    int32_t length = 0;
    bool integral = false;
    std::string decoded_number;
    if ( TableJsonKindWideText( f ) )
    {
        // Wide numeric fields take only the writer's string form (§16.2).
        if ( TableJsonPeek( in ) != '"' )
        {
            in.report->refused = true;
            in.report->refuse_reason = kind_mismatch;
            return TableJsonSkipValue( in, depth + 1 );
        }
        if ( !TableJsonScanWideString( in, &token, &length, decoded_number ) )
        {
            if ( in.bad ) { return false; }
            in.report->refused = true;
            in.report->refuse_reason = kind_mismatch;
            return true;
        }
    }
    else if ( !TableJsonScanNumber( in, &token, &length, &integral ) )
    {
        in.bad = true;
        return false;
    }
    if ( TableJsonKindWideText( f ) && !TableJsonKindInteger( f->kind ) )
    {
        TableJsonIn number = {};
        number.text = token;
        number.size = length;
        bool whole = false;
        if ( length == 0 || token[0] == ' ' || token[0] == '\t' || token[0] == '\n' || token[0] == '\r' ||
            !TableJsonWalkNumber( number, &whole ) || number.pos != length )
        {
            in.report->refused = true;
            in.report->refuse_reason = kind_mismatch;
            return true;
        }
    }
    if ( TableJsonKindInteger( f->kind ) && !TableJsonIntegerTokenOnly( token, length ) )
    {
        // EVERY INTEGER FIELD TAKES AN INTEGER TOKEN ONLY, of every width: no
        // fraction, no exponent, no -0 (docs/SPEC-TABLES.md §16.2 Numbers).
        in.report->refused = true;
        in.report->refuse_reason = kind_mismatch;
        return true;
    }
    if ( TableJsonKindWide( f->kind ) )
    {
        return TableJsonReadWide( in, token, length, storage, f );
    }
    if ( f->kind == 10 || f->kind == 11 )
    {
        bool single = f->kind == 10;
        double value = TableJsonTokenDouble( token, length, single );
        // A magnitude the field's format cannot hold is the WRONG SHAPE for
        // the kind, and it never reaches storage: 1e400 is not a float64 and
        // 1e300 is not a float32. Storing the infinity the conversion
        // produced would leave an instance this walk called CLEAN that
        // ToJsonMeasure then refuses forever (a non-finite float has no JSON
        // spelling), and §16.1's one invariant is that a text which reads
        // clean writes back.
        if ( !TableJsonFinite( value ) )
        {
            in.report->refused = true;
            in.report->refuse_reason = kind_mismatch;
            return true;
        }
        if ( f->has_range )
        {
            // A float32 FIELD'S RANGE IS A float32 RANGE (docs/SPEC.md §4.3, as
            // every binary read of this leg holds it): the value is already a
            // float32 and the bounds are taken at float32 too, so the text
            // "0.1" this leg's own writer emits for 0.1f reads back against a
            // max of 0.1 rather than refusing against the unrounded double
            const double range_min = single ? (double) (float) f->range_min : f->range_min;
            const double range_max = single ? (double) (float) f->range_max : f->range_max;
            if ( value < range_min )
            {
                value = range_min;
                in.report->refused = true;
                in.report->refuse_reason = out_of_range;
            }
            else if ( value > range_max )
            {
                value = range_max;
                in.report->refused = true;
                in.report->refuse_reason = out_of_range;
            }
            // A COMPRESSED FLOAT'S -0 IS +0 (docs/SPEC-TABLES.md §3.3; ruling
            // fixed-compressed-negzero): neither below nor above zero is zero
            if ( !( value < 0.0 ) && !( value > 0.0 ) ) { value = 0.0; }
        }
        if ( single )
        {
            float narrow = (float) value;
            if ( !TableJsonFinite( (double) narrow ) )
            {
                in.report->refused = true;
                in.report->refuse_reason = kind_mismatch;
                return true;
            }
            memcpy( storage, &narrow, sizeof( narrow ) );
        }
        else
        {
            memcpy( storage, &value, sizeof( value ) );
        }
        return true;
    }
    // AN ORDINARY FIELD'S POLICY over the one interpreted value: it CLAMPS to
    // its domain and counts. The token is an INTEGER TOKEN by the check above,
    // so the digit path reads it exactly and nothing here passes through a
    // double (docs/SPEC-TABLES.md §16.2 Numbers).
    const bool is_signed = f->kind >= 2 && f->kind <= 5;
    const TableJsonInteger number = TableJsonInterpret( token, length, true );
    if ( !number.finite || number.fractional )
    {
        in.report->refused = true;
        in.report->refuse_reason = kind_mismatch;
        return true;
    }
    if ( number.saturated )
    {
        in.report->refused = true;
        in.report->refuse_reason = out_of_range;
    } // past what sixty-four bits hold
    // THE DECLARED RANGE FIRST, THEN THE STORAGE WIDTH, the wire's order (§4),
    // so a text and a wire loaded from the same data land the same instance.
    // AN INTEGER RANGE CLAMPS AGAINST ITS EXACT COLUMNS (docs/SPEC-TABLES.md
    // §8.1), never through a double: the same rule and the same expected
    // values internal/codegen/gotable/exactrange_test.go
    // TestGoExactIntegerRangeBounds pins for Go, where a bound past 2^53 is
    // the exact integer the schema declared. The comparison is on the value's
    // OWN scale, correctly signed past INT64_MAX, where the storage's bit
    // pattern is not a number to compare.
    TableJsonInteger bounded = number;
    if ( f->has_range )
    {
        bool below = false;
        bool above = false;
        if ( is_signed )
        {
            const uint64_t lo_magnitude = f->range_int_min < 0
                ? (uint64_t) ( -( f->range_int_min + 1 ) ) + 1
                : (uint64_t) f->range_int_min;
            const uint64_t hi_magnitude = f->range_int_max < 0
                ? (uint64_t) ( -( f->range_int_max + 1 ) ) + 1
                : (uint64_t) f->range_int_max;
            if ( number.negative )
            {
                below = f->range_int_min >= 0 || number.magnitude > lo_magnitude;
                above = f->range_int_max < 0 && number.magnitude < hi_magnitude;
            }
            else
            {
                below = f->range_int_min > 0 && number.magnitude < (uint64_t) f->range_int_min;
                above = f->range_int_max < 0 || number.magnitude > hi_magnitude;
            }
            if ( below )
            {
                bounded.magnitude = lo_magnitude;
                bounded.negative = f->range_int_min < 0;
                in.report->refused = true;
                in.report->refuse_reason = out_of_range;
            }
            else if ( above )
            {
                bounded.magnitude = hi_magnitude;
                bounded.negative = f->range_int_max < 0;
                in.report->refused = true;
                in.report->refuse_reason = out_of_range;
            }
        }
        else
        {
            below = number.negative || ( !number.negative && number.magnitude < f->range_uint_min );
            above = !number.negative && !below && number.magnitude > f->range_uint_max;
            if ( below )
            {
                bounded.magnitude = f->range_uint_min;
                bounded.negative = false;
                in.report->refused = true;
                in.report->refuse_reason = out_of_range;
            }
            else if ( above )
            {
                bounded.magnitude = f->range_uint_max;
                bounded.negative = false;
                in.report->refused = true;
                in.report->refuse_reason = out_of_range;
            }
        }
    }
    bool moved = false;
    const int64_t value = TableJsonIntegerInDomain( bounded, is_signed, (int32_t) f->elem_size, moved );
    if ( moved )
    {
        in.report->refused = true;
        in.report->refuse_reason = out_of_range;
    }
    TableJsonSetRaw( storage, f->elem_size, (uint64_t) value );
    return true;
}

inline bool schema_table_json_read_text_element_( TableJsonIn & in, uint8_t * element, const TableFieldInfo * f, int32_t depth, int32_t & out_bytes )
{
    out_bytes = 0;
    const TableFieldInfo * value = &f->table->fields[0];
    const char got = TableJsonValueShape( in );
    if ( f->text_list == 2 && got == 'z' )
    {
        return TableJsonLiteral( in, "null" );
    }
    if ( got != 's' )
    {
        in.report->refused = true;
        in.report->refuse_reason = kind_mismatch;
        return TableJsonSkipValue( in, depth + 1 );
    }
    uint8_t * val_storage = element + value->offset;
    if ( value->unbounded )
    {
        if ( !schema_table_json_read_unbounded_text_( in, val_storage, &out_bytes ) ) { return false; }
    }
    else
    {
        int32_t length = 0;
        if ( !TableJsonScanString( in, (char *) val_storage, (int32_t) value->array_bound, &length, NULL, true ) ) { return false; }
        val_storage[length] = 0;
        TableJsonSetCount( element, value, length );
        out_bytes = length;
    }
    if ( f->text_list == 2 )
    {
        TableJsonSetRaw( element + value->present_offset, 1, 1 );
    }
    return true;
}

inline bool TableJsonReadField( TableJsonIn & in, void * base, const TableFieldInfo * f, int32_t depth )
{
    uint8_t * storage = (uint8_t *) base + f->offset;
    if ( TableJsonIsMap( f ) )
    {
        return TableJsonReadMap( in, (void *) storage, f, depth );
    }
    if ( TableJsonIsList( f ) )
    {
        return TableJsonReadList( in, (void *) storage, f, depth );
    }
    if ( f->text_list != 0 )
    {
        if ( TableJsonPeek( in ) != '[' )
        {
            in.bad = true;
            return false;
        }
        in.pos++;
        for ( int32_t i = 0; i < f->array_bound; i++ )
        {
            f->table->reset( storage + (int64_t) i * f->elem_size );
        }
        TableJsonSetCount( base, f, 0 );
        int32_t placed = 0;
        int64_t spent = 0;
        bool total_oor_flag = false;
        int32_t seen = 0; // the elements spelled once the total is reached
        for ( ;; )
        {
            char c = TableJsonPeek( in );
            if ( c == ']' )
            {
                in.pos++;
                break;
            }
            if ( c == 0 )
            {
                in.bad = true;
                return false;
            }
            if ( total_oor_flag || placed >= f->array_bound )
            {
                // an element past [..N] counts, the total having dropped it
                // or not, as the wire counts its count clamp (§2.13)
                if ( !total_oor_flag || ++seen > f->array_bound )
                {
                    in.report->refused = true;
                    in.report->refuse_reason = out_of_range;
                }
                if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
            }
            else
            {
                uint8_t * element = storage + (int64_t) placed * f->elem_size;
                int32_t elem_bytes = 0;
                if ( !schema_table_json_read_text_element_( in, element, f, depth, elem_bytes ) ) { return false; }
                if ( f->text_total > 0 && spent + (int64_t) elem_bytes > f->text_total )
                {
                    in.report->refused = true;
                    in.report->refuse_reason = out_of_range;
                    f->table->reset( element );
                    total_oor_flag = true;
                    seen = placed + 1;
                }
                else
                {
                    spent += (int64_t) elem_bytes;
                    placed++;
                }
            }
            c = TableJsonPeek( in );
            if ( c == ',' )
            {
                in.pos++;
                continue;
            }
            if ( c == ']' )
            {
                in.pos++;
                break;
            }
            in.bad = true;
            return false;
        }
        // A COUNT BELOW ITS DECLARED MIN IS REFUSED (docs/SPEC.md §5.1 row 3),
        // in the text form as on the wire
        if ( f->array_min > 0 && placed < f->array_min )
        {
            in.report->refused = true;
            in.report->refuse_reason = out_of_range;
        }
        TableJsonSetCount( base, f, placed );
        return true;
    }

    if ( f->kind == 12 )
    {
        if ( f->unbounded )
        {
            return schema_table_json_read_unbounded_text_( in, storage, NULL );
        }
        int32_t length = 0;
        if ( !TableJsonScanString( in, (char *) storage, f->array_bound, &length, NULL, true ) ) { return false; }
        storage[length] = 0;
        TableJsonSetCount( base, f, length );
        return true;
    }
    if ( TableJsonIsBytes( f ) )
    {
        // Validate the whole body, JSON layer first, before touching storage,
        // so a body that is not base64 leaves the declared default.
        if ( TableJsonPeek( in ) != '"' )
        {
            in.bad = true;
            return false;
        }
        in.pos++;
        const int64_t mark = in.pos;
        int64_t symbols = 0;
        bool base64 = false;
        if ( !TableJsonScanBase64( in, &symbols, &base64 ) ) { return false; }
        if ( !base64 )
        {
            // a body that is not base64 is the wrong shape for the kind: the
            // field keeps its default and the event is counted
            in.report->refused = true;
            in.report->refuse_reason = kind_mismatch;
            return true;
        }
        memset( storage, 0, (size_t) f->array_bound );
        bool oor_flag = false;
        const int64_t placed = TableJsonDecodeBase64( in, mark, storage, (int64_t) f->array_bound, &oor_flag );
        if ( oor_flag )
        {
            in.report->refused = true;
            in.report->refuse_reason = out_of_range;
        }
        TableJsonSetCount( base, f, (int32_t) placed );
        return true;
    }
    if ( TableJsonIsKeyed( f ) )
    {
        if ( TableJsonPeek( in ) != '{' )
        {
            in.bad = true;
            return false;
        }
        in.pos++;
        // every slot back to its declared defaults first, so a key the text
        // omits keeps them and a repeated field key cannot leave an earlier
        // occurrence's slots standing
        for ( int32_t i = 0; i < f->array_bound; i++ )
        {
            void * slot = storage + (int64_t) i * f->elem_size;
            if ( f->kind == 13 ) { f->table->reset( slot ); }
            else
            {
                memset( slot, 0, (size_t) f->elem_size );
            }
        }
        // A variant name is a key: repeating it refuses the whole read as
        // malformed (§16.2). Track resolved slots in an allocation-free bitmask
        // sized to every slot the array declares; the object's key set beside
        // it also catches repeats with no slot, at any spelling and any length
        // the text spells (§16.12).
        uint64_t seen[kTableJsonSlotSeenWords] = {};
        TableJsonKeyScope keys( in );
        for ( ;; )
        {
            char c = TableJsonPeek( in );
            if ( c == '}' )
            {
                in.pos++;
                break;
            }
            if ( c == 0 )
            {
                in.bad = true;
                return false;
            }
            char key[kTableJsonMaxKey];
            int32_t key_length = 0;
            if ( !TableJsonScanString( in, key, kTableJsonMaxKey - 1, &key_length, NULL, true ) ) { return false; }
            key[key_length] = 0;
            if ( TableJsonPeek( in ) != ':' )
            {
                in.bad = true;
                return false;
            }
            in.pos++;
            if ( !TableJsonKeyTrack( in, key, key_length ) ) { return false; }
            int64_t slot = -1;
            for ( int64_t v = 0; v < f->array_bound; v++ )
            {
                // nothing is stored for None, so "None" finds no slot and is
                // an unknown key like any other name this reader cannot place
                if ( !TableJsonKeyedSlotValid( f, v ) ) { continue; }
                if ( TableJsonKeyEquals( f->key_name( TableJsonKeyedSlotKey( v ) ), key, key_length ) )
                {
                    slot = v;
                    break;
                }
            }
            if ( slot >= 0 )
            {
                uint64_t bit = uint64_t( 1 ) << ( slot & 63 );
                if ( ( seen[slot >> 6] & bit ) != 0 )
                {
                    in.report->refused = true;
                    in.report->refuse_reason = malformed;
                }
                seen[slot >> 6] |= bit;
            }
            if ( slot < 0 )
            {
                in.report->unknown++;
                if ( !TableJsonSkipValue( in, depth + 2 ) ) { return false; }
            }
            else if ( !TableJsonElementShapeFits( f, TableJsonValueShape( in ) ) )
            {
                in.report->refused = true;
                in.report->refuse_reason = kind_mismatch;
                if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
            }
            else if ( !TableJsonReadScalar( in, storage + slot * f->elem_size, f, depth + 1 ) )
            {
                return false;
            }
            c = TableJsonPeek( in );
            if ( c == ',' )
            {
                in.pos++;
                continue;
            } // a trailing comma is accepted
            if ( c == '}' )
            {
                in.pos++;
                break;
            }
            in.bad = true;
            return false;
        }
        return true;
    }
    if ( f->is_array )
    {
        // the array is a container one level below the table holding it, counted toward
        // the cap whether or not it holds an element (FL-12)
        if ( depth + 1 > kTableJsonMaxDepth )
        {
            in.bad = true;
            return false;
        }
        if ( TableJsonPeek( in ) != '[' )
        {
            in.bad = true;
            return false;
        }
        in.pos++;
        // LAST WINS has to be true of a repeated ARRAY key too, and it is
        // wire-visible: a fixed array writes every slot, so a second, shorter
        // occurrence overlaying a prefix would leave the first occurrence's
        // tail standing. The field goes back to its declared defaults before
        // this occurrence's elements are placed — the re-establishment a nested
        // table and a union arm already get. A table element's defaults are
        // its own (the reset hook); every other element kind's storage
        // default is zero, which is what the generated array declares.
        if ( f->kind == 13 )
        {
            for ( int32_t i = 0; i < f->array_bound; i++ )
            {
                f->table->reset( storage + (int64_t) i * f->elem_size );
            }
        }
        else
        {
            memset( storage, 0, (size_t) f->array_bound * (size_t) f->elem_size );
        }
        TableJsonSetCount( base, f, 0 );
        int32_t placed = 0;
        for ( ;; )
        {
            char c = TableJsonPeek( in );
            if ( c == ']' )
            {
                in.pos++;
                break;
            }
            if ( c == 0 )
            {
                in.bad = true;
                return false;
            }
            if ( placed >= f->array_bound )
            {
                // more elements than the reader's bound: the bounded prefix
                // is kept and the excess counts, the wire's rule (§4)
                in.report->refused = true;
                in.report->refuse_reason = out_of_range;
                if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
            }
            else if ( f->kind == 17 )
            {
                // an element of an ARRAY OF POINTERS (§2.1): null is a null slot, an
                // object is the pointee in place or an ` + "`&node`" + ` reference (§16.7)
                char got = TableJsonValueShape( in );
                if ( got == 'z' )
                {
                    if ( !TableJsonLiteral( in, "null" ) ) { return false; }
                    TableJsonSetRaw( storage + (int64_t) placed * f->elem_size, f->elem_size, 0 );
                }
                else if ( got != 'o' )
                {
                    in.report->refused = true;
                    in.report->refuse_reason = kind_mismatch;
                    if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
                }
                else if ( !TableJsonReadPointer( in, storage + (int64_t) placed * f->elem_size, f, depth + 1 ) ) { return false; }
                placed++;
            }
            else if ( !TableJsonElementShapeFits( f, TableJsonValueShape( in ) ) )
            {
                in.report->refused = true;
                in.report->refuse_reason = kind_mismatch;
                if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
                placed++;
            }
            else
            {
                if ( !TableJsonReadScalar( in, storage + (int64_t) placed * f->elem_size, f, depth + 1 ) ) { return false; }
                placed++;
            }
            c = TableJsonPeek( in );
            if ( c == ',' )
            {
                in.pos++;
                continue;
            }
            if ( c == ']' )
            {
                in.pos++;
                break;
            }
            in.bad = true;
            return false;
        }
        // A COUNT BELOW ITS DECLARED MIN IS REFUSED (docs/SPEC.md §5.1 row 3),
        // in the text form as on the wire
        if ( f->array_min > 0 && placed < f->array_min )
        {
            in.report->refused = true;
            in.report->refuse_reason = out_of_range;
        }
        // a fixed array's tail keeps the defaults the prefill left there,
        // exactly as a short wire count does
        TableJsonSetCount( base, f, placed );
        // A COUNT BELOW THE DECLARED MIN IS REFUSED (docs/SPEC.md §5.1,
        // docs/SPEC-TABLES.md §16.2), the wire's rule for the same count
        if ( placed < f->array_min )
        {
            in.report->refused = true;
            in.report->refuse_reason = out_of_range;
        }
        return true;
    }
    return TableJsonReadScalar( in, storage, f, depth );
}

inline bool TableJsonReadTableKeys( TableJsonIn & in, void * base, const TableTypeInfo * info, int32_t depth, const char * first_key, int32_t first_key_length );

// ONE table object: keys are field keys, unknown ones are skipped and
// counted, and a repeated key refuses the whole read as malformed. The
// instance is already at its declared defaults when this is entered, so a key
// the text never mentions keeps the default an absent field takes on the wire
// (§4).
inline bool TableJsonReadTable( TableJsonIn & in, void * base, const TableTypeInfo * info, int32_t depth )
{
    if ( depth > kTableJsonMaxDepth )
    {
        in.bad = true;
        return false;
    }
    // json = "array" (§16.10): the text MUST be the one field's array; an
    // object in its place is a malformed text, the Go oracle's
    // json_root_not_array refusal (gotable/stringarrays_test.go).
    if ( info->json_array && info->num_fields == 1 )
    {
        if ( TableJsonPeek( in ) != '[' )
        {
            in.bad = true;
            return false;
        }
        return TableJsonReadField( in, base, &info->fields[0], depth );
    }
    if ( TableJsonPeek( in ) != '{' )
    {
        in.bad = true;
        return false;
    }
    in.pos++;
    return TableJsonReadTableKeys( in, base, info, depth, NULL, 0 );
}

// The keys of an object whose brace is already consumed. A pointer's object
// opens the same way a table's does, but its FIRST key may be ` + "`&node`" + ` (§16.7)
// and the adapter that reads it has to scan the key to know — so it hands the
// key it scanned in as ` + "`first_key`" + `, with the colon consumed, and this places
// it before scanning the rest.
inline bool TableJsonReadTableKeys( TableJsonIn & in, void * base, const TableTypeInfo * info, int32_t depth, const char * first_key, int32_t first_key_length )
{
    // the presence bitmap answers required fields; the key set answers repeats,
    // including a key that names no field
    uint64_t seen[kTableJsonFieldSeenWords] = {};
    TableJsonKeyScope keys( in );
    for ( ;; )
    {
        char key[kTableJsonMaxKey];
        int32_t key_length = 0;
        char c = 0;
        if ( first_key != NULL )
        {
            key_length = first_key_length;
            memcpy( key, first_key, (size_t) key_length + 1 ); // scanned into a buffer this size by the caller
            first_key = NULL;
        }
        else
        {
            c = TableJsonPeek( in );
            if ( c == '}' )
            {
                in.pos++;
                return TableJsonRequireSeen( in, base, info, seen );
            }
            if ( c == 0 )
            {
                in.bad = true;
                return false;
            }
            if ( !TableJsonScanString( in, key, kTableJsonMaxKey - 1, &key_length, NULL, true ) ) { return false; }
            key[key_length] = 0;
            if ( TableJsonPeek( in ) != ':' )
            {
                in.bad = true;
                return false;
            }
            in.pos++;
        }
        if ( !TableJsonKeyTrack( in, key, key_length ) ) { return false; }
        int32_t index = -1;
        for ( int32_t i = 0; i < info->num_fields; i++ )
        {
            if ( TableJsonKeyEquals( info->fields[i].json, key, key_length ) )
            {
                index = i;
                break;
            }
        }
        if ( key[0] == '&' )
        {
            // THE AMPERSAND PREFIX IS RESERVED TO THE FORM (docs/SPEC-TABLES.md
            // §16.7). No declaration may take a key beginning with it, so this
            // is never a field this build lacks — it is the sharing construct
            // somewhere it cannot stand: ` + "`&node`" + ` is the FIRST key of a pointer's
            // object and nothing else, and the adapter that reads a pointer
            // has consumed it before these keys are read. MALFORMED, refused
            // and counted; never counted as unknown, never skipped.
            in.report->damaged = true;
            in.bad = true;
            return false;
        }
        if ( index < 0 )
        {
            in.report->unknown++;
            if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
        }
        else
        {
            const TableFieldInfo * f = &info->fields[index];
            uint64_t bit = uint64_t( 1 ) << ( index & 63 );
            if ( ( seen[index >> 6] & bit ) != 0 )
            {
                in.report->refused = true;
                in.report->refuse_reason = malformed;
            }
            seen[index >> 6] |= bit;
            // PRESENCE OF THE KEY IS THE PRESENCE (§16.2): reaching this line
            // is the key being present, so an optional is set present
            // whatever its value — with one exception the page names: a JSON
            // null, which reads as ABSENT rather than as a value.
            char got = TableJsonValueShape( in );
            if ( f->kind == 17 && !f->is_array )
            {
                // a pointer: null is a null pointer, an object is the pointee
                // in place or an ` + "`&node`" + ` reference to one (§16.7), a string is
                // a BYTE BUFFER's bytes (§2.5), and anything else is the wrong
                // shape for the kind
                if ( got == 'z' )
                {
                    if ( !TableJsonLiteral( in, "null" ) ) { return false; }
                    TableJsonSetRaw( (uint8_t *) base + f->offset, f->elem_size, 0 );
                }
                else if ( !TableJsonFieldShapeFits( f, got ) )
                {
                    in.report->refused = true;
                    in.report->refuse_reason = kind_mismatch;
                    if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
                }
                else if ( !TableJsonReadPointer( in, (uint8_t *) base + f->offset, f, depth ) )
                {
                    return false;
                }
            }
            else if ( f->optional && got == 'z' )
            {
                if ( !TableJsonLiteral( in, "null" ) ) { return false; }
                // absent, and back at its defaults: a repeated key whose last
                // occurrence is null must not leave an earlier value standing.
                // A MAP'S DEFAULT IS ITS EMPTY SIXTEEN-BYTE SLOT, never the
                // ENTRY table its descriptor's table names (docs/SPEC-TABLES.md
                // §2.8, §16.2): the entry reset would read the slot as an entry.
                // The oracle is internal/codegen/gotable/mappresence_test.go.
                if ( TableJsonIsMap( f ) ) { memset( (uint8_t *) base + f->offset, 0, 16 ); }
                else if ( f->table != NULL ) { f->table->reset( (uint8_t *) base + f->offset ); }
                else
                {
                    memset( (uint8_t *) base + f->offset, 0, (size_t) f->elem_size );
                }
                TableJsonSetRaw( (uint8_t *) base + f->present_offset, 1, 0 );
            }
            else
            {
                if ( !TableJsonFieldShapeFits( f, got ) )
                {
                    // the wrong JSON type for the kind: skipped, never coerced
                    in.report->refused = true;
                    in.report->refuse_reason = kind_mismatch;
                    if ( !TableJsonSkipValue( in, depth + 1 ) ) { return false; }
                }
                else if ( !TableJsonReadField( in, base, f, depth ) )
                {
                    return false;
                }
                if ( f->optional )
                {
                    TableJsonSetRaw( (uint8_t *) base + f->present_offset, 1, 1 );
                }
            }
        }
        c = TableJsonPeek( in );
        if ( c == ',' )
        {
            in.pos++;
            continue;
        } // a trailing comma is accepted
        if ( c == '}' )
        {
            in.pos++;
            return TableJsonRequireSeen( in, base, info, seen );
        }
        in.bad = true;
        return false;
    }
}

// ---- the two entry points the per-table wrappers name ----

inline bool TableJsonRead( void * value, const TableTypeInfo * info, const char * text, int64_t bytes, TableReport * report )
{
    TableReport ignored;
    TableJsonIn in;
    in.text = text;
    in.size = bytes;
    in.pos = 0;
    in.report = report != NULL ? report : &ignored;
    in.bad = false;
    in.graph = NULL;
    TableJsonKeysInit( in );
    info->reset( value );
    if ( text == NULL || bytes < 0 )
    {
        in.report->damaged = true;
        return false;
    }
    if ( bytes >= 3 && (uint8_t) text[0] == 0xEF && (uint8_t) text[1] == 0xBB && (uint8_t) text[2] == 0xBF ) { in.pos = 3; }
    const int32_t missing_before = in.report->missing_required;
    bool ok = TableJsonReadTable( in, value, info, 0 );
    if ( ok )
    {
        TableJsonSpace( in );
        if ( in.pos != in.size ) { in.bad = true; } // trailing rubbish is not one text
    }
    TableJsonKeysShutdown( in );
    if ( in.bad || !ok )
    {
        // a missing required field is its own refusal (§2.3), not damage
        if ( in.bad || in.report->missing_required == missing_before ) { in.report->damaged = true; }
        return false;
    }
    return true;
}

inline int64_t TableJsonWrite( const void * value, const TableTypeInfo * info, char * buffer, int64_t capacity )
{
    TableJsonOut out;
    out.buffer = buffer;
    out.capacity = capacity;
    out.offset = 0;
    out.overflow = false;
    out.invalid = false;
    out.graph = NULL;
    if ( !TableJsonWriteValue( out, value, info, 0 ) || out.invalid ) { return -1; }
    // THE CANONICAL TEXT ENDS WITH EXACTLY ONE NEWLINE (docs/SPEC-TABLES.md
    // §16.1). Every writer emits it — this walk, the C# walk and
    // "schema unpack" — and every reader accepts a text with or without one,
    // because the trailing whitespace a read already skips is what makes the
    // two the same text. It is a byte of the FORM rather than a file
    // convention: a text that is written to a file, pasted into a diff and
    // handed back through a pipe has to be one text in all three places, and a
    // buffer whose last byte is a closing brace is the one shape that is not.
    out.put( '\n' );
    if ( out.overflow ) { return -1; }
    return out.offset;
}

// ---- json walk: end ----
`

// tableJsonGraphSource is the VARIABLE class's half of the form, emitted only
// in a unit that declares a pointer. It defines the three adapters the walk
// calls and the two entry points a pointered table's wrappers name, and it is
// gated the way the walk is: the same bytes in every pointered unit of the
// corpus (`make tables-json-graph-walk`).
const tableJsonGraphSource = `// ---- json graph walk: begin ----
//
// THE VARIABLE CLASS's half of the text form (docs/SPEC-TABLES.md §16.7). The
// walk above places every kind but one; this defines the three adapters it
// calls for that one, and the two entry points a pointered table's wrappers
// name. The text is the fixed class's — a pointee is an object in place — and a
// node named more than once carries ` + "`&node`" + `: defined once, with its fields,
// and referenced after by ` + "`{ \"&node\": N }`" + ` alone.

// ---- the identity map ----
//
// ONE map shape serves both directions. Writing keys it by a node's ADDRESS and
// counts the slots that name the node, so the second pass knows at a node's
// first occurrence whether it will be named again; reading keys it by the
// text's own label and answers the node it defined. Open addressing, a
// multiply-shift hash and quadrupling growth — TablePackMap's shape (§6.2), on
// the same terms: proportional to nodes, never to bytes, on the authoring
// side, and released before the call returns.

struct TableJsonGraphEntry
{
    uint64_t key;               // a node's address (write) or a label (read); 0 is an empty slot
    int64_t count;              // write: how many slots name this node
    int64_t label;              // write: the ` + "`&node`" + ` label assigned at its first write, 0 until then
    uint8_t open;               // the descent is still open: a reference here is a cycle (write), a self-reference (read)
    uint32_t node;              // read: the node's arena offset; 0 for a definition the reader dropped
    const TableTypeInfo * type; // read: the node's table; NULL for a dropped one
};

struct TableJsonGraphMap
{
    TableJsonGraphEntry * entries;
    int64_t capacity;         // a power of two, or zero while empty
    int64_t count;
    TableAllocator allocator; // the caller's pair (§6.5): the builder's on read, the one handed to ToJson on write
};

inline void TableJsonGraphMapInit( TableJsonGraphMap & map, TableAllocator allocator )
{
    map.entries = NULL;
    map.capacity = 0;
    map.count = 0;
    map.allocator = allocator;
}

inline void TableJsonGraphMapShutdown( TableJsonGraphMap & map )
{
    table_release( map.allocator, map.entries );
    TableJsonGraphMapInit( map, map.allocator );
}

inline int64_t TableJsonGraphMapSlot( const TableJsonGraphMap & map, uint64_t key )
{
    uint64_t hash = key * 0x9E3779B97F4A7C15ull;
    hash ^= hash >> 29;
    int64_t mask = map.capacity - 1;
    int64_t at = (int64_t) ( hash & (uint64_t) mask );
    while ( map.entries[at].key != 0 && map.entries[at].key != key )
    {
        at = ( at + 1 ) & mask;
    }
    return at;
}

inline TableJsonGraphEntry * TableJsonGraphMapFind( TableJsonGraphMap & map, uint64_t key )
{
    if ( map.capacity == 0 ) { return NULL; }
    TableJsonGraphEntry * entry = &map.entries[TableJsonGraphMapSlot( map, key )];
    return entry->key == key ? entry : NULL;
}

inline bool TableJsonGraphMapGrow( TableJsonGraphMap & map )
{
    TableJsonGraphMap grown;
    grown.allocator = map.allocator;
    grown.capacity = map.capacity != 0 ? map.capacity * 4 : 64;
    grown.count = 0;
    grown.entries = (TableJsonGraphEntry *) table_allocate( map.allocator, grown.capacity * (int64_t) sizeof( TableJsonGraphEntry ) ); // zeroed, by the pair's contract
    if ( grown.entries == NULL ) { return false; }
    for ( int64_t i = 0; i < map.capacity; i++ )
    {
        if ( map.entries[i].key == 0 ) { continue; }
        grown.entries[TableJsonGraphMapSlot( grown, map.entries[i].key )] = map.entries[i];
        grown.count++;
    }
    table_release( map.allocator, map.entries );
    map = grown;
    return true;
}

// the entry for a key, made if it was not there; ` + "`taken`" + ` says which. NULL is the
// allocator refusing, and the walk refuses with it.
inline TableJsonGraphEntry * TableJsonGraphMapReach( TableJsonGraphMap & map, uint64_t key, bool & taken )
{
    if ( ( map.count + 1 ) * 4 >= map.capacity * 3 ) // keep the load factor under three quarters
    {
        if ( !TableJsonGraphMapGrow( map ) ) { return NULL; }
    }
    TableJsonGraphEntry * entry = &map.entries[TableJsonGraphMapSlot( map, key )];
    taken = entry->key != key;
    if ( taken )
    {
        entry->key = key;
        map.count++;
    }
    return entry;
}

// ---- reading: into a builder ----

struct TableJsonGraphIn
{
    TableWorker * worker;  // where every node comes from
    TableJsonGraphMap labels; // a label -> the node it defined
};

// ` + "`&node`" + `'s value, the LABEL: a positive integer spelled as one — digits, no sign, no
// fraction, no exponent, no leading zero (§16.7). Anything else is malformed.
inline bool TableJsonScanLabel( TableJsonIn & in, uint64_t & label )
{
    TableJsonSpace( in );
    if ( in.pos >= in.size || in.text[in.pos] < '1' || in.text[in.pos] > '9' )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    uint64_t value = 0;
    while ( in.pos < in.size && in.text[in.pos] >= '0' && in.text[in.pos] <= '9' )
    {
        uint64_t digit = (uint64_t) ( in.text[in.pos] - '0' );
        if ( value > ( UINT64_MAX - digit ) / 10 )
        {
            in.report->damaged = true;
            in.bad = true;
            return false;
        }
        value = value * 10 + digit;
        in.pos++;
    }
    // the label is followed by its object's , or } and nothing else:
    // a label then a key with no comma between is not JSON (§16.7, RFC
    // 8259's value-separator)
    const char next = TableJsonPeek( in );
    if ( next != ',' && next != '}' )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    label = value;
    return true;
}

// A BYTE BUFFER's text (docs/SPEC-TABLES.md §2.5, §16.2): a string. For a
// *string the string's bytes become the blob; for a *bytes the string is base64
// and its decoded bytes do. The blob is allocated at EXACTLY the decoded
// length — the string is scanned once without keeping it to learn the length,
// and once into the node — so a blob of any size reads with no window and no
// bound to clamp against. A *bytes body that is not base64 is the wrong shape
// for the kind: the reference stays null and the event is counted.
inline bool schema_table_json_read_unbounded_text_( TableJsonIn & in, void * slot, int32_t * out_len )
{
    if ( out_len != NULL ) { *out_len = 0; }
    TableJsonGraphIn * graph = (TableJsonGraphIn *) in.graph;
    if ( graph == NULL || graph->worker == NULL || graph->worker->arena == NULL || graph->worker->arena->locked )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    TableRef * ref = (TableRef *) slot;
    ref->value = 0;
    const int64_t mark = in.pos;
    int32_t length = 0;
    if ( !TableJsonScanString( in, NULL, 0, &length, NULL, true ) ) { return false; }
    in.pos = mark;
    if ( length == 0 )
    {
        int32_t placed = 0;
        return TableJsonScanString( in, NULL, 0, &placed, NULL, true );
    }
    if ( (int64_t) length > kTableBlobMaxLength )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    uint32_t at = 0;
    TableBlob * blob = graph->worker->AllocBlob( (int64_t) length, true, at );
    if ( blob == NULL )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    char * data = (char *) ( blob + 1 );
    int32_t placed = 0;
    if ( !TableJsonScanString( in, data, length, &placed, NULL, true ) ) { return false; }
    data[length] = 0;
    ref->value = (int64_t) at;
    if ( out_len != NULL ) { *out_len = length; }
    return true;
}

inline bool TableJsonReadBlob( TableJsonIn & in, void * slot, const TableFieldInfo * f )
{
    TableJsonGraphIn * graph = (TableJsonGraphIn *) in.graph;
    if ( graph == NULL )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    if ( TableJsonPeek( in ) != '"' )
    {
        in.bad = true;
        return false;
    }
    TableRef * ref = (TableRef *) slot;
    ref->value = 0;
    if ( strcmp( f->type_name, "string" ) == 0 )
    {
        const int64_t mark = in.pos;
        int32_t length = 0;
        if ( !TableJsonScanString( in, NULL, 0, &length, NULL, true ) ) { return false; }
        in.pos = mark;
        char * data = TableStringEmplace( *graph->worker, *ref, NULL, (int64_t) length );
        if ( data == NULL )
        {
            in.report->damaged = true;
            in.bad = true;
            return false;
        } // the arena refused
        int32_t placed = 0;
        return TableJsonScanString( in, data, length, &placed, NULL, true );
    }
    // base64: the alphabet characters decide the length, six bits apiece
    in.pos++;
    const int64_t mark = in.pos;
    int64_t symbols = 0;
    bool base64 = false;
    if ( !TableJsonScanBase64( in, &symbols, &base64 ) ) { return false; }
    if ( !base64 )
    {
        in.report->refused = true;
        in.report->refuse_reason = kind_mismatch;
        return true;
    }
    const int64_t length = ( symbols * 6 ) / 8;
    uint8_t * data = TableBytesEmplace( *graph->worker, *ref, length );
    if ( data == NULL )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    } // the arena refused
    bool oor_flag = false;
    TableJsonDecodeBase64( in, mark, data, length, &oor_flag );
    return true;
}

// A pointer's object. Its FIRST key decides what it is: ` + "`&node`" + ` naming a label not
// yet defined, with fields after it, is a DEFINITION; ` + "`&node`" + ` naming one already
// defined, alone, is a REFERENCE; any other key is a node named once, its
// object in place. The node comes from the
// builder's arena, and the slot holds its arena offset (§6.3). A pointer whose
// target is a BYTE BUFFER — no table — takes a string instead (§2.5).
inline bool TableJsonReadPointer( TableJsonIn & in, void * slot, const TableFieldInfo * f, int32_t depth )
{
    TableJsonGraphIn * graph = (TableJsonGraphIn *) in.graph;
    if ( graph == NULL )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    if ( f->table == NULL ) { return TableJsonReadBlob( in, slot, f ); }
    // the pointee nests one level down, exactly as a by-value table does, and
    // takes the same cap: a chain nests as deep as it is long (§16.7)
    if ( depth + 1 > kTableJsonMaxDepth )
    {
        in.bad = true;
        return false;
    }
    if ( TableJsonPeek( in ) != '{' )
    {
        in.bad = true;
        return false;
    }
    in.pos++;
    char c = TableJsonPeek( in );
    if ( c == '}' )
    {
        // an empty object: a node at its defaults, named once
        in.pos++;
        void * node = f->emplace( *graph->worker, slot );
        if ( node == NULL )
        {
            in.report->damaged = true;
            in.bad = true;
            return false;
        } // the arena refused
        uint64_t empty_seen[kTableJsonFieldSeenWords] = {};
        return TableJsonRequireSeen( in, node, f->table, empty_seen );
    }
    if ( c == 0 )
    {
        in.bad = true;
        return false;
    }
    char key[kTableJsonMaxKey];
    int32_t key_length = 0;
    if ( !TableJsonScanString( in, key, kTableJsonMaxKey - 1, &key_length, NULL, true ) ) { return false; }
    key[key_length] = 0;
    if ( TableJsonPeek( in ) != ':' )
    {
        in.bad = true;
        return false;
    }
    in.pos++;
    if ( !TableJsonKeyEquals( "&node", key, key_length ) )
    {
        // a node named once: the pointee's object in place, and this key is
        // its first field — unless it is the reserved prefix under a spelling
        // this form does not have, which ReadTableKeys refuses
        void * node = f->emplace( *graph->worker, slot );
        if ( node == NULL )
        {
            in.report->damaged = true;
            in.bad = true;
            return false;
        }
        return TableJsonReadTableKeys( in, node, f->table, depth + 1, key, key_length );
    }
    uint64_t label = 0;
    if ( !TableJsonScanLabel( in, label ) ) { return false; }
    bool taken = false;
    TableJsonGraphEntry * entry = TableJsonGraphMapReach( graph->labels, label, taken );
    if ( entry == NULL )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    // ONE SPELLING, and what follows the label says which half it is: fields
    // after a label the text has not defined DEFINE it, and a label alone that
    // the text has defined REFERS to it. The other two are malformed — a label
    // alone that the text never defined, which would otherwise read as a default
    // node under a silent report, and a field after a label already defined,
    // which would be a second definition. That is what keeps a typo loud.
    c = TableJsonPeek( in );
    if ( c == ',' )
    {
        in.pos++;
        c = TableJsonPeek( in );
    }
    bool bare = c == '}';
    if ( bare == taken )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    if ( bare )
    {
        // A REFERENCE. A label is defined when its object CLOSES, so a
        // reference met inside its own definition — at any depth of by-value
        // nesting — names a node whose descent is still open: the cycle the
        // wire refuses (§3.1), refused here where it is written. A definition
        // the reader dropped names no node, so the slot stays null with
        // nothing more counted — the drop was counted where it happened. A
        // node of another table than the slot declares is a kind mismatch, as
        // on the wire.
        in.pos++;
        if ( entry->open != 0 )
        {
            in.report->damaged = true;
            in.bad = true;
            return false;
        }
        TableRef ref;
        if ( entry->type == NULL )
        {
            memcpy( slot, &ref, sizeof( ref ) );
            return true;
        }
        if ( entry->type != f->table )
        {
            memcpy( slot, &ref, sizeof( ref ) );
            in.report->refused = true;
            in.report->refuse_reason = kind_mismatch;
            return true;
        }
        ref.value = (int64_t) entry->node;
        memcpy( slot, &ref, sizeof( ref ) );
        return true;
    }
    // A DEFINITION: the node is allocated, the label is its, and the keys after
    // ` + "`&node`" + ` are its fields. The entry is OPEN until the object closes, so a
    // reference to the label from inside the node's own fields is refused as
    // the cycle it is; the node and its table are filled in at the close.
    void * node = f->emplace( *graph->worker, slot );
    if ( node == NULL )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    entry->open = 1;
    if ( !TableJsonReadTableKeys( in, node, f->table, depth + 1, NULL, 0 ) ) { return false; }
    entry = TableJsonGraphMapFind( graph->labels, label ); // the map may have grown under the descent
    if ( entry == NULL )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    TableRef ref;
    memcpy( &ref, slot, sizeof( ref ) );
    entry->node = (uint32_t) ref.value;
    entry->type = f->table;
    entry->open = 0;
    return true;
}

// An ` + "`&`" + `-prefixed key opening an object the walk is SKIPPING — a value past an
// array's bound, an unknown key's value, a value of the wrong shape. A
// definition in there still takes its label, so the numbering survives whatever
// the storage could not hold (§16.7): the label is registered with no node, and a
// reference to it reads null. Any other prefixed key is the reserved prefix
// out of place.
inline bool TableJsonSkippedAmpersand( TableJsonIn & in, const char * key, int32_t key_length, int32_t, char close, uint64_t & opened )
{
    TableJsonGraphIn * graph = (TableJsonGraphIn *) in.graph;
    if ( !TableJsonKeyEquals( "&node", key, key_length ) )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    uint64_t label = 0;
    if ( !TableJsonScanLabel( in, label ) ) { return false; }
    if ( graph == NULL ) { return true; } // a fixed root in a pointered unit: no label table, the value skipped whole
    bool taken = false;
    TableJsonGraphEntry * entry = TableJsonGraphMapReach( graph->labels, label, taken );
    if ( entry == NULL )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    // THE LABEL RULES HOLD INSIDE A SKIPPED VALUE (§16.7): a label alone must
    // name a definition already closed; fields after one must follow a label
    // not yet defined, and the definition is open until its object closes. The
    // caller owns the comma and the close: this only looks past the comma.
    char c = TableJsonPeek( in );
    if ( c == ',' )
    {
        const int64_t mark = in.pos;
        in.pos++;
        c = TableJsonPeek( in );
        in.pos = mark;
    }
    const bool bare = c == close;
    if ( bare == taken || ( bare && entry->open != 0 ) )
    {
        in.report->damaged = true;
        in.bad = true;
        return false;
    }
    if ( !bare )
    {
        entry->open = 1;
        opened = label;
    }
    return true; // a fresh entry is node 0, type NULL: a definition with no node
}

inline void TableJsonSkippedClose( TableJsonIn & in, uint64_t label )
{
    TableJsonGraphIn * graph = (TableJsonGraphIn *) in.graph;
    TableJsonGraphEntry * entry = TableJsonGraphMapFind( graph->labels, label );
    if ( entry != NULL ) { entry->open = 0; }
}

// ---- writing: from a region's const root ----

struct TableJsonGraphOut
{
    TableJsonGraphMap nodes; // a node's address -> how many slots name it, and its ` + "`&node`" + ` once assigned
    bool counting;           // PASS ONE: count the references, refuse a cycle, emit nothing
    int64_t next_label;
};

// The node a slot names: null as ` + "`null`" + `, a node named once as its object in
// place, and a node named more than once under the construct. Which of the
// last two it is was learned in pass one; pass two spells it.
inline bool TableJsonWritePointer( TableJsonOut & out, const void * slot, const TableFieldInfo * f, int32_t depth )
{
    TableJsonGraphOut * graph = (TableJsonGraphOut *) out.graph;
    if ( graph == NULL ) { return false; }
    const void * node = f->resolve( slot );
    if ( node == NULL )
    {
        out.raw( "null", 4 );
        return true;
    }
    bool taken = false;
    TableJsonGraphEntry * entry = TableJsonGraphMapReach( graph->nodes, (uint64_t) (uintptr_t) node, taken );
    if ( entry == NULL ) { return false; }
    if ( f->table == NULL )
    {
        // A BYTE BUFFER (§2.5, §16.7): its text is a string, which has no
        // first key to carry ` + "`&node`" + `, so a blob named from more than one
        // slot has no spelling this form can carry and the graph is refused —
        // as a shared node with nothing to write is. A blob named once is its
        // bytes in place: base64 for a *bytes, the string itself for a *string.
        if ( graph->counting )
        {
            entry->count++;
            return true;
        }
        if ( entry->count > 1 ) { return false; }
        const TableBlob * blob = (const TableBlob *) node;
        if ( blob->length > (uint32_t) 0x7fffffff ) { return false; }
        if ( strcmp( f->type_name, "string" ) == 0 ) { TableJsonWriteString( out, (const char *) ( blob + 1 ), (int32_t) blob->length ); }
        else
        {
            TableJsonWriteBase64( out, (const uint8_t *) ( blob + 1 ), (int32_t) blob->length );
        }
        return true;
    }
    if ( graph->counting )
    {
        // PASS ONE: one visit per node, every slot that names it counted, and
        // a reference to a node whose descent is still open is a cycle —
        // refused here as the wire refuses it (§3.1)
        entry->count++;
        if ( !taken ) { return entry->open == 0; }
        entry->open = 1;
        if ( !TableJsonWriteValue( out, node, f->table, depth ) ) { return false; }
        entry = TableJsonGraphMapFind( graph->nodes, (uint64_t) (uintptr_t) node ); // the map may have grown under the descent
        if ( entry == NULL ) { return false; }
        entry->open = 0;
        return true;
    }
    // PASS TWO: a node named once is its object in place; a node named more
    // than once is DEFINED at its first occurrence — ` + "`&node`" + ` first, then its
    // fields — and REFERENCED by ` + "`&node`" + ` alone after that, spelled the same way at
    // every site. Labels run from 1 in first-write order and are the text's own,
    // so a stray number in a hand-edited text is most often one never defined.
    if ( entry->count <= 1 )
    {
        return TableJsonWriteValue( out, node, f->table, depth );
    }
    if ( depth > kTableJsonMaxDepth ) { return false; }
    if ( entry->label != 0 )
    {
        out.put( '{' );
        out.line( depth + 1 );
        out.raw( "\"&node\": ", 9 );
        TableJsonWriteUnsigned( out, (uint64_t) entry->label );
        out.line( depth );
        out.put( '}' );
        return true;
    }
    entry->label = ++graph->next_label;
    out.put( '{' );
    out.line( depth + 1 );
    out.raw( "\"&node\": ", 9 );
    TableJsonWriteUnsigned( out, (uint64_t) entry->label );
    bool any = true;
    int64_t before = out.offset;
    if ( !TableJsonWriteFields( out, node, f->table, depth, any ) ) { return false; }
    // a definition carries at least one field, because a label alone is a
    // reference: a shared node with nothing to write has no definition this
    // form can spell, and the writer refuses it as it refuses any value it
    // cannot spell (§16.3)
    if ( out.offset == before ) { return false; }
    out.line( depth );
    out.put( '}' );
    return true;
}

// ---- the two entry points a pointered table's wrappers name ----

// The text into the builder's root. Every node the text names is allocated in
// the builder's arena through the field's own Emplace; the label map is the
// walk's, released before this returns. The root itself takes no label — nothing
// may name it (§16.7) — so an ` + "`&node`" + ` at the root is refused like any other key
// of the prefix.
inline bool TableJsonReadGraph( TableWorker & worker, void * root, const TableTypeInfo * info, const char * text, int64_t bytes, TableReport * report )
{
    TableReport ignored;
    if ( worker.arena == NULL )
    {
        if ( report != NULL ) { report->damaged = true; }
        return false;
    }
    TableJsonGraphIn graph;
    graph.worker = &worker;
    TableJsonGraphMapInit( graph.labels, worker.arena->allocator );
    TableJsonIn in;
    in.text = text;
    in.size = bytes;
    in.pos = 0;
    in.report = report != NULL ? report : &ignored;
    in.bad = false;
    in.graph = &graph;
    TableJsonKeysInit( in );
    info->reset( root );
    if ( text == NULL || bytes < 0 )
    {
        in.report->damaged = true;
        return false;
    }
    if ( bytes >= 3 && (uint8_t) text[0] == 0xEF && (uint8_t) text[1] == 0xBB && (uint8_t) text[2] == 0xBF ) { in.pos = 3; }
    const int32_t missing_before = in.report->missing_required;
    bool ok = TableJsonReadTable( in, root, info, 0 );
    if ( ok )
    {
        TableJsonSpace( in );
        if ( in.pos != in.size ) { in.bad = true; } // trailing rubbish is not one text
    }
    TableJsonKeysShutdown( in );
    TableJsonGraphMapShutdown( graph.labels );
    if ( in.bad || !ok )
    {
        if ( in.bad || in.report->missing_required == missing_before ) { in.report->damaged = true; }
        return false;
    }
    return true;
}

// The text of a region's const root: measured when the buffer is NULL, written
// when it is not, over one code path. Two passes over one walk — the first
// counts how many slots name each node and refuses a cycle, the second writes
// — so a node's first occurrence knows whether it will be named again. The
// ROOT's entry is open for the whole first pass, so a reference back at it is
// the cycle it is (§3.1), and it takes no label.
inline int64_t TableJsonWriteGraph( const void * root, const TableTypeInfo * info, char * buffer, int64_t capacity, TableAllocator allocator )
{
    if ( root == NULL ) { return -1; }
    TableJsonGraphOut graph;
    TableJsonGraphMapInit( graph.nodes, allocator );
    graph.counting = true;
    graph.next_label = 0;
    bool taken = false;
    TableJsonGraphEntry * entry = TableJsonGraphMapReach( graph.nodes, (uint64_t) (uintptr_t) root, taken );
    if ( entry == NULL )
    {
        TableJsonGraphMapShutdown( graph.nodes );
        return -1;
    }
    entry->open = 1;
    TableJsonOut count;
    count.buffer = NULL;
    count.capacity = 0;
    count.offset = 0;
    count.overflow = false;
    count.invalid = false;
    count.graph = &graph;
    bool ok = TableJsonWriteValue( count, root, info, 0 );
    graph.counting = false;
    TableJsonOut out;
    out.buffer = buffer;
    out.capacity = capacity;
    out.offset = 0;
    out.overflow = false;
    out.invalid = false;
    out.graph = &graph;
    if ( ok && count.invalid ) { ok = false; }
    if ( ok ) { ok = TableJsonWriteValue( out, root, info, 0 ) && !out.invalid; }
    TableJsonGraphMapShutdown( graph.nodes );
    if ( !ok ) { return -1; }
    out.put( '\n' ); // the canonical text ends with exactly one newline (§16.1)
    if ( out.overflow ) { return -1; }
    return out.offset;
}

// ---- json graph walk: end ----
`

// tableJsonWalkSourceFor returns tableJsonWalkSource verbatim when the unit
// declares any float, and strips the float-only helpers and cases when it does
// not so float-free schemas compile with zero float tokens in <Base>Table.cpp.
func tableJsonWalkSourceFor(anyFloat bool) string {
	if anyFloat {
		return tableJsonWalkSource
	}
	s := tableJsonWalkSource
	cutBetween := func(startMarker, endMarker, replacement string) {
		if strings.Count(s, startMarker) != 1 {
			panic("cpptable: json float start marker count != 1: " + startMarker)
		}
		i := strings.Index(s, startMarker)
		j := strings.Index(s[i:], endMarker)
		if j < 0 {
			panic("cpptable: json float end marker not found: " + endMarker)
		}
		s = s[:i] + replacement + s[i+j:]
	}
	// 1. C-locale strtod/strtof/snprintf("%.*g") helpers
	cutBetween(
		"#if defined( _WIN32 )\ninline _locale_t TableJsonCLocale()",
		"// ---- storage access:",
		"",
	)
	// 2. TableJsonFinite( double v )
	cutBetween(
		"inline bool TableJsonFinite( double v )",
		"inline uint64_t TableJsonGetRaw(",
		"",
	)
	// 3. TableJsonWriteFloat( TableJsonOut & out, double value, bool single )
	cutBetween(
		"inline bool TableJsonWriteFloat( TableJsonOut & out, double value, bool single )",
		"// ---- the timestamp's text",
		"",
	)
	// 4. case 10 / case 11 in TableJsonWriteScalar
	cutBetween(
		"        case 10:\n        {\n            float v = 0.0f;",
		"        case 2:\n",
		"",
	)
	// 5. TableJsonTokenDouble
	cutBetween(
		"inline double TableJsonTokenDouble( const char * token, int32_t length, bool single )",
		"// ---- ONE CHECKED NUMERIC INTERPRETATION",
		"",
	)
	// 6. TableJsonInterpret: forward-declare TableJsonInterpretExact and delegate to it
	const interpHeader = "inline TableJsonInteger TableJsonInterpret( const char * token, int32_t length, bool integral )"
	if strings.Count(s, interpHeader) != 1 {
		panic("cpptable: json float interpHeader marker count != 1")
	}
	s = strings.Replace(s, interpHeader, "inline TableJsonInteger TableJsonInterpretExact( const char * token, int32_t length );\n\n"+interpHeader, 1)
	cutBetween(
		"    const double d = TableJsonTokenDouble( token, length, false );",
		"// THE DECIMAL BAND a token is answered in without arithmetic:",
		"    return TableJsonInterpretExact( token, length );\n}\n\n",
	)
	// 7. TableJsonIntegerOf( double bound )
	cutBetween(
		"// a declared range bound as the same value. A bound is inside the field's own",
		"// THE TARGET DOMAIN, established before the value reaches storage:",
		"",
	)
	// 8. if ( f->kind == 10 || f->kind == 11 ) in TableJsonReadNumber
	cutBetween(
		"    if ( f->kind == 10 || f->kind == 11 )\n    {\n        bool single = f->kind == 10;",
		"    // AN ORDINARY FIELD'S POLICY over the one interpreted value:",
		"",
	)
	return s
}
