-- moo2 runtime (clean-room). This chunk is concatenated, in order, with the
-- generated sources and a driver: it defines one local table, `Moo2`, and
-- nothing else at top level. It implements the packet wire primitives from
-- docs/PACKET-WIRE-ALGORITHM.md and the variable-form (Form-1) table framing
-- from docs/SPEC-TABLES.md section 3, byte for byte.
--
-- moo's `number` is Q48.16 fixed point: every integer below 2^47 is exact,
-- so a 32-bit unsigned value is one number and a 64-bit value is a `(lo, hi)`
-- pair of 32-bit numbers (value = lo + hi * 2^32), little-endian word order.
local Moo2 = {}

local band, bor, bxor = bit32.band, bit32.bor, bit32.bxor
local lshift, rshift = bit32.lshift, bit32.rshift
local floor = math.floor
local sbyte, schar, sconcat = string.byte, string.char, table.concat

-- Error classes. A refusal is a terminal read failure (SPEC-TABLES.md section
-- 4: nothing further is decoded); an invalid value is a write-side contract
-- breach (SPEC.md section 5.1). Both are raised as a tagged table so a caller
-- can tell them apart and a test can name the reason.
Moo2.REFUSED = "refused"
Moo2.INVALID = "invalid"

function Moo2.refuse(reason)
	error({ kind = Moo2.REFUSED, reason = reason or "" }, 0)
end

function Moo2.invalid(reason)
	error({ kind = Moo2.INVALID, reason = reason or "" }, 0)
end

-- LoadReport is a variable-form read's verdict (docs/SPEC-TABLES.md section 4):
-- `read` or `refused`, the one named reason a refusal carries, and the counters
-- a full port fills as it meets unknown and widened content.
function Moo2.load_report()
	return { verdict = "read", refused = nil, unknown = 0, widened = 0, retained = 0, retain_lost = 0 }
end

local function mask_bits(n)
	if n >= 32 then
		return 0xffffffff
	end
	return lshift(1, n) - 1
end

-- ---- the packet bit stream (PACKET-WIRE-ALGORITHM.md section 1) ----

function Moo2.writer_new(maxbytes)
	return {
		qwords = {},
		nqwords = 0,
		scratch_lo = 0,
		scratch_hi = 0,
		scratch_bits = 0,
		bits_written = 0,
		maxbytes = maxbytes or 0,
	}
end

local function store_qword(w, lo, hi)
	local b = schar(
		band(lo, 0xff), band(rshift(lo, 8), 0xff), band(rshift(lo, 16), 0xff), band(rshift(lo, 24), 0xff),
		band(hi, 0xff), band(rshift(hi, 8), 0xff), band(rshift(hi, 16), 0xff), band(rshift(hi, 24), 0xff))
	w.nqwords = w.nqwords + 1
	w.qwords[w.nqwords] = b
end

-- put_bits: n in [1,32], value in [0, 2^n - 1]. The scratch is a 64-bit word
-- held as two 32-bit halves, bits packed low to high.
function Moo2.put_bits(w, value, n)
	local sb = w.scratch_bits
	local vlo, vhi
	if sb < 32 then
		vlo = lshift(value, sb)
		vhi = rshift(value, 32 - sb)
	else
		vlo = 0
		vhi = lshift(value, sb - 32)
	end
	local nb = sb + n
	if nb >= 64 then
		store_qword(w, bor(w.scratch_lo, vlo), bor(w.scratch_hi, vhi))
		w.scratch_lo = rshift(value, 64 - sb)
		w.scratch_hi = 0
		w.scratch_bits = nb - 64
	else
		w.scratch_lo = bor(w.scratch_lo, vlo)
		w.scratch_hi = bor(w.scratch_hi, vhi)
		w.scratch_bits = nb
	end
	w.bits_written = w.bits_written + n
end

-- put_value: n in [1,64], value held as (lo, hi); groups wider than 32 bits go
-- low 32 first, then the high remainder (PACKET-WIRE-ALGORITHM.md section 1.4).
function Moo2.put_value(w, lo, hi, n)
	if n <= 32 then
		Moo2.put_bits(w, lo, n)
	else
		Moo2.put_bits(w, lo, 32)
		Moo2.put_bits(w, hi, n - 32)
	end
end

