package rt

import (
	"crypto/md5"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"os"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
	"unsafe"
)

// Bytes is immutable, so it is a string underneath: slicing shares backing storage
// with zero copies and safe concurrent reads across goroutines.
type Bytes struct{ s string }

var NoBytes = Bytes{}

// allBytes holds all 256 single-byte values in one static string so ByteOf(v)
// returns a zero-allocation 1-byte slice rather than heap-allocating per byte.
var allBytes = func() string {
	var buf [256]byte
	for i := range buf {
		buf[i] = byte(i)
	}
	return string(buf[:])
}()

// Utf8 is the bytes of a text.
func Utf8(text string) Bytes { return Bytes{text} }

// Length counts bytes, not characters.
func (b Bytes) Length() Int { return Int(len(b.s)) }

// At is the byte at i, or none. Single unsigned compare checks both i < 0 and i >= len.
func (b Bytes) At(i Int) Option[Int] {
	if uint64(i) >= uint64(len(b.s)) {
		return None[Int]()
	}
	return Some(Int(b.s[i]))
}

// ByteAt returns the byte at i, or fallback when out of range.
// Stage 2 rewrites `b.At(i).OrElse(fallback)` into ByteAt to avoid building an
// intermediate Option[Int] in hot parser/scanner loops.
func (b Bytes) ByteAt(i Int, fallback Int) Int {
	if uint64(i) < uint64(len(b.s)) {
		return Int(b.s[i])
	}
	return fallback
}

// Slice takes a range, clamped to what exists.
func (b Bytes) Slice(from, to Int) Bytes {
	n := Int(len(b.s))
	from = max(0, min(from, n))
	return Bytes{b.s[from:max(from, min(to, n))]}
}

