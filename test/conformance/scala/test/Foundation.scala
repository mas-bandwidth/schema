package schema.scalaport.tests

import java.nio.file.{Files, Path}
import schema.scalaport.*

object Foundation:
  def main(args: Array[String]): Unit =
    val root = Path.of("testdata/wire")
    val pinned = Files.readAllBytes(root.resolve("probebits.bin"))
    val count = Files.readString(root.resolve("probebits.bits")).trim.toLong
    val reader = new BitReader(pinned)
    val writer = new BitWriter(pinned.length)
    val fields = List(9 -> 511L, 33 -> 0x1ffffffffL, 64 -> 0xfedcba9876543210L, 32 -> 0xffffffffL, 64 -> -1L)
    for (width, value) <- fields do
      assert(reader.bits(width) == value && writer.bits(value, width))
    assert(reader.position == count && writer.position == count)
    reader.finish()
    assert(writer.packet().get.sameElements(pinned))

    def refused(body: => Unit): Unit =
      try
        body
        throw new AssertionError("expected wire refusal")
      catch case _: WireRefusal => ()

    for name <- List("exact", "padding", "trailing") do
      val packet = new BitReader(Files.readAllBytes(root.resolve(s"packet-end/$name.bin")))
      assert(packet.bits(3) == 3)
      if name == "exact" then packet.finish() else refused(packet.finish())

    val buffer = new BitWriter(32)
    val values = List(0L, 127L, 128L, 16384L, -1L)
    val payload = Array[Byte](5, 11)
    assert(buffer.bits(1, 1) && buffer.bytes(payload))
    values.foreach(v => assert(buffer.varUInt(v)))
    val input = new BitReader(buffer.packet().get)
    assert(input.bits(1) == 1 && input.bytes(2).sameElements(payload))
    values.foreach(v => assert(input.varUInt() == v))
    input.finish()
    for bad <- List(Array[Byte](-128, 0), Array[Byte](-128), Array.fill[Byte](10)(-1)) do
      val broken = new BitReader(bad)
      refused { broken.varUInt(); () }
      refused { broken.bits(1); () }
    val short = new BitWriter(1)
    assert(!short.bits(1, 9) && !short.bits(0, 1) && short.packet().isEmpty)
    assert(Driver.manifestRows(Path.of("testdata/conformance/tables/MANIFEST.txt")).exists(_.head == "instance"))
