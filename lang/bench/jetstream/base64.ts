// Base64 encoded and decoded by hand (SunSpider's string-base64).
const alphabet = utf8("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/");
const letter = (n: Int): Byte => alphabet.at(n).orElse(0).toByteWrapping();
const encode = (data: Bytes, i: Int, out: List<Byte>): List<Byte> => {
  const n = data.at(i).orElse(0).shiftLeft(16).or(data.at(i + 1).orElse(0).shiftLeft(8)).or(data.at(i + 2).orElse(0));
  return i < data.length()
    ? encode(data, i + 3, out.append(letter(n.shiftRight(18))).append(letter(n.shiftRight(12).and(63))).append(letter(n.shiftRight(6).and(63))).append(letter(n.and(63))))
    : out;
};
const value = (c: Int): Int =>
  c >= 65 && c <= 90 ? c - 65
  : c >= 97 && c <= 122 ? c - 71
  : c >= 48 && c <= 57 ? c + 4
  : c === 43 ? 62 : 63;
const decode = (text: Bytes, i: Int, out: List<Byte>): List<Byte> => {
  const at = (k: Int): Int => value(text.at(i + k).orElse(0));
  const n = at(0).shiftLeft(18).or(at(1).shiftLeft(12)).or(at(2).shiftLeft(6)).or(at(3));
  return i < text.length()
    ? decode(text, i + 4, out.append(n.shiftRight(16).toByteWrapping()).append(n.shiftRight(8).toByteWrapping()).append(n.toByteWrapping()))
    : out;
};
const source = (n: Int): Bytes => packBytes(generate(n.natural().orElse(0), (i) => (i * 31 + 7).toByteWrapping()));
const round = (data: Bytes, n: Int, total: Int): string => {
  const text = packBytes(encode(data, 0, list<Byte>()));
  const back = packBytes(decode(text, 0, list<Byte>()));
  const same = back === data;
  return n <= 0 ? `${total.show()} ${text.length().show()} ${text.slice(0, 16).text().orElse("")}`
    : round(data, n - 1, same ? total + back.length() : total);
};
export const main: Main = round(source(300000), 20, 0);