function Moo2.align_write(w)
	local rem = w.bits_written % 8
	if rem ~= 0 then
		Moo2.put_bits(w, 0, 8 - rem)
	end
end

function Moo2.finish(w)
	if w.maxbytes > 0 and (w.bits_written + 7) // 8 > w.maxbytes then
		Moo2.invalid("buffer_overrun")
	end
	if w.scratch_bits ~= 0 then
		store_qword(w, w.scratch_lo, w.scratch_hi)
		w.scratch_lo, w.scratch_hi, w.scratch_bits = 0, 0, 0
	end
	local nbytes = (w.bits_written + 7) // 8
	return sconcat(w.qwords, "", 1, w.nqwords):sub(1, nbytes), w.bits_written
end

function Moo2.reader_new(data, num_bytes)
	return { data = data, num_bits = 8 * num_bytes, bits_read = 0 }
end

local function load_qword(s, off)
	local lo = (sbyte(s, off + 1) or 0)
		+ lshift(sbyte(s, off + 2) or 0, 8)
		+ lshift(sbyte(s, off + 3) or 0, 16)
		+ lshift(sbyte(s, off + 4) or 0, 24)
	local hi = (sbyte(s, off + 5) or 0)
		+ lshift(sbyte(s, off + 6) or 0, 8)
		+ lshift(sbyte(s, off + 7) or 0, 16)
		+ lshift(sbyte(s, off + 8) or 0, 24)
	return lo, hi
end

-- get_bits: n in [1,32]. Exhaustion is a read failure. The reader loads an
-- unconditional 64-bit window at byte granularity; bytes past the allocation
-- read as zero (PACKET-WIRE-ALGORITHM.md section 1).
function Moo2.get_bits(r, n)
	if r.bits_read + n > r.num_bits then
		Moo2.refuse("truncated")
	end
	local off = floor(r.bits_read / 8)
	local lo, hi = load_qword(r.data, off)
	local s = r.bits_read - 8 * off
	local out
	if s == 0 then
		out = lo
	else
		out = bor(rshift(lo, s), lshift(hi, 32 - s))
	end
	r.bits_read = r.bits_read + n
	if n >= 32 then
		return out
	end
	return band(out, mask_bits(n))
end

-- get_value: n in [1,64]; returns (lo, hi).
function Moo2.get_value(r, n)
	if n <= 32 then
		return Moo2.get_bits(r, n), 0
	end
	local lo = Moo2.get_bits(r, 32)
	local hi = Moo2.get_bits(r, n - 32)
	return lo, hi
end

function Moo2.align_read(r)
	local rem = r.bits_read % 8
	if rem ~= 0 then
		if Moo2.get_bits(r, 8 - rem) ~= 0 then
			Moo2.refuse("align_padding")
		end
	end
end

-- end_read is the one-packet END (PACKET-WIRE-ALGORITHM.md section 3): a whole
-- byte left after the object refuses, and the final byte's unused bits must be
-- zero. It reports the logical bit count at the end of the object.
function Moo2.end_read(r)
	local remaining = r.num_bits - r.bits_read
	if remaining >= 8 then
		Moo2.refuse("trailing")
	end
	if remaining == 0 then
		return
	end
	if Moo2.get_bits(r, remaining) ~= 0 then
		Moo2.refuse("padding")
	end
end

-- ---- unsigned LEB128 (docs/SPEC-TABLES.md section 3) ----
-- Seven value bits a byte, lowest group first, high bit set on every byte but
-- the last. Canonical: one value has one spelling; a non-minimal encoding and
-- a tenth byte carrying a value bit above the 64th are malformed.

function Moo2.uleb128_write(lo, hi)
	local out = {}
	local n = 0
	while true do
		local byte = band(lo, 0x7f)
		lo = rshift(lo, 7)
		lo = bor(lo, lshift(band(hi, 0x7f), 25))
		hi = rshift(hi, 7)
		local more = (lo ~= 0) or (hi ~= 0)
		if more then
			byte = bor(byte, 0x80)
		end
		n = n + 1
		out[n] = schar(byte)
		if not more then
			break
		end
	end
	return sconcat(out)
end

