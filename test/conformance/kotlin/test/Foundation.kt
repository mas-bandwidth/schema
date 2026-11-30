package schema.kotlin.tests

import schema.kotlin.*
import java.nio.file.Files
import java.nio.file.Path

private val wire = Path.of("testdata/wire")
private fun refused(block: () -> Unit) {
    try { block() } catch (_: WireRefusal) { return }
    error("expected wire refusal")
}

fun main() {
    val probes = listOf(9 to 511uL, 33 to 0x1ffffffffuL, 64 to 0xfedcba9876543210uL,
                        32 to 0xffffffffuL, 64 to ULong.MAX_VALUE)
    val pinned = Files.readAllBytes(wire.resolve("probebits.bin"))
    val length = Files.readString(wire.resolve("probebits.bits")).trim().toLong()
    val reader = BitReader(pinned)
    val writer = BitWriter(pinned.size)
    for ((width, value) in probes) {
        check(reader.bits(width) == value)
        check(writer.bits(value, width))
    }
    check(reader.position == length && writer.position == length)
    reader.finish()
    check(writer.packet()!!.contentEquals(pinned))
    for (case in listOf("exact", "trailing", "padding")) {
        val input = BitReader(Files.readAllBytes(wire.resolve("packet-end/$case.bin")))
        check(input.bits(3) == 3uL)
        if (case == "exact") input.finish() else refused { input.finish() }
    }
    val values = listOf(0uL, 127uL, 128uL, 16384uL, ULong.MAX_VALUE)
    val buffer = BitWriter(40)
    check(buffer.bits(1u, 1) && buffer.bytes(byteArrayOf(11, 22)))
    values.forEach { check(buffer.varUInt(it)) }
    val input = BitReader(buffer.packet()!!)
    check(input.bits(1) == 1uL && input.bytes(2).contentEquals(byteArrayOf(11, 22)))
    values.forEach { check(input.varUInt() == it) }
    input.finish()
    for (bad in listOf(byteArrayOf(-128, 0), byteArrayOf(-128), ByteArray(10) { -1 })) {
        val broken = BitReader(bad)
        refused { broken.varUInt() }
        refused { broken.bits(1) }
    }
    val tiny = BitWriter(1)
    check(!tiny.bits(1u, 9) && !tiny.bits(0u, 1) && tiny.packet() == null)
    check(manifestRows(Path.of("testdata/conformance/tables/MANIFEST.txt")).any { it.first() == "instance" })
}
