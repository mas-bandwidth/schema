package lua2

import (
	"embed"
	"io/fs"
	"sort"
	"strings"
)

// runtimeModule is the module name the generated Lua files require, and
// runtimeFile is the file name the emitter writes it under. One runtime serves
// every file of a unit; it is emitted once per unit and is deterministic to
// the byte.
const (
	runtimeModule = "schema_lua2_runtime"
	runtimeFile   = "schema_lua2_runtime.lua"
)

// runtimeStubs holds each slot's pre-wired runtime stub (runtime/slot_<slot>.lua).
// Every stub is inert Lua at base; a later slot fills its file in with the
// runtime helpers its construct needs.
//
//go:embed runtime/*.lua
var runtimeStubs embed.FS

// runtimeSlotStubs returns every pre-wired runtime stub in file-name order, so
// the emitted runtime is deterministic to the byte. Each stub is inert Lua at
// base and compiles cleanly under lua2run.
func runtimeSlotStubs() string {
	entries, err := fs.ReadDir(runtimeStubs, "runtime")
	if err != nil {
		return ""
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	var sb strings.Builder
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := runtimeStubs.ReadFile("runtime/" + e.Name())
		if err != nil {
			continue
		}
		sb.Write(data)
		sb.WriteString("\n")
	}
	return sb.String()
}

// buildRuntime returns the full runtime Lua: the base runtime with each slot's
// pre-wired stub spliced in just before the module's final `return M`.
func buildRuntime() string {
	stubs := runtimeSlotStubs()
	if stubs == "" {
		return runtimeLua
	}
	const marker = "return M"
	i := strings.LastIndex(runtimeLua, marker)
	if i < 0 {
		return runtimeLua
	}
	return runtimeLua[:i] + stubs + runtimeLua[i:]
}