function Moo2.uleb128_read(data, pos)
	local lo, hi = 0, 0
	local i = pos
	local count = 0
	while true do
		count = count + 1
		if count > 10 then
			Moo2.refuse("leb128_overflow")
		end
		if i > #data then
			Moo2.refuse("leb128_truncated")
		end
		local byte = sbyte(data, i)
		i = i + 1
		local v = band(byte, 0x7f)
		local shift = 7 * (count - 1)
		if count == 10 and v > 1 then
			Moo2.refuse("leb128_overflow")
		end
		if shift < 25 then
			lo = bor(lo, lshift(v, shift))
		elseif shift < 32 then
			lo = bor(lo, lshift(v, shift))
			hi = bor(hi, rshift(v, 32 - shift))
		else
			hi = bor(hi, lshift(v, shift - 32))
		end
		if band(byte, 0x80) == 0 then
			if v == 0 and count > 1 then
				Moo2.refuse("leb128_nonminimal")
			end
			return lo, hi, i
		end
	end
end

-- ---- little-endian 64-bit words ----

function Moo2.u64le_bytes(lo, hi)
	return schar(
		band(lo, 0xff), band(rshift(lo, 8), 0xff), band(rshift(lo, 16), 0xff), band(rshift(lo, 24), 0xff),
		band(hi, 0xff), band(rshift(hi, 8), 0xff), band(rshift(hi, 16), 0xff), band(rshift(hi, 24), 0xff))
end

function Moo2.u64le_read(s, off)
	local lo = (sbyte(s, off) or 0)
		+ lshift(sbyte(s, off + 1) or 0, 8)
		+ lshift(sbyte(s, off + 2) or 0, 16)
		+ lshift(sbyte(s, off + 3) or 0, 24)
	local hi = (sbyte(s, off + 4) or 0)
		+ lshift(sbyte(s, off + 5) or 0, 8)
		+ lshift(sbyte(s, off + 6) or 0, 16)
		+ lshift(sbyte(s, off + 7) or 0, 24)
	return lo, hi
end

function Moo2.idkey(lo, hi)
	return lo .. "," .. hi
end

-- ---- fnv1a64 (docs/SPEC-TABLES.md section 5) ----

local function fnv_mul(hlo, hhi)
	-- h * 0x100000001b3 mod 2^64 = h * 2^40 + h * 435 mod 2^64.
	local part1_hi = lshift(band(hlo, 0xffffff), 8)
	local plo = hlo * 435
	local phi = hhi * 435
	local lo = band(plo, 0xffffffff)
	-- floor(plo / 2^32) is integer division: bit32.rshift truncates to 32 bits first.
	local hi = band(part1_hi + band(phi + (plo // 4294967296), 0xffffffff), 0xffffffff)
	return lo, hi
end

function Moo2.fnv1a64(s)
	local lo = 0x84222325
	local hi = 0xcbf29ce4
	for i = 1, #s do
		lo = bxor(lo, sbyte(s, i))
		lo, hi = fnv_mul(lo, hi)
	end
	return lo, hi
end

-- ---- strict UTF-8 (docs/SPEC-TABLES.md section 3.6, Unicode Table 3-7) ----

function Moo2.utf8_valid(s, start, len)
	local i = start
	local stop = start + len
	while i < stop do
		local c = sbyte(s, i)
		if c < 0x80 then
			i = i + 1
		elseif c < 0xc2 then
			return false
		elseif c < 0xe0 then
			if i + 1 > stop then return false end
			if band(sbyte(s, i + 1), 0xc0) ~= 0x80 then return false end
			i = i + 2
		elseif c < 0xf0 then
			if i + 2 > stop then return false end
			local c1 = sbyte(s, i + 1)
			local c2 = sbyte(s, i + 2)
			if band(c1, 0xc0) ~= 0x80 or band(c2, 0xc0) ~= 0x80 then return false end
			if c == 0xe0 and c1 < 0xa0 then return false end
			if c == 0xed and c1 >= 0xa0 then return false end
			i = i + 3
		elseif c < 0xf5 then
			if i + 3 > stop then return false end
			local c1 = sbyte(s, i + 1)
			local c2 = sbyte(s, i + 2)
			local c3 = sbyte(s, i + 3)
			if band(c1, 0xc0) ~= 0x80 or band(c2, 0xc0) ~= 0x80 or band(c3, 0xc0) ~= 0x80 then return false end
			if c == 0xf0 and c1 < 0x90 then return false end
			if c == 0xf4 and c1 >= 0x90 then return false end
			i = i + 4
		else
			return false
		end
	end
	return true
end
