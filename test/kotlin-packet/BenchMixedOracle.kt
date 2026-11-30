package oracle

import bench.*
import schema.kotlin.*
import java.nio.file.Files
import java.nio.file.Path

fun main() {
    val golden = Files.readAllBytes(Path.of("testdata/wire/bench_mixed.bin"))
    val bits = Files.readString(Path.of("testdata/wire/bench_mixed.bits")).trim().toLong()
    val corpus = Files.readAllBytes(Path.of("bench/corpus/variants/bench_mixed.variants.bin"))
    check(golden.size.toLong() == (bits + 7) / 8 && corpus.size == 64 * golden.size)
    check(golden.contentEquals(corpus.copyOfRange(0, golden.size)))
    repeat(64) { record ->
        val packet = corpus.copyOfRange(record * golden.size, (record + 1) * golden.size)
        val stream = BitReader(packet)
        val value = readBenchMixed(stream)
        check(stream.position == bits) { "record $record consumed ${stream.position} bits" }
        stream.finish()
        val writer = BitWriter(golden.size)
        check(writeBenchMixed(writer, value) && writer.position == bits && writer.packet()!!.contentEquals(packet)) {
            "record $record differs from the paired packet corpus"
        }
    }
}
