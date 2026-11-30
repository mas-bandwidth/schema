package schema.scalaport

import java.util.Arrays

final class WireRefusal(reason: String) extends IllegalArgumentException(reason)

/** SPEC §§4–5. Unsigned 64-bit field values use the raw bits of a Long. */
final class BitReader(private val data: Array[Byte]):
  private var cursor = 0L
  private var failed = false
  def position: Long = cursor
  private def remaining: Long = data.length.toLong * 8 - cursor

  private def refuse(reason: String): Nothing =
    failed = true
    throw new WireRefusal(reason)

  def bits(width: Int): Long =
    require(width >= 1 && width <= 64)
    if failed || remaining < width then refuse("truncated bit field")
    var result = 0L
    var copied = 0
    while copied < width do
      val offset = (cursor % 8).toInt
      val count = (width - copied).min(8 - offset)
      val byte = data((cursor / 8).toInt) & 255
      val part = (byte >>> offset) & ((1 << count) - 1)
      result |= part.toLong << copied
      copied += count
      cursor += count
    result

  def align(): Unit =
    val pad = ((8 - cursor % 8) % 8).toInt
    if failed || (pad != 0 && bits(pad) != 0) then refuse("invalid alignment")

  def bytes(count: Int): Array[Byte] =
    align()
    if count < 0 || count > remaining / 8 then refuse("truncated byte field")
    val first = (cursor / 8).toInt
    cursor += count.toLong * 8
    Arrays.copyOfRange(data, first, first + count)

  def finish(): Unit =
    align()
    if remaining != 0 then refuse("trailing bytes")

  /** Canonical unsigned LEB128 (SPEC-TABLES §3). */
  def varUInt(): Long =
    align()
    var value = 0L
    var shift = 0
    while shift <= 63 do
      val byte = bits(8)
      if shift == 63 && byte > 1 then refuse("LEB128 overflow")
      value |= (byte & 127) << shift
      if byte < 128 then
        if shift != 0 && byte == 0 then refuse("non-minimal LEB128")
        return value
      shift += 7
    refuse("unterminated LEB128")

final class BitWriter(capacityBytes: Int):
  private val data = new Array[Byte](capacityBytes)
  private var cursor = 0L
  private var failed = false
  def position: Long = cursor
  private def refuse(): Boolean =
    failed = true
    false

  def bits(value: Long, width: Int): Boolean =
    if failed || width < 1 || width > 64 || (width < 64 && (value >>> width) != 0) ||
        width > data.length.toLong * 8 - cursor then return refuse()
    var copied = 0
    while copied < width do
      val index = (cursor / 8).toInt
      val offset = (cursor % 8).toInt
      val count = (width - copied).min(8 - offset)
      val part = (value >>> copied).toInt & ((1 << count) - 1)
      data(index) = (data(index) | (part << offset)).toByte
      copied += count
      cursor += count
    true

  def align(): Boolean =
    val pad = ((8 - cursor % 8) % 8).toInt
    !failed && (pad == 0 || bits(0, pad))

  def bytes(value: Array[Byte]): Boolean =
    if !align() || value.length > data.length - cursor / 8 then return refuse()
    System.arraycopy(value, 0, data, (cursor / 8).toInt, value.length)
    cursor += value.length.toLong * 8
    true

  def varUInt(value: Long): Boolean =
    if !align() then return false
    var rest = value
    while (rest & ~127L) != 0 do
      if !bits((rest & 127L) | 128L, 8) then return false
      rest = rest >>> 7
    bits(rest, 8)

  def packet(): Option[Array[Byte]] =
    Option.when(!failed)(Arrays.copyOf(data, ((cursor + 7) / 8).toInt))