// runtimeLua is the clean-room lua2 runtime, written from
// docs/PACKET-WIRE-ALGORITHM.md §1 (the LSB-first packet stream),
// docs/SPEC-TABLES.md §3 (the variable form's frame: canonical unsigned
// LEB128, the id table, the report) and docs/FIXED-FORM-ALGORITHM.md §1–§4
// (the fixed form's layout and hash). It targets Lua 5.4 (bitwise operators
// `& | ~ << >>`, 64-bit integers).
const runtimeLua = `-- schema_lua2_runtime.lua — the lua2 clean-room runtime.
-- Written from PACKET-WIRE-ALGORITHM.md §1, SPEC-TABLES.md §3 and
-- FIXED-FORM-ALGORITHM.md §1–§4. Lua 5.4.

local M = {}

local U64 = 0xFFFFFFFFFFFFFFFF

-- ---- error classes ----
M.Refused = {}       -- a read refusal (terminal; decode nothing further)
M.InvalidValue = {}  -- a write-side invalid value (SPEC.md §5.1)

local function fail(cls, reason)
  error({ class = cls, reason = reason }, 0)
end

function M.refuse(reason) fail(M.Refused, reason) end
function M.invalid(reason) fail(M.InvalidValue, reason) end

-- ---- byte helpers ----
local function b(s, i)
  local v = string.byte(s, i)
  if v == nil then return 0 end
  return v
end
M.byte = b

function M.hex(s)
  local t = {}
  for i = 1, #s, 2 do
    t[#t + 1] = string.char(tonumber(s:sub(i, i + 1), 16))
  end
  return table.concat(t)
end

function M.toHex(s)
  local t = {}
  for i = 1, #s do
    t[#t + 1] = string.format("%02x", string.byte(s, i))
  end
  return table.concat(t)
end

local function le64(s, pos)
  local v = 0
  for i = 7, 0, -1 do
    v = (v << 8) | b(s, pos + i)
  end
  return v & U64
end
M.le64 = le64

local function u64le(v)
  local t = {}
  for _ = 1, 8 do
    t[#t + 1] = v & 0xFF
    v = v >> 8
  end
  return string.char(table.unpack(t))
end
M.u64le = u64le

local function le32(s, pos)
  local v = 0
  for i = 3, 0, -1 do
    v = (v << 8) | b(s, pos + i)
  end
  return v
end
M.le32 = le32

function M.leN(s, pos, n)
  local v = 0
  for i = n - 1, 0, -1 do
    v = (v << 8) | b(s, pos + i)
  end
  return v & U64
end

function M.putN(t, v, n)
  for _ = 1, n do
    t[#t + 1] = v & 0xFF
    v = v >> 8
  end
end

function M.mask(w)
  if w >= 64 then return U64 end
  return (1 << w) - 1
end

function M.sext(v, w)
  if w >= 64 then return v end
  if (v & (1 << (w - 1))) ~= 0 then
    v = v - (1 << w)
  end
  return v
end

-- ---- fnv1a64 (docs/SPEC-TABLES.md §5) ----
function M.fnv1a64(name)
  local h = 0xCBF29CE484222325
  for i = 1, #name do
    h = (h ~ b(name, i)) & U64
    h = (h * 0x100000001B3) & U64
  end
  return h
end

-- ---- strict UTF-8 (SPEC.md §4.7, Unicode Table 3-7) ----
function M.utf8Ok(s, len)
  len = len or #s
  local i = 1
  while i <= len do
    local c = string.byte(s, i)
    if c == nil then return false end
    if c < 0x80 then
      i = i + 1
    elseif c >= 0xC2 and c <= 0xDF then
      local c2 = string.byte(s, i + 1)
      if c2 == nil or (c2 & 0xC0) ~= 0x80 then return false end
      i = i + 2
    elseif c >= 0xE0 and c <= 0xEF then
      local c2 = string.byte(s, i + 1)
      local c3 = string.byte(s, i + 2)
      if c2 == nil or c3 == nil then return false end
      if (c2 & 0xC0) ~= 0x80 or (c3 & 0xC0) ~= 0x80 then return false end
      if c == 0xE0 and c2 < 0xA0 then return false end
      if c == 0xED and c2 >= 0xA0 then return false end -- surrogate D800..DFFF
      i = i + 3
    elseif c >= 0xF0 and c <= 0xF4 then
      local c2 = string.byte(s, i + 1)
      local c3 = string.byte(s, i + 2)
      local c4 = string.byte(s, i + 3)
      if c2 == nil or c3 == nil or c4 == nil then return false end
      if (c2 & 0xC0) ~= 0x80 or (c3 & 0xC0) ~= 0x80 or (c4 & 0xC0) ~= 0x80 then return false end
      if c == 0xF0 and c2 < 0x90 then return false end
      if c == 0xF4 and c2 >= 0x90 then return false end -- above U+10FFFF
      i = i + 4
    else
      return false -- 0x80..0xC1, 0xF5..0xFF
    end
  end
  return true
end

-- ---- finite float checks (SPEC.md §4.3) ----
function M.f32Finite(bits) return (bits & 0x7F800000) ~= 0x7F800000 end
function M.f64Finite(bits) return (bits & 0x7FF0000000000000) ~= 0x7FF0000000000000 end

-- ---- LSB-first packet stream (PACKET-WIRE-ALGORITHM.md §1) ----
local BitWriter = {}
BitWriter.__index = BitWriter
M.BitWriter = BitWriter

function BitWriter.new()
  return setmetatable({ data = {}, scratch = 0, scratch_bits = 0, bits_written = 0 }, BitWriter)
end

local function storeQword(w, v)
  for _ = 1, 8 do
    w.data[#w.data + 1] = v & 0xFF
    v = v >> 8
  end
end

function BitWriter:putBits(value, n)
  self.scratch = (self.scratch | (value << self.scratch_bits)) & U64
  local newbits = self.scratch_bits + n
  if newbits >= 64 then
    storeQword(self, self.scratch)
    self.scratch = (value >> (64 - self.scratch_bits)) & U64
    self.scratch_bits = newbits - 64
  else
    self.scratch_bits = newbits
  end
  self.bits_written = self.bits_written + n
end

function BitWriter:putValue(value, n)
  if n <= 32 then
    self:putBits(value & M.mask(n), n)
    return
  end
  self:putBits(value & 0xFFFFFFFF, 32)
  self:putBits((value >> 32) & M.mask(n - 32), n - 32)
end

function BitWriter:align()
  local rem = self.bits_written & 7
  if rem ~= 0 then self:putBits(0, 8 - rem) end
end

function BitWriter:flush()
  if self.scratch_bits ~= 0 then
    storeQword(self, self.scratch)
    self.scratch = 0
    self.scratch_bits = 0
  end
end

function BitWriter:bytesWritten()
  return math.floor((self.bits_written + 7) / 8)
end

function BitWriter:bytes()
  local s = string.char(table.unpack(self.data))
  return s:sub(1, self:bytesWritten())
end

local BitReader = {}
BitReader.__index = BitReader
M.BitReader = BitReader

function BitReader.new(data, num_bytes)
  return setmetatable({ data = data, num_bytes = num_bytes, bits_read = 0 }, BitReader)
end

function BitReader:getBits(n)
  if self.bits_read + n > 8 * self.num_bytes then
    M.refuse("exhausted")
  end
  local window = le64(self.data, (self.bits_read >> 3) + 1)
  local out = (window >> (self.bits_read & 7)) & M.mask(n)
  self.bits_read = self.bits_read + n
  return out
end

function BitReader:getValue(n)
  if n <= 32 then return self:getBits(n) end
  local lo = self:getBits(32)
  local hi = self:getBits(n - 32)
  return ((hi << 32) | lo) & U64
end

function BitReader:align()
  local rem = self.bits_read & 7
  if rem ~= 0 then
    local v = self:getBits(8 - rem)
    if v ~= 0 then M.refuse("nonzero padding") end
  end
end

function BitReader:finish()
  local remaining = 8 * self.num_bytes - self.bits_read
  if remaining >= 8 then M.refuse("trailing bytes") end
  if remaining == 0 then return end
  local v = self:getBits(remaining)
  if v ~= 0 then M.refuse("nonzero tail padding") end
end

-- ---- canonical unsigned LEB128 (SPEC-TABLES.md §3) ----
function M.leb128Bytes(v)
  local t = {}
  repeat
    local byte = v & 0x7F
    v = v >> 7
    if v ~= 0 then byte = byte | 0x80 end
    t[#t + 1] = byte
  until v == 0
  return string.char(table.unpack(t))
end

function M.leb128Read(s, pos)
  local result = 0
  local shift = 0
  for i = 1, 10 do
    local c = string.byte(s, pos)
    if c == nil then M.refuse("truncated leb128") end
    pos = pos + 1
    local cont = (c & 0x80) ~= 0
    local vb = c & 0x7F
    if i == 10 then
      if (vb & 0x7E) ~= 0 or cont then M.refuse("leb128 overflow") end
    end
    result = result | (vb << shift)
    if not cont then
      if i > 1 and vb == 0 then M.refuse("non-minimal leb128") end
      return result, pos
    end
    shift = shift + 7
  end
  M.refuse("leb128 overflow")
end

-- ---- kind widths: the skip rule's first row (SPEC-TABLES.md §3) ----
function M.kindWidth(kind)
  if kind == 1 or kind == 2 or kind == 6 or kind == 20 or kind == 25 then return 1 end
  if kind == 3 or kind == 7 or kind == 21 or kind == 26 then return 2 end
  if kind == 4 or kind == 8 or kind == 10 or kind == 17 or kind == 22 or kind == 27 then return 4 end
  if kind == 5 or kind == 9 or kind == 11 or kind == 23 or kind == 28 or kind == 36 then return 8 end
  if kind == 18 or kind == 19 or kind == 24 or kind == 29 then return 16 end
  return 0
end

-- ---- the report (SPEC-TABLES.md §4, §6.5) ----
function M.newReport()
  return { unknown = 0, widened = 0, retained = 0, retain_lost = 0, refused = false, reason = nil }
end

function M.load(fn, report)
  local ok, v = pcall(fn)
  if not ok then
    if report then
      report.refused = true
      if type(v) == "table" then
        report.reason = v.reason
      else
        report.reason = tostring(v)
      end
    end
    return nil
  end
  return v
end

-- ---- the variable form's table writer and reader (SPEC-TABLES.md §3) ----
local TableWriter = {}
TableWriter.__index = TableWriter
M.TableWriter = TableWriter

function TableWriter.new()
  return setmetatable({ body = {}, ids = {}, refmap = {} }, TableWriter)
end

function TableWriter:byte(v) self.body[#self.body + 1] = v end

function TableWriter:leb(v)
  local t = {}
  repeat
    local x = v & 0x7F
    v = v >> 7
    if v ~= 0 then x = x | 0x80 end
    t[#t + 1] = x
  until v == 0
  for i = 1, #t do self.body[#self.body + 1] = t[i] end
end

function TableWriter:uint(v, n)
  for _ = 1, n do
    self.body[#self.body + 1] = v & 0xFF
    v = v >> 8
  end
end

function TableWriter:ref(id)
  local r = self.refmap[id]
  if r == nil then
    self.ids[#self.ids + 1] = id
    r = #self.ids
    self.refmap[id] = r
  end
  return r
end

function TableWriter:finish()
  local out = { 1 }
  for i = 1, #self.body do out[#out + 1] = self.body[i] end
  out[#out + 1] = 0
  for i = 1, #self.ids do
    local id = self.ids[i]
    for _ = 1, 8 do
      out[#out + 1] = id & 0xFF
      id = id >> 8
    end
  end
  local count = #self.ids
  for _ = 1, 8 do
    out[#out + 1] = count & 0xFF
    count = count >> 8
  end
  return string.char(table.unpack(out))
end

local TableReader = {}
TableReader.__index = TableReader
M.TableReader = TableReader

function TableReader.new(bytes, report)
  report = report or M.newReport()
  local n = #bytes
  if n < 9 then M.refuse("truncated") end
  local form = string.byte(bytes, 1)
  if form ~= 1 then
    if form == 2 then M.refuse("message_form_as_file") end
    if form == 3 then M.refuse("previous_form") end
    M.refuse("newer_form")
  end
  local count = le64(bytes, n - 7)
  if count > 4096 then M.refuse("wire_damaged") end
  local entriesStart = n - 7 - 8 * count
  if entriesStart < 2 then M.refuse("wire_damaged") end
  local entries = {}
  local seen = {}
  for i = 1, count do
    local id = le64(bytes, entriesStart + 8 * (i - 1))
    if seen[id] then M.refuse("wire_damaged") end
    seen[id] = true
    entries[i] = id
  end
  return setmetatable({
    bytes = bytes,
    pos = 2,
    entries = entries,
    count = count,
    bodyLimit = entriesStart,
    report = report,
  }, TableReader)
end

function TableReader:ref()
  local v
  v, self.pos = M.leb128Read(self.bytes, self.pos)
  if self.pos > self.bodyLimit then M.refuse("wire_damaged") end
  return v
end

function TableReader:resolve(ref)
  if ref > self.count then M.refuse("wire_damaged") end
  return self.entries[ref]
end

function TableReader:byte()
  local c = string.byte(self.bytes, self.pos)
  if c == nil then M.refuse("wire_damaged") end
  self.pos = self.pos + 1
  return c
end

function TableReader:leb()
  local v
  v, self.pos = M.leb128Read(self.bytes, self.pos)
  if self.pos > self.bodyLimit then M.refuse("wire_damaged") end
  return v
end

function TableReader:uint(n)
  local v = 0
  for i = 0, n - 1 do
    v = v | (self:byte() << (8 * i))
  end
  return v & U64
end

function TableReader:skip(kind)
  local w = M.kindWidth(kind)
  if w > 0 then
    self.pos = self.pos + w
    if self.pos > self.bodyLimit then M.refuse("wire_damaged") end
    return
  end
  if kind == 17 or kind == 30 then
    self:ref()
    return
  end
  if kind == 12 or kind == 13 or kind == 14 or kind == 16 or kind == 32 then
    local L = self:leb()
    self.pos = self.pos + L
    if self.pos > self.bodyLimit then M.refuse("wire_damaged") end
    return
  end
  if kind == 15 then
    local ar = self:ref()
    if ar ~= 0 then
      self:byte()
      local L = self:leb()
      self.pos = self.pos + L
      if self.pos > self.bodyLimit then M.refuse("wire_damaged") end
    end
    return
  end
  M.refuse("frame_kind_unknown_" .. kind)
end

return M
`
