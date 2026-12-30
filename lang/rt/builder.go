package rt

import (
	"encoding/binary"
	"strconv"
	"strings"
)

// Builder joins pieces into one string as they are produced.
// Stage 2 (`sinkBuilders`) also passes `*Builder` as a destination-passing sink through
// recursive serializers (JSON/XML/HTML writers) so entire documents are written into one
// contiguous buffer with zero intermediate string allocations.
type Builder struct {
	b     strings.Builder
	count int
}

// Grow reserves capacity for at least n more bytes, avoiding repeated slice doublings
// when a loop's iteration count is known up front.
func (j *Builder) Grow(n int) {
	if n > 0 {
		j.b.Grow(n)
	}
}

// WriteString appends raw text without affecting the separator count.
func (j *Builder) WriteString(s string) { j.b.WriteString(s) }

// WriteBytes appends raw bytes directly into the builder's underlying buffer.
func (j *Builder) WriteBytes(b Bytes) { j.b.WriteString(b.s) }

// AddByte appends a single ASCII/UTF-8 byte without affecting the separator count.
func (j *Builder) AddByte(c byte) { j.b.WriteByte(c) }

// AddU8 appends a single U8 byte without affecting the separator count.
func (j *Builder) AddU8(c U8) { j.b.WriteByte(byte(c)) }

// WriteInt16be appends a big-endian 16-bit signed integer directly from a stack buffer (0 heap allocs).
func (j *Builder) WriteInt16be(v I16) {
	var buf [2]byte
	binary.BigEndian.PutUint16(buf[:], uint16(v))
	j.b.Write(buf[:])
}

// WriteWord16be appends a big-endian 16-bit unsigned integer directly from a stack buffer.
func (j *Builder) WriteWord16be(v U16) {
	var buf [2]byte
	binary.BigEndian.PutUint16(buf[:], uint16(v))
	j.b.Write(buf[:])
}

// WriteInt32be appends a big-endian 32-bit signed integer directly from a stack buffer.
func (j *Builder) WriteInt32be(v I32) {
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], uint32(v))
	j.b.Write(buf[:])
}

// WriteWord32be appends a big-endian 32-bit unsigned integer directly from a stack buffer.
func (j *Builder) WriteWord32be(v U32) {
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], uint32(v))
	j.b.Write(buf[:])
}

// WriteRepeatByte appends `n` copies of byte `c` directly into the builder using a stack
// chunk (0 intermediate allocations; matches `rt.RepeatBytes(rt.ByteOf(c), n)` for `n <= 0`).
func (j *Builder) WriteRepeatByte(c U8, n Int) {
	if n <= 0 {
		return
	}
	var chunk [64]byte
	if c != 0 {
		for i := range chunk {
			chunk[i] = byte(c)
		}
	}
	rem := int(n)
	j.b.Grow(rem)
	for rem >= len(chunk) {
		j.b.Write(chunk[:])
		rem -= len(chunk)
	}
	if rem > 0 {
		j.b.Write(chunk[:rem])
	}
}

// Bytes returns the accumulated buffer as immutable Bytes without copying.
func (j *Builder) Bytes() Bytes { return Bytes{j.b.String()} }

// Len returns the number of bytes written so far.
func (j *Builder) Len() Int { return Int(j.b.Len()) }

// WriteInt appends an Int's decimal digits directly from a stack buffer (0 heap allocs).
func (j *Builder) WriteInt(n Int) { WriteInt(&j.b, n) }

// WriteBool appends "true" or "false" without allocating.
func (j *Builder) WriteBool(v bool) {
	if v {
		j.b.WriteString("true")
	} else {
		j.b.WriteString("false")
	}
}

// WriteFloat appends a float64 formatted identically to numberText(v) using a stack
// buffer (0 heap allocations in JSON/CSV/XML serializers).
func (j *Builder) WriteFloat(v float64) {
	var buf [32]byte
	if size := v; size < 0 {
		size = -size
		if size != 0 && (size < 1e-6 || size >= 1e21) {
			j.writeExpFloat(buf[:0], v)
			return
		}
	} else if size != 0 && (size < 1e-6 || size >= 1e21) {
		j.writeExpFloat(buf[:0], v)
		return
	}
	j.b.Write(strconv.AppendFloat(buf[:0], v, 'f', -1, 64))
}

// writeExpFloat formats scientific notation matching numberText (`e-05` -> `e-5`, `e+05` -> `e+5`).
func (j *Builder) writeExpFloat(buf []byte, v float64) {
	b := strconv.AppendFloat(buf, v, 'e', -1, 64)
	for i := 0; i+2 < len(b); i++ {
		if b[i] == 'e' && (b[i+1] == '+' || b[i+1] == '-') && b[i+2] == '0' && i+3 < len(b) {
			j.b.Write(b[:i+2])
			j.b.Write(b[i+3:])
			return
		}
	}
	j.b.Write(b)
}

// Sep writes separator before every element after the first and advances the item counter.
// Stage 2 pairs Sep with direct WriteString/WriteByte/WriteInt/WriteFloat calls so inner
// string concatenations never allocate a temporary string before joining.
func (j *Builder) Sep(separator string) {
	if j.count > 0 {
		j.b.WriteString(separator)
	}
	j.count++
}

