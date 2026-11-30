package oracle

import bench.*
import schema.kotlin.*
import java.nio.file.Files
import java.nio.file.Path

fun main() {
    val golden = Files.readAllBytes(Path.of("testdata/wire/bench_bits.bin"))
    val count = Files.readString(Path.of("testdata/wire/bench_bits.bits")).trim().toLong()
    val reader = BitReader(golden)
    val v = readBenchBits(reader)
    check(reader.position == count)
    reader.finish()
    // Independent values in test/bench/main.cpp::pin_bench_bits.
    check(listOf(v.b7, v.b13, v.b23, v.b3, v.b32, v.b11, v.b19, v.b48) ==
          listOf(97uL, 5000uL, 1234567uL, 5uL, 0xdeadbeefuL, 1024uL, 333333uL, 0xfedcba987654uL))
    val writer = BitWriter(golden.size)
    check(writeBenchBits(writer, v) && writer.position == count && writer.packet()!!.contentEquals(golden))
    try {
        readBenchBits(BitReader(golden.copyOf(golden.size - 1)))
        error("accepted truncated packet")
    } catch (_: WireRefusal) {}
    val corrupt = golden.clone()
    corrupt[0] = (corrupt[0].toInt() xor 1).toByte()
    check(readBenchBits(BitReader(corrupt)).b7 != v.b7)
    v.b7 = 128uL
    check(!writeBenchBits(BitWriter(golden.size), v))
}
