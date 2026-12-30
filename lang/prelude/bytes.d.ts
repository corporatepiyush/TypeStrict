// Immutable bytes, for wire formats and binary files. Nothing is read out of range: what may
// not be there says Option.
interface Bytes extends Inert {
  length(): Int;
  at(index: Int): Option<Int>; // 0..255
  slice(from: Int, to: Int): Bytes; // clamped to what there is
  concat(other: Bytes): Bytes;
  indexOf(part: Bytes): Option<Int>;
  startsWith(part: Bytes): boolean;
  split(separator: Bytes): List<Bytes>;
  text(): Option<string>; // none unless it is UTF-8
  int16At(index: Int): Option<Int>; // big-endian, signed
  int32At(index: Int): Option<Int>;
  xor(other: Bytes): Bytes; // traps unless the lengths agree
  base64(): string;
  hex(): string;
}
declare const noBytes: Bytes;
declare function utf8(text: string): Bytes;
declare function byteOf(value: Byte): Bytes; // the type says it is one byte: nothing to check
// big-endian, signed and unsigned: the type says the number fits, so there is nothing to trap on
declare function int16be(value: Integer<"i16">): Bytes;
declare function word16be(value: Integer<"u16">): Bytes;
declare function int32be(value: Int32): Bytes;
declare function word32be(value: Integer<"u32">): Bytes;
declare function joinBytes(parts: List<Bytes>): Bytes;
declare function packBytes(items: List<Byte>): Bytes;
declare function fromBase64(text: string): Option<Bytes>;
declare function sha256(data: Bytes): Bytes;
declare function md5(data: Bytes): Bytes; // for old wire protocols, not for secrets
declare function hmacSha256(key: Bytes, data: Bytes): Bytes;
declare function pbkdf2Sha256(password: Bytes, salt: Bytes, rounds: Positive): Bytes; // 32 bytes
declare function randomBytes(count: Positive): IO<Bytes, never, "random">;
// Bytes from outside are still outside data: only a schema can make them a value.
declare function untrustedOf(data: Bytes): Untrusted;
// An environment variable as the text it is. (`environment` is for ones that hold JSON.)
declare function environmentText(name: string): IO<Option<string>, never, "env">;
// The words the program was started with, after its own name.
declare function programArguments(): IO<List<string>, never, "env">;