// bytesView returns a read-only []byte view over s without copying.
// Callers MUST NOT mutate the returned slice (safe for crypto/encoding read-only APIs).
func bytesView(s string) []byte {
	if len(s) == 0 {
		return nil
	}
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

// Joining and comparing, without copying where the parts allow.
func (b Bytes) Concat(o Bytes) Bytes       { return Bytes{b.s + o.s} }
func (b Bytes) Equals(o Bytes) bool        { return b.s == o.s }
func (b Bytes) StartsWith(part Bytes) bool { return strings.HasPrefix(b.s, part.s) }
func (b Bytes) Base64() string             { return base64.StdEncoding.EncodeToString(bytesView(b.s)) }
func (b Bytes) Hex() string                { return hex.EncodeToString(bytesView(b.s)) }

// IndexOf finds a delimiter, as protocol parsing needs.
func (b Bytes) IndexOf(part Bytes) Option[Int] {
	if i := strings.Index(b.s, part.s); i >= 0 {
		return Some(Int(i))
	}
	return None[Int]()
}

// Split cuts at each separator.
func (b Bytes) Split(separator Bytes) List[Bytes] {
	if separator.s == "" {
		return List[Bytes]{Items: []Bytes{b}}
	}
	parts := strings.Split(b.s, separator.s)
	out := make([]Bytes, len(parts))
	for i, p := range parts {
		out[i] = Bytes{p}
	}
	return List[Bytes]{Items: out}
}

// Text gives a string only for valid UTF-8.
func (b Bytes) Text() Option[string] {
	if !utf8.ValidString(b.s) {
		return None[string]()
	}
	return Some(b.s)
}

// TextOr returns the UTF-8 string of b, or fallback when b is not valid UTF-8.
// Stage 2 rewrites `b.Text().OrElse(fallback)` into TextOr to avoid building Option[string].
func (b Bytes) TextOr(fallback string) string {
	if !utf8.ValidString(b.s) {
		return fallback
	}
	return b.s
}

// Int16At reads a big-endian 16-bit signed number directly from the backing string
// without allocating a temporary []byte conversion.
func (b Bytes) Int16At(i Int) Option[Int] {
	if i < 0 || i > Int(len(b.s))-2 {
		return None[Int]()
	}
	return Some(Int(int16(uint16(b.s[i])<<8 | uint16(b.s[i+1]))))
}

// Int16AtOr reads a big-endian 16-bit signed number or returns fallback without Option boxing.
func (b Bytes) Int16AtOr(i Int, fallback Int) Int {
	if i < 0 || i > Int(len(b.s))-2 {
		return fallback
	}
	return Int(int16(uint16(b.s[i])<<8 | uint16(b.s[i+1])))
}

// Int32At reads a big-endian 32-bit signed number directly from the backing string
// without allocating a temporary []byte conversion.
func (b Bytes) Int32At(i Int) Option[Int] {
	if i < 0 || i > Int(len(b.s))-4 {
		return None[Int]()
	}
	return Some(Int(int32(uint32(b.s[i])<<24 | uint32(b.s[i+1])<<16 | uint32(b.s[i+2])<<8 | uint32(b.s[i+3]))))
}

// Int32AtOr reads a big-endian 32-bit signed number or returns fallback without Option boxing.
// Stage 2 rewrites `b.Int32At(i).OrElse(fallback)` into Int32AtOr so helpers like
// `crypto_sha1.wordAt` stay well under Go's inline cost budget (cost ~25 vs 84).
func (b Bytes) Int32AtOr(i Int, fallback Int) Int {
	if i < 0 || i > Int(len(b.s))-4 {
		return fallback
	}
	return Int(int32(uint32(b.s[i])<<24 | uint32(b.s[i+1])<<16 | uint32(b.s[i+2])<<8 | uint32(b.s[i+3])))
}

// Xor combines equal lengths, for ciphers and authentication, 8 bytes at a time
// without a second O(n) string copy.
func (b Bytes) Xor(o Bytes) Bytes {
	n := len(b.s)
	if n != len(o.s) {
		Trap("xor of different lengths")
	}
	if n == 0 {
		return NoBytes
	}
	out := make([]byte, n)
	bs, os := b.s, o.s
	i := 0
	for ; i+8 <= n; i += 8 {
		w1 := binary.LittleEndian.Uint64(bytesView(bs[i : i+8]))
		w2 := binary.LittleEndian.Uint64(bytesView(os[i : i+8]))
		binary.LittleEndian.PutUint64(out[i:i+8], w1^w2)
	}
	for ; i < n; i++ {
		out[i] = bs[i] ^ os[i]
	}
	return Bytes{unsafe.String(unsafe.SliceData(out), n)}
}

// Writers of fixed-width numbers for wire formats.
// ByteOf slices into the static 256-byte allBytes table (0 heap allocations).
func ByteOf(v U8) Bytes { return Bytes{allBytes[v : uint16(v)+1]} }

// Bytes2, Bytes3, Bytes4 pack small fixed-size byte literals directly from the stack
// with zero intermediate List[U8] slice allocation (used by fastBytes for wire headers).
func Bytes2(b0, b1 U8) Bytes {
	var b = [2]byte{byte(b0), byte(b1)}
	return Bytes{string(b[:])}
}
func Bytes3(b0, b1, b2 U8) Bytes {
	var b = [3]byte{byte(b0), byte(b1), byte(b2)}
	return Bytes{string(b[:])}
}
func Bytes4(b0, b1, b2, b3 U8) Bytes {
	var b = [4]byte{byte(b0), byte(b1), byte(b2), byte(b3)}
	return Bytes{string(b[:])}
}

func Int16be(v I16) Bytes  { return two(uint16(v)) }
func Word16be(v U16) Bytes { return two(uint16(v)) }
func Int32be(v I32) Bytes  { return four(uint32(v)) }
func Word32be(v U32) Bytes { return four(uint32(v)) }

// two and four write a number on the stack, so only the string is allocated.
func two(v uint16) Bytes {
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], v)
	return Bytes{string(b[:])}
}

func four(v uint32) Bytes {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	return Bytes{string(b[:])}
}

