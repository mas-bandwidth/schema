package schema.kotlin

/** SPEC §4–5. Position counts logical bits, even in a partial final byte. */
class WireRefusal(message: String) : IllegalArgumentException(message)

class BitReader(private val data: ByteArray) {
    var position = 0L
        private set
    private var failed = false
    private val end = data.size.toLong() * 8

    private fun refuse(reason: String): Nothing {
        failed = true
        throw WireRefusal(reason)
    }

    fun bits(width: Int): ULong {
        require(width in 1..64)
        if (failed || end - position < width) refuse("truncated bit field")
        var result = 0uL
        var used = 0
        while (used < width) {
            val offset = (position % 8).toInt()
            val take = minOf(width - used, 8 - offset)
            val byte = data[(position / 8).toInt()].toInt() and 255
            val part = (byte ushr offset) and ((1 shl take) - 1)
            result = result or (part.toULong() shl used)
            position += take
            used += take
        }
        return result
    }

    fun align() {
        val pad = ((8 - position % 8) % 8).toInt()
        if (failed || (pad > 0 && bits(pad) != 0uL)) refuse("invalid alignment")
    }

    fun bytes(count: Int): ByteArray {
        align()
        if (count < 0 || count > (end - position) / 8) refuse("truncated byte field")
        val first = (position / 8).toInt()
        position += count.toLong() * 8
        return data.copyOfRange(first, first + count)
    }

    fun finish() {
        align()
        if (position != end) refuse("trailing bytes")
    }

    /** SPEC-TABLES §3. The ten-byte case has just one remaining value bit. */
    fun varUInt(): ULong {
        align()
        var value = 0uL
        for (group in 0..9) {
            val byte = bits(8).toInt()
            if (group == 9 && byte > 1) refuse("LEB128 overflow")
            value = value or ((byte and 127).toULong() shl (7 * group))
            if (byte < 128) {
                if (group > 0 && byte == 0) refuse("non-minimal LEB128")
                return value
            }
        }
        refuse("unterminated LEB128")
    }
}

class BitWriter(capacityBytes: Int) {
    private val data = ByteArray(capacityBytes)
    var position = 0L
        private set
    private var failed = false

    private fun refuse(): Boolean {
        failed = true
        return false
    }

    fun bits(value: ULong, width: Int): Boolean {
        if (failed || width !in 1..64 || (width < 64 && value shr width != 0uL) ||
            width > data.size.toLong() * 8 - position) return refuse()
        var used = 0
        while (used < width) {
            val index = (position / 8).toInt()
            val offset = (position % 8).toInt()
            val take = minOf(width - used, 8 - offset)
            val part = (value shr used).toInt() and ((1 shl take) - 1)
            data[index] = (data[index].toInt() or (part shl offset)).toByte()
            position += take
            used += take
        }
        return true
    }

    fun align(): Boolean {
        val pad = ((8 - position % 8) % 8).toInt()
        return !failed && (pad == 0 || bits(0u, pad))
    }

    fun bytes(value: ByteArray): Boolean {
        if (!align() || value.size > data.size - position / 8) return refuse()
        value.copyInto(data, (position / 8).toInt())
        position += value.size.toLong() * 8
        return true
    }

    fun varUInt(value: ULong): Boolean {
        if (!align()) return false
        var remaining = value
        while (remaining >= 128uL) {
            if (!bits((remaining and 127uL) or 128uL, 8)) return false
            remaining = remaining shr 7
        }
        return bits(remaining, 8)
    }

    fun packet(): ByteArray? = if (failed) null else data.copyOf(((position + 7) / 8).toInt())
}