// Join appends a piece after a separator, the buffer behind accumulator loops.
func (j *Builder) Join(separator, piece string) {
	if j.count > 0 {
		j.b.WriteString(separator)
	}
	j.count++
	j.b.WriteString(piece)
}

// JoinInt is Join of a number's text, with no string made for it.
func (j *Builder) JoinInt(separator string, n Int) {
	if j.count > 0 {
		j.b.WriteString(separator)
	}
	j.count++
	WriteInt(&j.b, n)
}

// WriteInt appends a number's digits to a builder, from the stack.
func WriteInt(b *strings.Builder, n Int) {
	var digits [20]byte
	b.Write(strconv.AppendInt(digits[:0], int64(n), 10))
}

// String is the finished text.
func (j *Builder) String() string { return j.b.String() }

// ReplacePair is one (from, to) step in a sequential Replace chain.
type ReplacePair struct {
	From, To string
}

// ReplaceSeq compiles a chain of sequential `rt.Replace` calls with constant patterns into
// a read-only, goroutine-safe fast matcher constructed once at program init:
//  1. If every `From` is a distinct 1-byte ASCII char and no earlier `To` contains any later
//     `From`, simultaneous single-pass replacement is mathematically identical to sequential
//     replacement; we scan once via a 128-bit mask and copy/write in a single pass.
//  2. Otherwise, if every `From` shares a common first byte (e.g. `\\` in JSON unquote or `&`
//     in XML unescape), we bail out with one SIMD strings.IndexByte when that byte is absent.
//  3. Otherwise, we execute the exact sequential strings.ReplaceAll chain.
type ReplaceSeq struct {
	pairs      []ReplacePair
	singleByte bool
	loMask     uint64 // bitset for ASCII bytes 0..63
	hiMask     uint64 // bitset for ASCII bytes 64..127
	table      [128]string
	hasLead    bool
	lead       byte
}

// NewReplaceSeq builds an immutable ReplaceSeq from a sequential list of constant pairs.
func NewReplaceSeq(pairs []ReplacePair) *ReplaceSeq {
	r := &ReplaceSeq{pairs: pairs}
	// Check single-byte non-interfering fast path.
	single := len(pairs) > 0
	var seen [128]bool
	for i, p := range pairs {
		if len(p.From) != 1 || p.From[0] >= 128 || seen[p.From[0]] {
			single = false
			break
		}
		seen[p.From[0]] = true
		// Earlier replacement output must not contain any later pattern byte.
		for j := i + 1; j < len(pairs); j++ {
			if len(pairs[j].From) == 1 && strings.IndexByte(p.To, pairs[j].From[0]) >= 0 {
				single = false
				break
			}
		}
		if !single {
			break
		}
	}
	if single {
		r.singleByte = true
		for _, p := range pairs {
			b := p.From[0]
			if b < 64 {
				r.loMask |= 1 << b
			} else {
				r.hiMask |= 1 << (b - 64)
			}
			r.table[b] = p.To
		}
		return r
	}
	// Check shared first-byte guard (e.g. all patterns start with '\\' or '&').
	if len(pairs) > 0 && len(pairs[0].From) > 0 {
		lead := pairs[0].From[0]
		allLead := true
		for _, p := range pairs[1:] {
			if len(p.From) == 0 || p.From[0] != lead {
				allLead = false
				break
			}
		}
		if allLead {
			r.hasLead = true
			r.lead = lead
		}
	}
	return r
}

func (r *ReplaceSeq) hasSpecialByte(b byte) bool {
	if b < 64 {
		return r.loMask&(1<<b) != 0
	}
	if b < 128 {
		return r.hiMask&(1<<(b-64)) != 0
	}
	return false
}

// Apply returns s after applying every replacement in sequence, with 0 allocations when clean.
func (r *ReplaceSeq) Apply(s string) string {
	if r.singleByte {
		first := -1
		for i := 0; i < len(s); i++ {
			if r.hasSpecialByte(s[i]) {
				first = i
				break
			}
		}
		if first < 0 {
			return s
		}
		var out strings.Builder
		out.Grow(len(s) + 16)
		r.writeSingleFrom(&out, s, first)
		return out.String()
	}
	if r.hasLead && strings.IndexByte(s, r.lead) < 0 {
		return s
	}
	for _, p := range r.pairs {
		s = strings.ReplaceAll(s, p.From, p.To)
	}
	return s
}

// WriteTo writes the replaced form of s directly into dst without allocating an intermediate
// string on single-byte replacement chains (e.g. XML/HTML escaping inside `written__into`).
func (r *ReplaceSeq) WriteTo(dst *Builder, s string) {
	if r.singleByte {
		first := -1
		for i := 0; i < len(s); i++ {
			if r.hasSpecialByte(s[i]) {
				first = i
				break
			}
		}
		if first < 0 {
			dst.b.WriteString(s)
			return
		}
		r.writeSingleFrom(&dst.b, s, first)
		return
	}
	dst.b.WriteString(r.Apply(s))
}

func (r *ReplaceSeq) writeSingleFrom(out *strings.Builder, s string, first int) {
	start := 0
	for i := first; i < len(s); i++ {
		if b := s[i]; r.hasSpecialByte(b) {
			if i > start {
				out.WriteString(s[start:i])
			}
			out.WriteString(r.table[b])
			start = i + 1
		}
	}
	if start < len(s) {
		out.WriteString(s[start:])
	}
}