// JoinBytes concatenates many parts with one allocation.
func JoinBytes(parts List[Bytes]) Bytes {
	n := 0
	for _, p := range parts.Items {
		n += len(p.s)
	}
	var out strings.Builder
	out.Grow(n)
	for _, p := range parts.Items {
		out.WriteString(p.s)
	}
	return Bytes{out.String()}
}

// FromBase64 decodes strictly (rejecting non-canonical padding and embedded CR/LF), or none (`RT21`).
func FromBase64(text string) Option[Bytes] {
	if strings.ContainsAny(text, "\r\n") {
		return None[Bytes]()
	}
	b, err := base64.StdEncoding.Strict().DecodeString(text)
	if err != nil {
		return None[Bytes]()
	}
	return Some(Bytes{string(b)})
}

var sha256Pool = sync.Pool{
	New: func() any { return sha256.New() },
}

// Digests and keyed hashes, used for signatures and password checks.
// Uses zero-copy read-only views into immutable Bytes strings and a single output allocation.
func Sha256(data Bytes) Bytes {
	sum := sha256.Sum256(bytesView(data.s))
	return Bytes{string(sum[:])}
}

// Sha256Concat2 hashes a || b without allocating an intermediate concatenated buffer.
// Short inputs (<= 512 bytes, covering HMAC, HKDF, and Merkle nodes) hash directly
// from a stack buffer via hardware-accelerated sha256.Sum256; longer inputs stream
// through a pooled sha256.Hash.
func Sha256Concat2(a, b Bytes) Bytes {
	n := len(a.s) + len(b.s)
	if n <= 512 {
		var buf [512]byte
		copy(buf[:], a.s)
		copy(buf[len(a.s):], b.s)
		sum := sha256.Sum256(buf[:n])
		return Bytes{string(sum[:])}
	}
	h := sha256Pool.Get().(hash.Hash)
	h.Reset()
	h.Write(bytesView(a.s))
	h.Write(bytesView(b.s))
	var sum [sha256.Size]byte
	h.Sum(sum[:0])
	sha256Pool.Put(h)
	return Bytes{string(sum[:])}
}

// Sha256Concat3 hashes a || b || c without allocating an intermediate concatenated buffer.
func Sha256Concat3(a, b, c Bytes) Bytes {
	n := len(a.s) + len(b.s) + len(c.s)
	if n <= 512 {
		var buf [512]byte
		off := copy(buf[:], a.s)
		off += copy(buf[off:], b.s)
		copy(buf[off:], c.s)
		sum := sha256.Sum256(buf[:n])
		return Bytes{string(sum[:])}
	}
	h := sha256Pool.Get().(hash.Hash)
	h.Reset()
	h.Write(bytesView(a.s))
	h.Write(bytesView(b.s))
	h.Write(bytesView(c.s))
	var sum [sha256.Size]byte
	h.Sum(sum[:0])
	sha256Pool.Put(h)
	return Bytes{string(sum[:])}
}

func Md5(data Bytes) Bytes {
	sum := md5.Sum(bytesView(data.s))
	return Bytes{string(sum[:])}
}

// HmacSha256 computes RFC 2104 HMAC-SHA256 without heap-allocating hmac.New / sha256.New
// state objects: pad blocks live on the stack, messages <= 448 bytes use a stack buffer +
// sha256.Sum256, and larger messages stream through sha256Pool.
func HmacSha256(key, data Bytes) Bytes {
	var kBlock, ipad, opad [sha256.BlockSize]byte
	if len(key.s) > sha256.BlockSize {
		ks := sha256.Sum256(bytesView(key.s))
		copy(kBlock[:], ks[:])
	} else {
		copy(kBlock[:], key.s)
	}
	for i := range sha256.BlockSize {
		ipad[i] = kBlock[i] ^ 0x36
		opad[i] = kBlock[i] ^ 0x5c
	}
	var inner [sha256.Size]byte
	if len(data.s) <= 448 {
		var buf [512]byte
		copy(buf[:sha256.BlockSize], ipad[:])
		copy(buf[sha256.BlockSize:], data.s)
		inner = sha256.Sum256(buf[:sha256.BlockSize+len(data.s)])
	} else {
		h := sha256Pool.Get().(hash.Hash)
		h.Reset()
		h.Write(ipad[:])
		h.Write(bytesView(data.s))
		h.Sum(inner[:0])
		sha256Pool.Put(h)
	}
	var outerBuf [sha256.BlockSize + sha256.Size]byte
	copy(outerBuf[:sha256.BlockSize], opad[:])
	copy(outerBuf[sha256.BlockSize:], inner[:])
	outer := sha256.Sum256(outerBuf[:])
	return Bytes{string(outer[:])}
}

