package cpptable

import (
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// THE ONE CONTENT RULE THE WIRE HAS (docs/SPEC-TABLES.md §3, §4): a kind 12
// payload is well-formed UTF-8 with no zero byte, checked as it arrives and
// before the reader's own bound, and a clamp cuts at a boundary the content
// rule keeps whole.
//
// tableTextRuntime is emitted after TableReader in EVERY unit, and reached
// from a text field, a text arm, a string map key, a text map value and a
// *string blob record — a unit with none of those still carries it, because
// TableJsonScanUnit in the generic walk reads it, and that walk is ONE
// artifact, byte-identical in every generated .cpp.
const tableTextRuntime = `
// ILL-FORMED TEXT IS DAMAGE (docs/SPEC-TABLES.md §3, §4): a kind 12 payload is
// well-formed UTF-8 with no zero byte among its bytes, checked AS IT ARRIVES
// and before the reader's own bound, because a payload that is not text is not
// text at whatever length the reader would have kept. Rejects a zero byte, a
// truncated sequence, a bare continuation, an overlong encoding, a surrogate
// and a code point past U+10FFFF, which is SPEC.md §4.7's rule in this wire's
// idiom: it is damage, malformed counts, and damage discards the whole load
// (docs/SPEC-TABLES.md §4).
//
// A LENGTH IS A 64-BIT NUMBER (§3), so it arrives as one: a payload length is
// whatever the wire spelled, and narrowing it to a signed count would read
// 0xFFFFFFFFFFFFFFFF as an empty payload.
inline bool TableUtf8Valid( const uint8_t * bytes, uint64_t length )
{
    uint64_t i = 0;
    while ( i < length )
    {
        const uint8_t lead = bytes[i];
        uint64_t continuations;
        uint32_t code_point;
        if ( lead == 0 ) { return false; }
        if ( lead < 0x80 )
        {
            i++;
            continue;
        }
        else if ( ( lead & 0xE0 ) == 0xC0 )
        {
            continuations = 1;
            code_point = lead & 0x1F;
        }
        else if ( ( lead & 0xF0 ) == 0xE0 )
        {
            continuations = 2;
            code_point = lead & 0x0F;
        }
        else if ( ( lead & 0xF8 ) == 0xF0 )
        {
            continuations = 3;
            code_point = lead & 0x07;
        }
        else
        {
            return false;
        }
        if ( i + continuations >= length ) { return false; }
        for ( uint64_t k = 1; k <= continuations; k++ )
        {
            if ( ( bytes[i + k] & 0xC0 ) != 0x80 ) { return false; }
            code_point = ( code_point << 6 ) | uint32_t( bytes[i + k] & 0x3F );
        }
        if ( continuations == 1 && code_point < 0x80 ) { return false; }
        if ( continuations == 2 && ( code_point < 0x800 || ( code_point >= 0xD800 && code_point <= 0xDFFF ) ) ) { return false; }
        if ( continuations == 3 && ( code_point < 0x10000 || code_point > 0x10FFFF ) ) { return false; }
        i += 1 + continuations;
    }
    return true;
}

// A CLAMP CUTS AT A CODE POINT BOUNDARY (§3, §16.2): the last whole code point
// that fits within the bound, over a payload the check above already accepted,
// so a clamp can never invent ill-formed storage.
//
// THE ANSWER IS NEVER ABOVE THE BOUND. The length arrives as the wire's own
// 64-bit number and the caller turns the answer back into the size of a copy,
// so a length no reader could have bounded has to leave here bounded: taken as
// a signed count, 0xFFFFFFFFFFFFFFFF is -1, -1 is under every bound, and the
// copy would run at SIZE_MAX.
inline int64_t TableUtf8Clamp( const uint8_t * bytes, uint64_t length, int64_t bound )
{
    if ( length <= (uint64_t) bound ) { return (int64_t) length; }
    int64_t cut = bound;
    while ( cut > 0 && ( bytes[cut] & 0xC0 ) == 0x80 ) { cut--; }
    return cut;
}
`

// rootReachesStringBlob reports whether a root's numbering can name a *string
// record, which is where the content rule meets a node (§3.1).
func (g *tableGen) rootReachesStringBlob(root *ir.Struct) bool {
	for _, b := range reachableBlobs(root) {
		if b.constant == "kTableStringTypeId" {
			return true
		}
	}
	return false
}

// tableTextFormRuntime is the HAND-EDITABLE text form's reader
// (docs/SPEC-TABLES.md §16.9.1 grammar, §16.9.2 mapping). It parses the
// strict s-expression document into a tree, resolves every value against the
// field descriptor (§16.9.2), and transcodes the accepted value into the
// canonical JSON of the same value. The existing generic JSON walk (§16) then
// lands it, exactly as the Go implementation does: the JSON walk's counters
// must all be zero, because every place §16.2 would clamp, skip or last-win
// was refused before the walk ran (§16.9.4).
//
// The runtime is emitted once per generated Table.cpp behind the same
// package guard the JSON walk uses, and its functions are inline so a unity
// build and separate objects alike see one definition.
const tableTextFormRuntime = `// ---- hand-editable text form (docs/SPEC-TABLES.md §16.9): begin ----

struct TableTextFormNode
{
    char kind; // '(' list/record, '"' string, '0' number, ':' keyword, 't', 'f', 'z'
    std::string text;
    std::vector<TableTextFormNode> items;
    int64_t start; // the token's first byte in the source document (§16.9.3)
    int64_t end;   // one past its last byte
};

// A DOCUMENT'S SPANS ARE ITS SOURCE COORDINATES (docs/SPEC-TABLES.md §16.9.3):
// a path names a value, and the span is that value's token only, so an edit
// replaces exactly those bytes and leaves every other byte alone. The span
// also carries the value the schema LANDED, which is the Go oracle's typed
// canon (internal/codegen/gotable/textform.go: tableTextFormNode.canon): a
// float32 keeps its bit pattern and an integer its raw scaled value, so a
// semantic no-op is decided after the field's conversion, never by the token's
// spelling or a host floating-point rendering of it.
struct tableTextFormSpan
{
    int64_t start;
    int64_t end;
    char kind;
    std::string canon;
};

struct tableTextFormSpans
{
    std::vector<std::string> paths;
    std::vector<tableTextFormSpan> spans;

    void add( const std::string & path, const TableTextFormNode & node )
    {
        for ( size_t i = 0; i < paths.size(); i++ )
        {
            if ( paths[i] == path )
            {
                spans[i].start = node.start;
                spans[i].end = node.end;
                spans[i].kind = node.kind;
                return;
            }
        }
        paths.push_back( path );
        tableTextFormSpan span;
        span.start = node.start;
        span.end = node.end;
        span.kind = node.kind;
        span.canon = std::string();
        spans.push_back( span );
    }

    void canon( const std::string & path, const std::string & value )
    {
        for ( size_t i = 0; i < paths.size(); i++ )
        {
            if ( paths[i] == path )
            {
                spans[i].canon = value;
                return;
            }
        }
    }

    const tableTextFormSpan * find( const std::string & path ) const
    {
        for ( size_t i = 0; i < paths.size(); i++ )
        {
            if ( paths[i] == path ) { return &spans[i]; }
        }
        return NULL;
    }
};

inline std::string tableTextFormJoin( const std::string & path, const std::string & key )
{
    if ( path.empty() ) { return key; }
    return path + "." + key;
}

inline std::string tableTextFormIndex( const std::string & path, size_t i )
{
    return path + "[" + std::to_string( (long long) i ) + "]";
}

struct TableTextFormReader
{
    const char * s;
    int64_t n;
    int64_t i;
    const char ** why;

    bool fail( const char * name )
    {
        if ( why != NULL && *why == NULL ) { *why = name; }
        return false;
    }

    bool gap()
    {
        for ( ;; )
        {
            while ( i < n && ( s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' ) ) { i++; }
            if ( i < n && s[i] == ';' )
            {
                // A COMMENT HOLDS ONLY WELL-FORMED UTF-8 AND NO NUL OR BARE CR
                // (docs/SPEC-TABLES.md §16.9.1): ill-formed bytes refuse
                // text_encoding, a NUL or a CR that does not end the line
                // text_syntax. The cursor stays on the semicolon, so nothing after it
                // is read.
                const int64_t start = i;
                while ( i < n && s[i] != '\n' ) { i++; }
                int64_t end = i;
                if ( end < n && end > start && s[end - 1] == '\r' ) { end--; }
                for ( int64_t k = start; k < end; k++ )
                {
                    if ( s[k] == '\0' || s[k] == '\r' )
                    {
                        i = start;
                        return fail( "text_syntax" );
                    }
                }
                if ( !TableUtf8Valid( (const uint8_t *) s + start, (uint64_t) ( end - start ) ) )
                {
                    i = start;
                    return fail( "text_encoding" );
                }
                continue;
            }
            return true;
        }
    }

    static void putUtf8( std::string & out, uint32_t c )
    {
        if ( c < 0x80 ) { out += (char) c; }
        else if ( c < 0x800 )
        {
            out += (char) ( 0xC0 | ( c >> 6 ) );
            out += (char) ( 0x80 | ( c & 0x3F ) );
        }
        else if ( c < 0x10000 )
        {
            out += (char) ( 0xE0 | ( c >> 12 ) );
            out += (char) ( 0x80 | ( ( c >> 6 ) & 0x3F ) );
            out += (char) ( 0x80 | ( c & 0x3F ) );
        }
        else
        {
            out += (char) ( 0xF0 | ( c >> 18 ) );
            out += (char) ( 0x80 | ( ( c >> 12 ) & 0x3F ) );
            out += (char) ( 0x80 | ( ( c >> 6 ) & 0x3F ) );
            out += (char) ( 0x80 | ( c & 0x3F ) );
        }
    }

    static int hex( char c )
    {
        if ( c >= '0' && c <= '9' ) { return c - '0'; }
        if ( c >= 'a' && c <= 'f' ) { return c - 'a' + 10; }
        if ( c >= 'A' && c <= 'F' ) { return c - 'A' + 10; }
        return -1;
    }

    bool quoted( std::string & out )
    {
        if ( i >= n || s[i] != '"' ) { return fail( "text_kind_mismatch" ); }
        i++;
        while ( i < n )
        {
            const unsigned char c = (unsigned char) s[i++];
            if ( c == '"' ) { return true; }
            if ( c < 0x20 ) { return fail( "text_encoding" ); }
            if ( c != '\\' )
            {
                out += (char) c;
                continue;
            }
            if ( i >= n ) { return fail( "text_unterminated" ); }
            const char e = s[i++];
            switch ( e )
            {
                case '"': out += '"'; break;
                case '\\': out += '\\'; break;
                case '/': out += '/'; break;
                case 'b': out += '\b'; break;
                case 'f': out += '\f'; break;
                case 'n': out += '\n'; break;
                case 'r': out += '\r'; break;
                case 't': out += '\t'; break;
                case 'u':
                {
                    if ( i + 4 > n ) { return fail( "text_unterminated" ); }
                    uint32_t cp = 0;
                    for ( int k = 0; k < 4; k++ )
                    {
                        const int h = hex( s[i + k] );
                        if ( h < 0 ) { return fail( "text_encoding" ); }
                        cp = ( cp << 4 ) | (uint32_t) h;
                    }
                    i += 4;
                    if ( cp >= 0xD800 && cp <= 0xDBFF )
                    {
                        if ( i + 6 > n || s[i] != '\\' || s[i + 1] != 'u' ) { return fail( "text_encoding" ); }
                        i += 2;
                        uint32_t low = 0;
                        for ( int k = 0; k < 4; k++ )
                        {
                            const int h = hex( s[i + k] );
                            if ( h < 0 ) { return fail( "text_encoding" ); }
                            low = ( low << 4 ) | (uint32_t) h;
                        }
                        i += 4;
                        if ( low < 0xDC00 || low > 0xDFFF ) { return fail( "text_encoding" ); }
                        cp = 0x10000 + ( ( cp - 0xD800 ) << 10 ) + ( low - 0xDC00 );
                    }
                    else if ( cp >= 0xDC00 && cp <= 0xDFFF ) { return fail( "text_encoding" ); }
                    putUtf8( out, cp );
                    break;
                }
                default: return fail( "text_syntax" );
            }
        }
        return fail( "text_unterminated" );
    }

    bool value( TableTextFormNode & node, int depth )
    {
        if ( depth > 128 ) { return fail( "text_limit" ); }
        gap();
        if ( i >= n ) { return fail( "text_syntax" ); }
        const int64_t begin = i;
        const char c = s[i];
        if ( c == '(' )
        {
            i++;
            node.kind = '(';
            node.start = begin;
            for ( ;; )
            {
                gap();
                if ( i >= n ) { return fail( "text_unterminated" ); }
                if ( s[i] == ')' )
                {
                    i++;
                    node.end = i;
                    return true;
                }
                TableTextFormNode child;
                if ( !value( child, depth + 1 ) ) { return false; }
                node.items.push_back( child );
            }
        }
        if ( c == '"' )
        {
            node.kind = '"';
            node.start = begin;
            const bool ok = quoted( node.text );
            node.end = i;
            return ok;
        }
        if ( c == ':' )
        {
            i++;
            node.kind = ':';
            while ( i < n )
            {
                const char ch = s[i];
                if ( ( ch >= 'a' && ch <= 'z' ) || ( ch >= 'A' && ch <= 'Z' ) || ( ch >= '0' && ch <= '9' ) || ch == '_' || ch == '-' || ch == '/' || ch == '.' )
                {
                    node.text += ch;
                    i++;
                }
                else
                {
                    break;
                }
            }
            node.start = begin;
            node.end = i;
            return !node.text.empty() || fail( "text_syntax" );
        }
        // an atom: number, true, false or null
        const int64_t start = i;
        while ( i < n )
        {
            const char ch = s[i];
            if ( ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '(' || ch == ')' || ch == ';' || ch == '"' ) { break; }
            i++;
        }
        const std::string atom( s + start, (size_t) ( i - start ) );
        if ( atom.empty() ) { return fail( "text_syntax" ); }
        node.start = begin;
        node.end = i;
        const char c0 = atom[0];
        if ( ( c0 >= 'a' && c0 <= 'z' ) || ( c0 >= 'A' && c0 <= 'Z' ) )
        {
            if ( atom == "true" )
            {
                node.kind = 't';
                return true;
            }
            if ( atom == "false" )
            {
                node.kind = 'f';
                return true;
            }
            if ( atom == "null" )
            {
                node.kind = 'z';
                return true;
            }
            return fail( "text_syntax" );
        }
        node.kind = '0';
        node.text = atom;
        return true;
    }
};

// TableTextFormJsonString, TableB64Val and TableB64Valid are the §16.9.2
// value checks: a string field's decoded length
// against its declared bound, and a bytes field's canonical base64 (zero pad
// bits, no stray byte) with its decoded length against its bound.
inline int TableB64Val( char c )
{
    if ( c >= 'A' && c <= 'Z' ) { return c - 'A'; }
    if ( c >= 'a' && c <= 'z' ) { return c - 'a' + 26; }
    if ( c >= '0' && c <= '9' ) { return c - '0' + 52; }
    if ( c == '+' ) { return 62; }
    if ( c == '/' ) { return 63; }
    return -1;
}

inline bool TableB64Valid( const char * s, int64_t n, int64_t & dec )
{
    dec = 0;
    if ( n % 4 != 0 ) { return false; }
    int64_t i = 0;
    while ( i < n && s[i] != '=' )
    {
        if ( TableB64Val( s[i] ) < 0 ) { return false; }
        i++;
    }
    int64_t pad = 0;
    while ( i < n )
    {
        if ( s[i] != '=' ) { return false; }
        i++;
        pad++;
    }
    if ( pad > 2 ) { return false; }
    if ( pad == 1 )
    {
        const int v = TableB64Val( s[n - 2] );
        if ( v < 0 || ( v & 0x03 ) != 0 ) { return false; }
    }
    if ( pad == 2 )
    {
        const int v = TableB64Val( s[n - 3] );
        if ( v < 0 || ( v & 0x0F ) != 0 ) { return false; }
    }
    dec = ( ( n / 4 ) * 3 ) - pad;
    return true;
}

inline bool TableTextFormKeyNode( const TableTextFormNode & n ) { return n.kind == ':' || n.kind == '"'; }

inline void TableTextFormJsonString( std::string & out, const std::string & s )
{
    static const char hex[] = "0123456789abcdef";
    out += '"';
    for ( size_t i = 0; i < s.size(); i++ )
    {
        const unsigned char c = (unsigned char) s[i];
        switch ( c )
        {
            case '"': out += "\\\""; break;
            case '\\': out += "\\\\"; break;
            case '\b': out += "\\b"; break;
            case '\f': out += "\\f"; break;
            case '\n': out += "\\n"; break;
            case '\r': out += "\\r"; break;
            case '\t': out += "\\t"; break;
            default:
                if ( c < 0x20 )
                {
                    out += "\\u00";
                    out += hex[c >> 4];
                    out += hex[c & 15];
                }
                else
                {
                    out += (char) c;
                }
        }
    }
    out += '"';
}

// Labels belong to one document, including descents through by-value fields.
// Keep the source spelling as the identity and lower it to the registry's
// ordinal for JSON's uint64 label domain; source labels have no numeric bound
// in §16.9.2, and the document retains their original token bytes.
struct TableTextFormLabel
{
    std::string label;
    const TableTypeInfo * info;
    bool done;
};

struct TableTextFormReferences
{
    std::vector<TableTextFormLabel> labels;
};

inline bool TableTextFormRecord( const TableTextFormNode & n, const TableTypeInfo * info, std::string & out, const char ** why, const std::string & path, tableTextFormSpans * spans, TableTextFormReferences & refs, bool pointer = false );
inline bool TableTextFormField( const TableTextFormNode & n, const TableFieldInfo * f, std::string & out, const char ** why, const std::string & path, tableTextFormSpans * spans, TableTextFormReferences & refs );

inline void tableTextFormMark( tableTextFormSpans * spans, const std::string & path, const TableTextFormNode & node )
{
    if ( spans != NULL ) { spans->add( path, node ); }
}

inline void tableTextFormCanon( tableTextFormSpans * spans, const std::string & path, const std::string & value )
{
    if ( spans != NULL ) { spans->canon( path, value ); }
}

// A NUMBER'S TYPED VALUE IS THE FIELD'S, NOT THE HOST'S (docs/SPEC-TABLES.md
// §16.9.3, Go internal/codegen/gotable/textform.go float and integer): the
// float kinds canonicalise the LANDED bit pattern, so 1.00000001 in a float32
// field is the same value as 1.0, and an integral or fixed kind canonicalises
// the token's EXACT decimal value, so 2, 2.0 and 20e-1 are one value and a
// dyadic fixed spelling 1.500000 is 1.5. Nothing here rounds through long
// double, which is what made a float32 no-op look like a change.
inline std::string tableTextFormCanonDecimal( const std::string & token )
{
    size_t i = 0;
    bool negative = false;
    if ( i < token.size() && ( token[i] == '-' || token[i] == '+' ) )
    {
        negative = token[i] == '-';
        i++;
    }
    std::string digits;
    int64_t exponent = 0;
    while ( i < token.size() && token[i] >= '0' && token[i] <= '9' ) { digits += token[i++]; }
    if ( i < token.size() && token[i] == '.' )
    {
        i++;
        while ( i < token.size() && token[i] >= '0' && token[i] <= '9' )
        {
            digits += token[i++];
            exponent--;
        }
    }
    if ( i < token.size() && ( token[i] == 'e' || token[i] == 'E' ) )
    {
        i++;
        bool exp_negative = false;
        if ( i < token.size() && ( token[i] == '-' || token[i] == '+' ) )
        {
            exp_negative = token[i] == '-';
            i++;
        }
        int64_t e = 0;
        while ( i < token.size() && token[i] >= '0' && token[i] <= '9' )
        {
            if ( e < 1000000 ) { e = e * 10 + ( token[i] - '0' ); }
            i++;
        }
        exponent += exp_negative ? -e : e;
    }
    if ( digits.empty() ) { return token; }
    size_t lead = 0;
    while ( lead + 1 < digits.size() && digits[lead] == '0' ) { lead++; }
    digits = digits.substr( lead );
    if ( digits == "0" ) { return "0"; }
    size_t end = digits.size();
    while ( end > 1 && digits[end - 1] == '0' )
    {
        end--;
        exponent++;
    }
    digits = digits.substr( 0, end );
    char buffer[32];
    snprintf( buffer, sizeof( buffer ), "e%lld", (long long) exponent );
    return std::string( negative ? "-" : "" ) + digits + buffer;
}

// Convert a hand-text integer without binary floating point. The decimal
// canon has no trailing zero in its coefficient, so a negative exponent is
// fractional. No integer field can hold more than 39 decimal digits; bound
// the expansion before allocating even for an enormous exponent.
inline bool tableTextFormInteger( const std::string & token, std::string & integer, const char ** why )
{
    const std::string canon = tableTextFormCanonDecimal( token );
    if ( canon == "0" )
    {
        integer = "0";
        return true;
    }
    const size_t e = canon.find( 'e' );
    if ( e == std::string::npos )
    {
        *why = "text_kind_mismatch";
        return false;
    }
    const long long exponent = strtoll( canon.c_str() + e + 1, NULL, 10 );
    if ( exponent < 0 )
    {
        *why = "text_kind_mismatch";
        return false;
    }
    const size_t sign = canon[0] == '-' ? 1 : 0;
    const size_t digits = e - sign;
    if ( exponent > 39 || digits > 39 || digits + (size_t) exponent > 39 )
    {
        *why = "text_bound";
        return false;
    }
    integer = canon.substr( 0, e );
    integer.append( (size_t) exponent, '0' );
    return true;
}

inline std::string tableTextFormCanonFloat( const std::string & token, bool wide )
{
    char buffer[32];
    if ( !wide )
    {
        const float value = (float) TableJsonStrtod( token.c_str() );
        uint32_t bits = 0;
        memcpy( &bits, &value, sizeof( bits ) );
        snprintf( buffer, sizeof( buffer ), "%llx", (unsigned long long) bits );
        return std::string( buffer );
    }
    const double value = TableJsonStrtod( token.c_str() );
    uint64_t bits = 0;
    memcpy( &bits, &value, sizeof( bits ) );
    snprintf( buffer, sizeof( buffer ), "%llx", (unsigned long long) bits );
    return std::string( buffer );
}

inline bool tableTextFormTimestampParse( const std::string & s, int64_t * out )
{
    int year = 0, month = 0, day = 0, hour = 0, minute = 0, second = 0;
    int index = 0;              // 0..18 over "YYYY-MM-DDTHH:MM:SS"
    int64_t fraction = 0;
    int digits = 0;
    int offset_sign = 0, offset_hour = 0, offset_minute = 0;
    int phase = 0;              // 0 fixed, 1 after seconds, 2 fraction, 4 offset, 10 done
    for ( size_t k = 0; k < s.size(); k++ )
    {
        const char c = s[k];
        if ( (unsigned char) c == 0 || (unsigned char) c >= 0x80 ) { return false; }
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
    const uint64_t total = (uint64_t) seconds * 1000000000ULL + (uint64_t) fraction;
    *out = (int64_t) total;
    return true;
}

// A FIXED-POINT TOKEN IS EXACT FOR ITS DECLARED FRACTION exactly when its
// fractional digits, doubled F times, leave nothing behind (docs/SPEC-TABLES.md
// §16.9.2). The token's own decimal digits decide it, so no binary float and no
// shift wider than the storage sits in the path. A multiple of 2^-F is a decimal
// with at most F places after the point, so a token needing more places has no
// exact spelling.
inline bool tableTextFormFixedExact( const std::string & token, int frac )
{
    const char * s = token.c_str();
    const int32_t length = (int32_t) token.size();
    int32_t i = 0;
    if ( i < length && ( s[i] == '-' || s[i] == '+' ) ) { i++; }
    const int32_t int_start = i;
    while ( i < length && s[i] >= '0' && s[i] <= '9' ) { i++; }
    const int32_t int_len = i - int_start;
    int32_t frac_start = i;
    int32_t frac_len = 0;
    if ( i < length && s[i] == '.' )
    {
        i++;
        frac_start = i;
        while ( i < length && s[i] >= '0' && s[i] <= '9' ) { i++; }
        frac_len = i - frac_start;
    }
    if ( int_len + frac_len == 0 ) { return false; }
    int64_t exp = 0;
    if ( i < length && ( s[i] == 'e' || s[i] == 'E' ) )
    {
        i++;
        bool exp_negative = false;
        if ( i < length && ( s[i] == '-' || s[i] == '+' ) )
        {
            exp_negative = s[i] == '-';
            i++;
        }
        int64_t e = 0;
        while ( i < length && s[i] >= '0' && s[i] <= '9' )
        {
            if ( e < 100000 ) { e = e * 10 + ( s[i] - '0' ); }
            i++;
        }
        exp = exp_negative ? -e : e;
    }
    if ( i != length ) { return false; }
    const int32_t total = int_len + frac_len;
    const auto digit = [&]( int32_t k ) -> int {
        return k < int_len ? s[int_start + k] - '0' : s[frac_start + ( k - int_len )] - '0';
    };
    int32_t start = 0;
    int64_t point = int_len + exp;
    while ( start < total && digit( start ) == 0 )
    {
        start++;
        point--;
    }
    int32_t end = total;
    while ( end > start && digit( end - 1 ) == 0 ) { end--; }
    if ( start == end ) { return true; }
    // point is relative to start once the leading zeros are gone: a point at or
    // past the last digit leaves no fraction, and the fractional digits number
    // len - point, so a token finer than F decimal places has no exact spelling.
    const int64_t len = (int64_t) ( end - start );
    if ( point >= len ) { return true; }
    const int64_t fractional = len - point;
    if ( fractional > frac ) { return false; }
    char fd[256];
    int32_t fn = 0;
    for ( int64_t z = point; z < 0; z++ ) { fd[fn++] = 0; }
    for ( int64_t k = ( point > 0 ? point : 0 ) + start; k < end; k++ ) { fd[fn++] = (char) digit( (int32_t) k ); }
    for ( int b = 0; b < frac; b++ )
    {
        int carry = 0;
        for ( int32_t k = fn - 1; k >= 0; k-- )
        {
            const int d = fd[k] * 2 + carry;
            fd[k] = (char) ( d % 10 );
            carry = d / 10;
        }
    }
    for ( int32_t k = 0; k < fn; k++ )
    {
        if ( fd[k] != 0 ) { return false; }
    }
    return true;
}

inline bool TableTextFormScalar( const TableTextFormNode & n, const TableFieldInfo * f, std::string & out, const char ** why, const std::string & path, tableTextFormSpans * spans, TableTextFormReferences & refs )
{
    if ( f->text_list != 0 )
    {
        if ( f->text_list == 2 && n.kind == 'z' )
        {
            out += "null";
            tableTextFormCanon( spans, path, "null" );
            return true;
        }
        if ( n.kind != '"' )
        {
            *why = "text_kind_mismatch";
            return false;
        }
        const TableFieldInfo * val = &f->table->fields[0];
        if ( !val->unbounded && val->array_bound != 0 && (int64_t) n.text.size() > val->array_bound )
        {
            *why = "text_bound";
            return false;
        }
        TableTextFormJsonString( out, n.text );
        tableTextFormCanon( spans, path, n.text );
        return true;
    }
    if ( f->optional && n.kind == 'z' )
    {
        out += "null";
        tableTextFormCanon( spans, path, "null" );
        return true;
    }
    if ( f->is_array && f->array_bound == 0 && strncmp( f->type_name, "map[", 4 ) == 0 )
    {
        if ( n.kind != '(' )
        {
            *why = "text_kind_mismatch";
            return false;
        }
        const TableFieldInfo * key = &f->table->fields[0];
        const TableFieldInfo * value = &f->table->fields[1];
        out += '{';
        std::vector<std::string> seen;
        for ( size_t i = 0; i < n.items.size(); i++ )
        {
            const TableTextFormNode & pair = n.items[i];
            const std::string pp = tableTextFormIndex( path, i );
            tableTextFormMark( spans, pp, pair );
            if ( pair.kind != '(' || pair.items.size() != 2 )
            {
                *why = "text_kind_mismatch";
                return false;
            }
            tableTextFormMark( spans, tableTextFormIndex( pp, 0 ), pair.items[0] );
            if ( i > 0 ) { out += ','; }
            std::string resolved_key;
            if ( key->kind == 12 )
            {
                if ( pair.items[0].kind != '"' )
                {
                    *why = "text_kind_mismatch";
                    return false;
                }
                if ( !key->unbounded && key->array_bound != 0 && (int64_t) pair.items[0].text.size() > key->array_bound )
                {
                    *why = "text_bound";
                    return false;
                }
                resolved_key = pair.items[0].text;
            }
            else
            {
                if ( pair.items[0].kind != '0' || !TableJsonKindInteger( key->kind ) )
                {
                    *why = "text_kind_mismatch";
                    return false;
                }
                if ( !tableTextFormInteger( pair.items[0].text, resolved_key, why ) ) { return false; }
                const TableJsonInteger number = TableJsonInterpretExact( resolved_key.c_str(), (int32_t) resolved_key.size() );
                bool moved = false;
                (void) TableJsonIntegerInDomain( number, key->kind >= 2 && key->kind <= 5, (int32_t) key->elem_size, moved );
                if ( number.saturated || moved )
                {
                    *why = "text_bound";
                    return false;
                }
            }
            tableTextFormCanon( spans, tableTextFormIndex( pp, 0 ), key->kind == 12 ? resolved_key : tableTextFormCanonDecimal( pair.items[0].text ) );
            TableTextFormJsonString( out, resolved_key );
            out += ':';
            for ( size_t k = 0; k < seen.size(); k++ )
            {
                if ( seen[k] == resolved_key )
                {
                    *why = "text_duplicate_key";
                    return false;
                }
            }
            seen.push_back( resolved_key );
            if ( !TableTextFormField( pair.items[1], value, out, why, tableTextFormIndex( pp, 1 ), spans, refs ) ) { return false; }
        }
        out += '}';
        return true;
    }
    if ( f->is_array && f->array_bound == 0 )
    {
        if ( n.kind != '(' )
        {
            *why = "text_kind_mismatch";
            return false;
        }
        TableFieldInfo element = *f;
        element.is_array = false;
        element.optional = false;
        out += '[';
        for ( size_t i = 0; i < n.items.size(); i++ )
        {
            if ( i > 0 ) { out += ','; }
            const std::string ip = tableTextFormIndex( path, i );
            tableTextFormMark( spans, ip, n.items[i] );
            if ( !TableTextFormScalar( n.items[i], &element, out, why, ip, spans, refs ) ) { return false; }
        }
        out += ']';
        return true;
    }
    if ( f->key_name != NULL )
    {
        if ( n.kind != '(' || ( n.items.size() % 2 ) != 0 )
        {
            *why = "text_kind_mismatch";
            return false;
        }
        TableFieldInfo element = *f;
        element.key_name = NULL;
        element.is_array = false;
        element.array_bound = 0;
        element.optional = false;
        out += '{';
        std::vector<int32_t> seen;
        for ( size_t i = 0; i < n.items.size(); i += 2 )
        {
            if ( i > 0 ) { out += ','; }
            const TableTextFormNode & key = n.items[i];
            if ( !TableTextFormKeyNode( key ) )
            {
                *why = "text_syntax";
                return false;
            }
            int32_t slot = -1;
            for ( int32_t s = 1; s <= f->array_bound; s++ )
            {
                const char * name = f->key_name( (uint64_t) s );
                if ( name != NULL && key.text == name )
                {
                    slot = s;
                    break;
                }
            }
            if ( slot < 0 )
            {
                *why = "text_unknown_key";
                return false;
            }
            for ( size_t k = 0; k < seen.size(); k++ )
            {
                if ( seen[k] == slot )
                {
                    *why = "text_duplicate_key";
                    return false;
                }
            }
            seen.push_back( slot );
            const std::string sp = tableTextFormJoin( path, key.text );
            tableTextFormMark( spans, sp, key );
            tableTextFormMark( spans, sp, n.items[i + 1] );
            TableTextFormJsonString( out, key.text );
            out += ':';
            if ( !TableTextFormScalar( n.items[i + 1], &element, out, why, sp, spans, refs ) ) { return false; }
        }
        out += '}';
        return true;
    }
    if ( f->arms != NULL )
    {
        if ( n.kind != '(' || ( n.items.size() % 2 ) != 0 )
        {
            *why = "text_kind_mismatch";
            return false;
        }
        out += '{';
        std::vector<int64_t> seen;
        for ( size_t i = 0; i < n.items.size(); i += 2 )
        {
            if ( i > 0 ) { out += ','; }
            const TableTextFormNode & key = n.items[i];
            if ( !TableTextFormKeyNode( key ) )
            {
                *why = "text_syntax";
                return false;
            }
            if ( !key.text.empty() && key.text[0] == '&' )
            {
                *why = "text_reference";
                return false;
            }
            int64_t tag = 0;
            for ( int64_t t = 1; t <= f->enum_max; t++ )
            {
                if ( strcmp( f->enum_name( (uint64_t) t ), key.text.c_str() ) == 0 )
                {
                    tag = t;
                    break;
                }
            }
            if ( tag == 0 )
            {
                *why = "text_unknown_key";
                return false;
            }
            for ( size_t k = 0; k < seen.size(); k++ )
            {
                if ( seen[k] == tag )
                {
                    *why = "text_duplicate_key";
                    return false;
                }
            }
            // A UNION HOLDS ONE ARM (docs/SPEC-TABLES.md §16.9.2, Go
            // internal/codegen/gotable/textform.go union): two different arms
            // is the wrong shape, and the same arm twice is a repeated.
            if ( !seen.empty() )
            {
                *why = "text_kind_mismatch";
                return false;
            }
            seen.push_back( tag );
            const std::string ap = tableTextFormJoin( path, key.text );
            tableTextFormMark( spans, ap, key );
            tableTextFormMark( spans, ap, n.items[i + 1] );
            TableTextFormJsonString( out, key.text );
            out += ':';
            const TableUnionArmInfo & arm = f->arms()->arms[tag];
            if ( arm.field != NULL )
            {
                if ( !TableTextFormField( n.items[i + 1], arm.field, out, why, ap, spans, refs ) ) { return false; }
            }
            else if ( arm.table != NULL )
            {
                if ( !TableTextFormRecord( n.items[i + 1], arm.table, out, why, ap, spans, refs ) ) { return false; }
            }
            else
            {
                if ( n.items[i + 1].kind != 'z' )
                {
                    *why = "text_kind_mismatch";
                    return false;
                }
                out += "null";
                tableTextFormCanon( spans, ap, "null" );
            }
        }
        out += '}';
        return true;
    }
    if ( f->kind == 17 )
    {
        if ( n.kind == 'z' )
        {
            out += "null";
            tableTextFormCanon( spans, path, "null" );
            return true;
        }
        if ( f->table == NULL )
        {
            if ( n.kind != '"' )
            {
                *why = "text_kind_mismatch";
                return false;
            }
            TableTextFormJsonString( out, n.text );
            tableTextFormCanon( spans, path, n.text );
            return true;
        }
        return TableTextFormRecord( n, f->table, out, why, path, spans, refs, true );
    }
    if ( f->kind == 13 ) { return TableTextFormRecord( n, f->table, out, why, path, spans, refs ); }
    if ( f->variant_id != NULL )
    {
        if ( !TableTextFormKeyNode( n ) )
        {
            *why = "text_kind_mismatch";
            return false;
        }
        for ( int64_t v = 0; v <= f->enum_max; v++ )
        {
            const char * name = f->enum_name( (uint64_t) v );
            if ( name != NULL && n.text == name )
            {
                TableTextFormJsonString( out, n.text );
                tableTextFormCanon( spans, path, n.text );
                return true;
            }
        }
        *why = "text_unknown_variant";
        return false;
    }
    if ( f->enum_name != NULL )
    {
        if ( n.kind != '(' )
        {
            *why = "text_kind_mismatch";
            return false;
        }
        out += '[';
        std::vector<std::string> seen;
        for ( size_t i = 0; i < n.items.size(); i++ )
        {
            tableTextFormMark( spans, tableTextFormIndex( path, i ), n.items[i] );
            tableTextFormCanon( spans, tableTextFormIndex( path, i ), n.items[i].text );
            if ( !TableTextFormKeyNode( n.items[i] ) )
            {
                *why = "text_kind_mismatch";
                return false;
            }
            bool found = false;
            for ( int64_t b = 0; b <= f->enum_max; b++ )
            {
                const char * name = f->enum_name( (uint64_t) b );
                if ( name != NULL && n.items[i].text == name )
                {
                    found = true;
                    break;
                }
            }
            if ( !found )
            {
                *why = "text_unknown_variant";
                return false;
            }
            for ( size_t k = 0; k < seen.size(); k++ )
            {
                if ( seen[k] == n.items[i].text )
                {
                    *why = "text_duplicate_key";
                    return false;
                }
            }
            seen.push_back( n.items[i].text );
            if ( i > 0 ) { out += ','; }
            TableTextFormJsonString( out, n.items[i].text );
        }
        out += ']';
        return true;
    }
    if ( f->kind == 36 )
    {
        if ( n.kind != '"' )
        {
            *why = "text_kind_mismatch";
            return false;
        }
        int64_t nanos = 0;
        if ( !tableTextFormTimestampParse( n.text, &nanos ) )
        {
            *why = "text_timestamp";
            return false;
        }
        TableTextFormJsonString( out, n.text );
        tableTextFormCanon( spans, path, std::to_string( (long long) nanos ) );
        return true;
    }
    if ( f->kind == 12 )
    {
        if ( n.kind != '"' )
        {
            *why = "text_kind_mismatch";
            return false;
        }
        int64_t size = (int64_t) n.text.size();
        if ( !f->unbounded && f->array_bound != 0 && size > f->array_bound )
        {
            *why = "text_bound";
            return false;
        }
        TableTextFormJsonString( out, n.text );
        tableTextFormCanon( spans, path, n.text );
        return true;
    }
    if ( f->kind == 1 )
    {
        if ( n.kind == 't' )
        {
            out += "true";
            tableTextFormCanon( spans, path, "true" );
            return true;
        }
        if ( n.kind == 'f' )
        {
            out += "false";
            tableTextFormCanon( spans, path, "false" );
            return true;
        }
        *why = "text_kind_mismatch";
        return false;
    }
    if ( n.kind != '0' )
    {
        *why = "text_kind_mismatch";
        return false;
    }
    if ( TableJsonKindInteger( f->kind ) )
    {
        std::string integer;
        if ( !tableTextFormInteger( n.text, integer, why ) ) { return false; }
        tableTextFormCanon( spans, path, tableTextFormCanonDecimal( n.text ) );
        if ( TableJsonKindWideText( f ) ) { TableTextFormJsonString( out, integer ); }
        else
        {
            out += integer;
        }
        return true;
    }
    // THE RANGE IS HELD AT FLOAT32 (docs/SPEC-TABLES.md §3.3): a float32
    // token is narrowed to float32 before its ends are tested, the value
    // the JSON read lands, so a text this test passes reads back.
    double d = f->kind == 10 ? (double) TableJsonStrtof( n.text.c_str() ) : TableJsonStrtod( n.text.c_str() );
    if ( f->has_range )
    {
        if ( d < f->range_min || d > f->range_max )
        {
            *why = "text_bound";
            return false;
        }
    }
    // A FIXED-POINT TOKEN IS EXACT (docs/SPEC-TABLES.md §16.9.2, Go
    // internal/codegen/gotable/textform.go integer): scaled by 2^F it must be
    // an integer, so 0.1 is text_kind_mismatch and never a out_of_range raw unit.
    if ( f->frac_bits != 0 && !tableTextFormFixedExact( n.text, f->frac_bits ) )
    {
        *why = "text_kind_mismatch";
        return false;
    }
    // THE TYPED CANON (docs/SPEC-TABLES.md §16.9.3, Go
    // internal/codegen/gotable/textform.go float and integer): a float kind
    // answers its landed bit pattern, every integral and fixed kind the token's
    // exact decimal value.
    if ( f->kind == 10 || f->kind == 11 ) { tableTextFormCanon( spans, path, tableTextFormCanonFloat( n.text, f->kind == 11 ) ); }
    else
    {
        tableTextFormCanon( spans, path, tableTextFormCanonDecimal( n.text ) );
    }
    if ( TableJsonKindWideText( f ) ) { TableTextFormJsonString( out, n.text ); }
    else
    {
        out += n.text;
    }
    return true;
}

inline bool TableTextFormField( const TableTextFormNode & n, const TableFieldInfo * f, std::string & out, const char ** why, const std::string & path, tableTextFormSpans * spans, TableTextFormReferences & refs )
{
    tableTextFormMark( spans, path, n );
    if ( f->optional && n.kind == 'z' )
    {
        out += "null";
        tableTextFormCanon( spans, path, "null" );
        return true;
    }
    if ( f->is_array )
    {
        if ( f->kind == 6 && strcmp( f->type_name, "bytes" ) == 0 )
        {
            if ( n.kind != '"' )
            {
                *why = "text_kind_mismatch";
                return false;
            }
            int64_t dec = 0;
            if ( !TableB64Valid( n.text.c_str(), (int64_t) n.text.size(), dec ) )
            {
                *why = "text_encoding";
                return false;
            }
            if ( f->array_bound != 0 && dec > f->array_bound )
            {
                *why = "text_bound";
                return false;
            }
            TableTextFormJsonString( out, n.text );
            tableTextFormCanon( spans, path, n.text );
            return true;
        }
        if ( f->text_list != 0 )
        {
            if ( n.kind != '(' )
            {
                *why = "text_kind_mismatch";
                return false;
            }
            if ( !f->unbounded_container && n.items.size() > (size_t) f->array_bound )
            {
                *why = "text_bound";
                return false;
            }
            out += '[';
            int64_t spent = 0;
            for ( size_t i = 0; i < n.items.size(); i++ )
            {
                if ( i > 0 ) { out += ','; }
                const std::string ip = tableTextFormIndex( path, i );
                tableTextFormMark( spans, ip, n.items[i] );
                if ( !TableTextFormScalar( n.items[i], f, out, why, ip, spans, refs ) ) { return false; }
                if ( n.items[i].kind == '"' )
                {
                    spent += (int64_t) n.items[i].text.size();
                    if ( f->text_total > 0 && spent > f->text_total )
                    {
                        *why = "text_bound";
                        return false;
                    }
                }
            }
            out += ']';
            return true;
        }
        if ( f->array_bound != 0 && f->key_name == NULL )
        {
            if ( n.kind != '(' )
            {
                *why = "text_kind_mismatch";
                return false;
            }
            if ( !f->counted && n.items.size() != (size_t) f->array_bound )
            {
                *why = "text_bound";
                return false;
            }
            if ( f->counted && n.items.size() > (size_t) f->array_bound )
            {
                *why = "text_bound";
                return false;
            }
            out += '[';
            for ( size_t i = 0; i < n.items.size(); i++ )
            {
                if ( i > 0 ) { out += ','; }
                const std::string ip = tableTextFormIndex( path, i );
                tableTextFormMark( spans, ip, n.items[i] );
                if ( !TableTextFormScalar( n.items[i], f, out, why, ip, spans, refs ) ) { return false; }
            }
            out += ']';
            return true;
        }
    }
    return TableTextFormScalar( n, f, out, why, path, spans, refs );
}

inline bool tableTextFormGuard( const char * guard, const TableTextFormNode & rec, const TableTypeInfo * info, const std::vector<int32_t> & seen_idx, const std::vector<size_t> & seen_val )
{
    if ( guard == NULL || guard[0] == 0 ) { return true; }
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
        const std::string name( start, (size_t) ( p - start ) );
        bool val = false;
        for ( int32_t j = 0; j < info->num_fields; j++ )
        {
            if ( name == info->fields[j].name )
            {
                for ( size_t k = 0; k < seen_idx.size(); k++ )
                {
                    if ( seen_idx[k] == j )
                    {
                        const TableTextFormNode & vn = rec.items[seen_val[k]];
                        val = ( vn.kind == 't' );
                        break;
                    }
                }
                break;
            }
        }
        if ( val != want ) { return false; }
    }
}

inline bool TableTextFormRecord( const TableTextFormNode & n, const TableTypeInfo * info, std::string & out, const char ** why, const std::string & path, tableTextFormSpans * spans, TableTextFormReferences & refs, bool pointer )
{
    tableTextFormMark( spans, path, n );
    if ( n.kind != '(' || ( n.items.size() % 2 ) != 0 )
    {
        *why = "text_kind_mismatch";
        return false;
    }
    // The FIRST quoted key at a POINTER site is the one sharing construct
    // (§16.7/§16.9.2). A definition stays open across the complete descent:
    // encountering its label before this record closes is a cycle.
    size_t first = 0;
    size_t definition = refs.labels.size();
    bool labeled = false;
    if ( pointer && !n.items.empty() && n.items[0].kind == '"' && n.items[0].text == "&node" )
    {
        const TableTextFormNode & label = n.items[1];
        if ( label.kind != '0' || label.text.empty() || label.text[0] < '1' || label.text[0] > '9' )
        {
            *why = "text_reference";
            return false;
        }
        for ( size_t i = 0; i < label.text.size(); i++ )
        {
            if ( label.text[i] < '0' || label.text[i] > '9' )
            {
                *why = "text_reference";
                return false;
            }
        }
        size_t found = 0;
        while ( found < refs.labels.size() && refs.labels[found].label != label.text ) { found++; }
        if ( n.items.size() == 2 )
        {
            if ( found == refs.labels.size() || !refs.labels[found].done || refs.labels[found].info != info )
            {
                *why = "text_reference";
                return false;
            }
            out += "{\"&node\":" + std::to_string( (unsigned long long) found + 1 ) + "}";
            return true;
        }
        if ( found != refs.labels.size() )
        {
            *why = "text_reference";
            return false;
        }
        TableTextFormLabel entry;
        entry.label = label.text;
        entry.info = info;
        entry.done = false;
        refs.labels.push_back( entry );
        first = 2;
        labeled = true;
    }
    // A pointer always carries its pointee's object, including when that
    // table has a json_array spelling at its root (the JSON pointer reader).
    const bool array_root = !pointer && info->json_array && info->num_fields == 1;
    if ( !array_root ) { out += '{'; }
    bool wrote = labeled;
    if ( labeled ) { out += "\"&node\":" + std::to_string( (unsigned long long) definition + 1 ); }
    std::vector<int32_t> seen;
    std::vector<size_t> seen_val;
    for ( size_t i = first; i < n.items.size(); i += 2 )
    {
        const TableTextFormNode & key = n.items[i];
        if ( !TableTextFormKeyNode( key ) )
        {
            *why = "text_syntax";
            return false;
        }
        if ( !key.text.empty() && key.text[0] == '&' )
        {
            *why = "text_reference";
            return false;
        }
        int32_t found = -1;
        for ( int32_t j = 0; j < info->num_fields; j++ )
        {
            if ( key.text == info->fields[j].json )
            {
                found = j;
                break;
            }
        }
        if ( found < 0 )
        {
            *why = "text_unknown_key";
            return false;
        }
        for ( size_t k = 0; k < seen.size(); k++ )
        {
            if ( seen[k] == found )
            {
                *why = "text_duplicate_key";
                return false;
            }
        }
        seen.push_back( found );
        seen_val.push_back( i + 1 );
        const std::string fp = tableTextFormJoin( path, info->fields[found].json );
        tableTextFormMark( spans, fp, key );
        if ( !array_root )
        {
            if ( wrote ) { out += ','; }
            TableTextFormJsonString( out, info->fields[found].json );
            out += ':';
        }
        if ( !TableTextFormField( n.items[i + 1], &info->fields[found], out, why, fp, spans, refs ) ) { return false; }
        wrote = true;
    }
    if ( array_root && !wrote )
    {
        out += "[]";
    }
    for ( int32_t j = 0; j < info->num_fields; j++ )
    {
        const TableFieldInfo * f = &info->fields[j];
        const bool active = tableTextFormGuard( f->guard, n, info, seen, seen_val );
        bool is_seen = false;
        for ( size_t k = 0; k < seen.size(); k++ )
        {
            if ( seen[k] == j )
            {
                is_seen = true;
                break;
            }
        }
        if ( is_seen && !active )
        {
            *why = "text_inactive_field";
            return false;
        }
        if ( !is_seen && active && f->required )
        {
            *why = "text_missing_required";
            return false;
        }
    }
    if ( !array_root ) { out += '}'; }
    if ( labeled ) { refs.labels[definition].done = true; }
    return true;
}

// tableTextFormParse is the read half of the document: parse, resolve and
// write the canonical JSON, optionally recording every value's source span
// (docs/SPEC-TABLES.md §16.9.1, §16.9.2, §16.9.3).
inline bool tableTextFormParse( const char * text, int64_t bytes, const TableTypeInfo * info, std::string & out, const char ** why, tableTextFormSpans * spans )
{
    *why = NULL;
    TableTextFormReader r;
    r.s = text;
    r.n = bytes;
    r.i = 0;
    r.why = why;
    r.gap();
    TableTextFormNode root;
    if ( !r.value( root, 0 ) ) { return false; }
    if ( !r.gap() ) { return false; }
    if ( r.i != r.n )
    {
        *why = "text_syntax";
        return false;
    }
    TableTextFormReferences refs;
    if ( !TableTextFormRecord( root, info, out, why, std::string(), spans, refs ) ) { return false; }
    return true;
}

// TableTextFormToJson parses one strict document and writes the canonical
// JSON of the same value (docs/SPEC-TABLES.md §16.9.1, §16.9.2). A refusal
// names itself in *why (§16.9.4).
inline bool TableTextFormToJson( const char * text, int64_t bytes, const TableTypeInfo * info, std::string & out, const char ** why )
{
    return tableTextFormParse( text, bytes, info, out, why, NULL );
}

// tableTextFormApply splices the edits by ORIGINAL byte span, so an earlier
// replacement's new length never moves a later one (docs/SPEC-TABLES.md
// §16.9.3).
struct tableTextFormSplice
{
    int64_t start;
    int64_t end;
    std::string text;
    std::string path;
    std::string canon; // the ORIGINAL value's typed canon (§16.9.3)
};

inline std::string tableTextFormApply( const std::string & src, const std::vector<tableTextFormSplice> & splices )
{
    std::string out;
    size_t at = 0;
    for ( size_t i = 0; i < splices.size(); i++ )
    {
        out.append( src, at, (size_t) ( splices[i].start - (int64_t) at ) );
        out += splices[i].text;
        at = (size_t) splices[i].end;
    }
    out.append( src, at, std::string::npos );
    return out;
}

// tableTextFormEditText is the document writer's edit (§16.9.3): resolve the
// source, replace the named scalars' token spans only, re-read the result
// under the same schema, and keep the old spelling where the edit's value is a
// semantic no-op. A refusal leaves the old document untouched.
inline bool tableTextFormEditText( const std::string & document, const TableTypeInfo * info, const TableTextFormEdit * edits, int64_t count, std::string & edited, std::string & json, const char ** why )
{
    *why = NULL;
    tableTextFormSpans original;
    std::string originalJson;
    if ( !tableTextFormParse( document.data(), (int64_t) document.size(), info, originalJson, why, &original ) ) { return false; }
    std::vector<tableTextFormSplice> splices;
    for ( int64_t e = 0; e < count; e++ )
    {
        if ( edits[e].path == NULL || edits[e].text == NULL )
        {
            *why = "text_edit_conflict";
            return false;
        }
        const tableTextFormSpan * span = original.find( edits[e].path );
        if ( span == NULL || span->kind == '(' )
        {
            *why = "text_edit_conflict";
            return false;
        }
        TableTextFormReader r;
        r.s = edits[e].text;
        r.n = (int64_t) strlen( edits[e].text );
        r.i = 0;
        r.why = why;
        r.gap();
        TableTextFormNode value;
        if ( !r.value( value, 0 ) ) { return false; }
        r.gap();
        if ( value.kind == '(' || r.i != r.n )
        {
            *why = "text_edit_conflict";
            return false;
        }
        tableTextFormSplice splice;
        splice.start = span->start;
        splice.end = span->end;
        splice.text = edits[e].text;
        splice.path = edits[e].path;
        splice.canon = span->canon;
        splices.push_back( splice );
    }
    for ( size_t i = 1; i < splices.size(); i++ )
    {
        tableTextFormSplice hold = splices[i];
        size_t j = i;
        while ( j > 0 && splices[j - 1].start > hold.start )
        {
            splices[j] = splices[j - 1];
            j--;
        }
        splices[j] = hold;
    }
    for ( size_t i = 1; i < splices.size(); i++ )
    {
        if ( splices[i].start < splices[i - 1].end )
        {
            *why = "text_edit_conflict";
            return false;
        }
    }
    // Validate the whole edit first; a refusal leaves the old pair untouched.
    std::string allJson;
    const std::string all = tableTextFormApply( document, splices );
    if ( !tableTextFormParse( all.data(), (int64_t) all.size(), info, allJson, why, NULL ) ) { return false; }
    // A semantic no-op retains the old spelling (§16.9.3, Go
    // internal/codegen/gotable/textform.go tableTextFormEdit): compare the
    // LANDED value at the edited path, so a float32 that rounds the candidate
    // back to the old bit pattern and a fixed or integer spelling of the same
    // exact value both keep their bytes.
    std::vector<tableTextFormSplice> kept;
    for ( size_t i = 0; i < splices.size(); i++ )
    {
        std::vector<tableTextFormSplice> one( 1, splices[i] );
        const std::string candidate = tableTextFormApply( document, one );
        std::string candidateJson;
        tableTextFormSpans candidateSpans;
        if ( !tableTextFormParse( candidate.data(), (int64_t) candidate.size(), info, candidateJson, why, &candidateSpans ) ) { return false; }
        const tableTextFormSpan * after = candidateSpans.find( splices[i].path );
        if ( after == NULL || after->canon != splices[i].canon ) { kept.push_back( splices[i] ); }
    }
    edited = tableTextFormApply( document, kept );
    if ( !tableTextFormParse( edited.data(), (int64_t) edited.size(), info, json, why, NULL ) ) { return false; }
    return true;
}

// ---- hand-editable text form: end ----
`

// emitTextFormDeclarations puts one member's §16.9 read, write and edit on
// the header's text-form surface (docs/SPEC-TABLES.md §16.9.3). The document
// is the source bytes and their length: Load with a document retains those
// bytes, Save writes them back unchanged, and Edit replaces scalar token spans
// only. The header stays C-like — no std:: spelling — so the document is a
// (pointer, length) pair the caller keeps alive.
func (g *tableGen) emitTextFormDeclarations(st *ir.Struct) {
	if st.IsMapEntry() {
		return
	}
	if g.isVar(st.Name) {
		g.pf("// %sLoadTextForm reads one %s from the hand-editable text form\n", st.Name, st.Name)
		g.pf("// (docs/SPEC-TABLES.md §16.9): the strict s-expression document, resolved\n")
		g.pf("// against the field kinds and landed through the JSON walk. A refusal\n")
		g.pf("// names itself in *refusal (§16.9.4).\n")
		g.pf("bool %sLoadTextForm( const char * text, int64_t bytes, %sBuilder & builder, const char ** refusal );\n\n", st.Name, st.Name)
	} else {
		g.pf("// %sLoadTextForm reads one %s from the hand-editable text form\n", st.Name, st.Name)
		g.pf("// (docs/SPEC-TABLES.md §16.9): the strict s-expression document, resolved\n")
		g.pf("// against the field kinds and landed through the JSON walk. A refusal\n")
		g.pf("// names itself in *refusal (§16.9.4).\n")
		g.pf("bool %sLoadTextForm( const char * text, int64_t bytes, %s & value, const char ** refusal );\n\n", st.Name, st.Name)
	}
	g.pf("// %sLoadTextForm with the DOCUMENT retains the source bytes (§16.9.3):\n", st.Name)
	g.pf("// *document and *document_bytes are the caller's own text, so a read then\n")
	g.pf("// %sSaveTextForm with no edit is the input byte for byte.\n", st.Name)
	if g.isVar(st.Name) {
		g.pf("bool %sLoadTextForm( const char * text, int64_t bytes, const char ** document, int64_t * document_bytes, %sBuilder & builder, const char ** refusal );\n\n", st.Name, st.Name)
	} else {
		g.pf("bool %sLoadTextForm( const char * text, int64_t bytes, const char ** document, int64_t * document_bytes, %s & value, const char ** refusal );\n\n", st.Name, st.Name)
	}
	g.pf("// %sSaveTextForm writes the document a Load or Edit returned\n", st.Name)
	g.pf("// (docs/SPEC-TABLES.md §16.9.3): the retained bytes, so a read then a\n")
	g.pf("// write with no edit is the input byte for byte. It answers the byte\n")
	g.pf("// count, or -1 when capacity cannot hold the document.\n")
	g.pf("int64_t %sSaveTextForm( const char * document, int64_t document_bytes, char * buffer, int64_t capacity );\n\n", st.Name)
	g.pf("// %sEditTextForm replaces existing scalar values (§16.9.3): each edit's\n", st.Name)
	g.pf("// token span and nothing else, all spans taken from the original document,\n")
	g.pf("// a semantic no-op keeping the old spelling. On success *edited_bytes is\n")
	g.pf("// the edited document's length; a short buffer answers false with\n")
	g.pf("// *edited_bytes set to what it needs. A refusal names itself in *refusal\n")
	g.pf("// and leaves the old document untouched.\n")
	if g.isVar(st.Name) {
		g.pf("bool %sEditTextForm( const char * document, int64_t document_bytes, const TableTextFormEdit * edits, int64_t count, char * buffer, int64_t capacity, int64_t * edited_bytes, %sBuilder & builder, const char ** refusal );\n\n", st.Name, st.Name)
	} else {
		g.pf("bool %sEditTextForm( const char * document, int64_t document_bytes, const TableTextFormEdit * edits, int64_t count, char * buffer, int64_t capacity, int64_t * edited_bytes, %s & value, const char ** refusal );\n\n", st.Name, st.Name)
	}
}

// emitTextFormDefinitions is the same member's definition: parse and resolve
// (TableTextFormToJson, §16.9.1/§16.9.2), then land the canonical JSON with
// the walk §16 already emits. A nonzero counter in that walk is refused, never
// trusted (§16.9.4): every clamp, skip and last-win was refused upstream.
// The write and edit are §16.9.3's: the retained source, and one scalar's
// token span changed at a time.
func (g *tableGen) emitTextFormDefinitions(st *ir.Struct) {
	if st.IsMapEntry() {
		return
	}
	loadDoc := func(storage string) {
		g.pf("    if ( !%sLoadTextForm( text, bytes, %s, refusal ) ) { return false; }\n", st.Name, storage)
		g.pf("    if ( document != NULL ) { *document = text; }\n")
		g.pf("    if ( document_bytes != NULL ) { *document_bytes = bytes; }\n")
		g.pf("    return true;\n}\n\n")
	}
	if g.isVar(st.Name) {
		g.pf("bool %sLoadTextForm( const char * text, int64_t bytes, %sBuilder & builder, const char ** refusal )\n{\n", st.Name, st.Name)
		g.pf("    std::string json;\n")
		g.pf("    if ( !TableTextFormToJson( text, bytes, %sTableType(), json, refusal ) ) { return false; }\n", st.Name)
		g.pf("    TableReport report;\n")
		g.pf("    if ( !%sFromJson( builder, json.data(), (int64_t) json.size(), &report ) || report.damaged || report.unknown != 0 || report.refused )\n", st.Name)
		g.pf("    {\n        *refusal = report.refuse_reason == TableRefuseReason::out_of_range ? \"text_bound\" : \"text_kind_mismatch\";\n        return false;\n    }\n")
		g.pf("    return true;\n}\n\n")
		g.pf("bool %sLoadTextForm( const char * text, int64_t bytes, const char ** document, int64_t * document_bytes, %sBuilder & builder, const char ** refusal )\n{\n", st.Name, st.Name)
		loadDoc("builder")
		g.pf("int64_t %sSaveTextForm( const char * document, int64_t document_bytes, char * buffer, int64_t capacity )\n{\n", st.Name)
		saveBody(g, st)
		g.pf("bool %sEditTextForm( const char * document, int64_t document_bytes, const TableTextFormEdit * edits, int64_t count, char * buffer, int64_t capacity, int64_t * edited_bytes, %sBuilder & builder, const char ** refusal )\n{\n", st.Name, st.Name)
		g.pf("    std::string edited;\n    std::string json;\n")
		g.pf("    if ( !tableTextFormEditText( std::string( document, (size_t) document_bytes ), %sTableType(), edits, count, edited, json, refusal ) ) { return false; }\n", st.Name)
		g.pf("    if ( edited_bytes != NULL ) { *edited_bytes = (int64_t) edited.size(); }\n")
		g.pf("    if ( buffer == NULL || capacity < (int64_t) edited.size() ) { return false; }\n")
		g.pf("    if ( !edited.empty() ) { memcpy( buffer, edited.data(), edited.size() ); }\n")
		g.pf("    TableReport report;\n")
		g.pf("    if ( !%sFromJson( builder, json.data(), (int64_t) json.size(), &report ) || report.damaged || report.unknown != 0 || report.refused )\n", st.Name)
		g.pf("    {\n        *refusal = report.refuse_reason == TableRefuseReason::out_of_range ? \"text_bound\" : \"text_kind_mismatch\";\n        return false;\n    }\n")
		g.pf("    return true;\n}\n\n")
		return
	}
	g.pf("bool %sLoadTextForm( const char * text, int64_t bytes, %s & value, const char ** refusal )\n{\n", st.Name, st.Name)
	g.pf("    std::string json;\n")
	g.pf("    if ( !TableTextFormToJson( text, bytes, %sTableType(), json, refusal ) ) { return false; }\n", st.Name)
	g.pf("    TableReport report;\n")
	g.pf("    if ( !%sFromJson( value, json.data(), (int64_t) json.size(), &report ) || report.damaged || report.unknown != 0 || report.refused )\n", st.Name)
	g.pf("    {\n        *refusal = report.refuse_reason == TableRefuseReason::out_of_range ? \"text_bound\" : \"text_kind_mismatch\";\n        return false;\n    }\n")
	g.pf("    return true;\n}\n\n")
	g.pf("bool %sLoadTextForm( const char * text, int64_t bytes, const char ** document, int64_t * document_bytes, %s & value, const char ** refusal )\n{\n", st.Name, st.Name)
	loadDoc("value")
	g.pf("int64_t %sSaveTextForm( const char * document, int64_t document_bytes, char * buffer, int64_t capacity )\n{\n", st.Name)
	saveBody(g, st)
	g.pf("bool %sEditTextForm( const char * document, int64_t document_bytes, const TableTextFormEdit * edits, int64_t count, char * buffer, int64_t capacity, int64_t * edited_bytes, %s & value, const char ** refusal )\n{\n", st.Name, st.Name)
	g.pf("    std::string edited;\n    std::string json;\n")
	g.pf("    if ( !tableTextFormEditText( std::string( document, (size_t) document_bytes ), %sTableType(), edits, count, edited, json, refusal ) ) { return false; }\n", st.Name)
	g.pf("    if ( edited_bytes != NULL ) { *edited_bytes = (int64_t) edited.size(); }\n")
	g.pf("    if ( buffer == NULL || capacity < (int64_t) edited.size() ) { return false; }\n")
	g.pf("    if ( !edited.empty() ) { memcpy( buffer, edited.data(), edited.size() ); }\n")
	g.pf("    TableReport report;\n")
	g.pf("    if ( !%sFromJson( value, json.data(), (int64_t) json.size(), &report ) || report.damaged || report.unknown != 0 || report.refused )\n", st.Name)
	g.pf("    {\n        *refusal = report.refuse_reason == TableRefuseReason::out_of_range ? \"text_bound\" : \"text_kind_mismatch\";\n        return false;\n    }\n")
	g.pf("    return true;\n}\n\n")
}

// saveBody is the read-then-write identity (§16.9.3): the retained bytes and
// nothing else, or -1 when the caller's buffer cannot hold them.
func saveBody(g *tableGen, st *ir.Struct) {
	g.pf("    if ( document == NULL || document_bytes < 0 || buffer == NULL || capacity < document_bytes ) { return -1; }\n")
	g.pf("    if ( document_bytes > 0 ) { memcpy( buffer, document, (size_t) document_bytes ); }\n")
	g.pf("    return document_bytes;\n}\n\n")
}

// tableTextFormWalk wraps the §16.9 runtime in the package guard so a unity
// build that concatenates several Table.cpp files defines it once.
func tableTextFormWalk(pkg string, anyFloat bool) string {
	guard := strings.ToUpper(pkg) + "_SCHEMA_TABLE_TEXTFORM"
	return "#ifndef " + guard + "\n#define " + guard + "\n\nnamespace " + pkg + " {\n\n" +
		tableTextFormRuntimeFor(anyFloat) + "\n} // namespace " + pkg + "\n\n#endif // " + guard + "\n"
}

func tableTextFormRuntimeFor(anyFloat bool) string {
	if anyFloat {
		return tableTextFormRuntime
	}
	s := tableTextFormRuntime
	cutBetween := func(startMarker, endMarker, replacement string) {
		if strings.Count(s, startMarker) != 1 {
			panic("cpptable: text float start marker count != 1: " + startMarker)
		}
		i := strings.Index(s, startMarker)
		j := strings.Index(s[i:], endMarker)
		if j < 0 {
			panic("cpptable: text float end marker not found: " + endMarker)
		}
		s = s[:i] + replacement + s[i+j:]
	}
	// 1. tableTextFormCanonFloat
	cutBetween(
		"inline std::string tableTextFormCanonFloat( const std::string & token, bool wide )",
		"inline bool tableTextFormTimestampParse(",
		"",
	)
	// 2. TableTextFormScalar: use exact integer fixed-point & wide range checks
	cutBetween(
		"    // THE RANGE IS HELD AT FLOAT32 (docs/SPEC-TABLES.md §3.3):",
		"    if ( TableJsonKindWideText( f ) ) { TableTextFormJsonString( out, n.text ); }",
		`    // A FIXED-POINT TOKEN IS EXACT (docs/SPEC-TABLES.md §16.9.2, Go
    // internal/codegen/gotable/textform.go integer): scaled by 2^F it must be
    // an integer, so 0.1 is text_kind_mismatch and never a out_of_range raw unit.
    if ( f->frac_bits != 0 && !tableTextFormFixedExact( n.text, f->frac_bits ) )
    {
        *why = "text_kind_mismatch";
        return false;
    }
    if ( f->has_range && f->wide != NULL )
    {
        uint64_t wide_tmp[2] = { 0, 0 };
        TableReport wide_report = {};
        TableJsonIn wide_in = {};
        wide_in.report = &wide_report;
        TableJsonReadWide( wide_in, n.text.c_str(), (int32_t) n.text.size(), wide_tmp, f );
        if ( wide_report.refused )
        {
            *why = wide_report.refuse_reason == out_of_range ? "text_bound" : "text_kind_mismatch";
            return false;
        }
    }
    tableTextFormCanon( spans, path, tableTextFormCanonDecimal( n.text ) );
`,
	)
	return s
}