// Pbkdf2Sha256 derives a key from a password, with the slowness that protects it.
func Pbkdf2Sha256(password, salt Bytes, rounds Int) Bytes {
	if rounds > 10_000_000 {
		Trap("pbkdf2Sha256: at most 10,000,000 rounds")
	}
	key, err := pbkdf2.Key(sha256.New, password.s, bytesView(salt.s), int(rounds), 32)
	if err != nil {
		Trap("pbkdf2Sha256: " + err.Error())
	}
	return Bytes{unsafe.String(unsafe.SliceData(key), len(key))}
}

// RandomBytes is cryptographic randomness, as an effect.
func RandomBytes(count Int) IO[Bytes] {
	return func(env Env) (Bytes, any) {
		if count > maxInput {
			Trap("randomBytes: too many")
		}
		out := make([]byte, count)
		rand.Read(out)
		return Bytes{string(out)}, nil
	}
}

// UntrustedOf marks bytes as outside input that must be parsed before use.
func UntrustedOf(data Bytes) Untrusted { return Untrusted{[]byte(data.s)} }

// EnvironmentText reads a variable from the environment.
func EnvironmentText(name string) IO[Option[string]] {
	return func(env Env) (Option[string], any) {
		if v, ok := os.LookupEnv(name); ok {
			return Some(v), nil
		}
		return None[string](), nil
	}
}

// ProgramArguments is what the program was started with, after its own name.
func ProgramArguments() IO[List[string]] {
	return func(Env) (List[string], any) { return List[string]{Items: slices.Clone(os.Args[1:])}, nil }
}

// PackBytes makes bytes of a list of them without a second O(n) string copy.
// Because `out` is freshly allocated here and never escapes, converting it to an
// immutable string via unsafe.String is memory-safe and halves allocation + memcpy cost.
func PackBytes(items List[U8]) Bytes {
	n := len(items.Items)
	if n == 0 {
		return NoBytes
	}
	out := make([]byte, n)
	for i, v := range items.Items {
		out[i] = byte(v)
	}
	return Bytes{unsafe.String(unsafe.SliceData(out), n)}
}

// GenerateBytes constructs n bytes directly from f(0)..f(n-1) in a single allocation.
// Stage 2 fuses `rt.PackBytes(rt.Generate(n, f))` into GenerateBytes, avoiding both
// the intermediate List[U8] allocation and the second string copy.
func GenerateBytes(n Int, f func(Int) U8) Bytes {
	if n <= 0 {
		return NoBytes
	}
	out := make([]byte, n)
	for i := Int(0); i < n; i++ {
		out[i] = byte(f(i))
	}
	return Bytes{unsafe.String(unsafe.SliceData(out), len(out))}
}

// RepeatBytes repeats b n times in one O(n*len(b)) allocation.
// Stage 2 lowers O(n^2) recursive byte-padding functions like `zeros(n)` to RepeatBytes.
func RepeatBytes(b Bytes, n Int) Bytes {
	if n <= 0 || len(b.s) == 0 {
		return NoBytes
	}
	return Bytes{strings.Repeat(b.s, int(n))}
}

// ConcatBytes is `a.concat(b).concat(c)` in one allocation instead of one for each link.
func ConcatBytes(parts ...Bytes) Bytes {
	n := 0
	for _, p := range parts {
		n += len(p.s)
	}
	var out strings.Builder
	out.Grow(n)
	for _, p := range parts {
		out.WriteString(p.s)
	}
	return Bytes{out.String()}
}
