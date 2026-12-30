// Synthetic email, username, and ZIP input validation (JetStream 3.0 / SunSpider string-validate-input).
const letters: List<string> = list(
  "a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m",
  "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z",
);
const digits: List<string> = list("0", "1", "2", "3", "4", "5", "6", "7", "8", "9");

const emailRe = regex("(?<user>[a-zA-Z0-9._-]+)@(?<host>[a-zA-Z0-9_-]+)(?<subhost>\\.?[a-zA-Z0-9_-]*)\\.(?<tld>[a-zA-Z]{2,3})");
const usernameRe = regex("(?<name>[a-z]{6})");
const zipValidRe = regex("(?<digits>[0-9]{1,5})");

const nextSeed = (seed: Int): Int => (seed * 48271 + 12345) % 2147483647;

type Gen = { readonly text: string; readonly seed: Int };

const makeNameLoop = (i: Int, n: Int, seed: Int, acc: string): Gen => {
  const s1 = nextSeed(seed);
  const idx = s1.shiftRight(16) % 26;
  return i >= n ? { text: acc, seed: seed } : makeNameLoop(i + 1, n, s1, acc + letters.at(idx));
};

const makeNumberLoop = (i: Int, n: Int, seed: Int, acc: string): Gen => {
  const s1 = nextSeed(seed);
  const idx = s1.shiftRight(16) % 9;
  return i >= n ? { text: acc, seed: seed } : makeNumberLoop(i + 1, n, s1, acc + digits.at(idx));
};

type EmailAcc = {
  readonly seed: Int;
  readonly validEmails: Int;
  readonly invalidEmails: Int;
  readonly validUsers: Int;
  readonly resultChars: Int;
};

const validateEmails = (k: Int, limit: Int, st: EmailAcc): EmailAcc => {
  const gen = makeNameLoop(0, 6, st.seed, "");
  const userOk = match(usernameRe.parse(gen.text), { some: () => 1, none: () => 0 });
  const email = k % 2 !== 0 ? gen.text + "@mac.com" : gen.text + "(at)mac.com";
  const matched = match(emailRe.parse(email), { some: () => true, none: () => false });
  const msg = matched
    ? email + " appears to be a valid email address."
    : email + " does NOT appear to be a valid email address.";
  return k >= limit
    ? st
    : validateEmails(k + 1, limit, {
        seed: gen.seed,
        validEmails: st.validEmails + (matched ? 1 : 0),
        invalidEmails: st.invalidEmails + (matched ? 0 : 1),
        validUsers: st.validUsers + userOk,
        resultChars: st.resultChars + 1 + msg.length(),
      });
};

type ZipCheck = { readonly good: boolean; readonly chars: Int; readonly badChars: Int };

const scanZipBytes = (b: Bytes, i: Int, len: Int, zip: string, acc: ZipCheck): ZipCheck => {
  const ch = b.at(i).orElse(0);
  const isBad = ch < 48 || ch > 57;
  const msgLen = isBad ? 1 + zip.length() + 18 : 0; // "\n" + zip + " contains letters."
  return i >= len
    ? acc
    : scanZipBytes(b, i + 1, len, zip, {
        good: isBad ? false : acc.good,
        chars: acc.chars + msgLen,
        badChars: acc.badChars + (isBad ? 1 : 0),
      });
};

type ZipAcc = {
  readonly seed: Int;
  readonly validZips: Int;
  readonly invalidZips: Int;
  readonly badCharCount: Int;
  readonly resultChars: Int;
};

const validateZips = (s: Int, limit: Int, st: ZipAcc): ZipAcc => {
  const gen = makeNumberLoop(0, 4, st.seed, "");
  const zip = s % 2 !== 0 ? gen.text + "xyz" : gen.text + "7";
  const b = utf8(zip);
  const scan = scanZipBytes(b, 0, b.length(), zip, { good: true, chars: 0, badChars: 0 });
  const tooLong = scan.good && zip.length() > 5;
  const regexOk = match(zipValidRe.parse(zip), { some: () => true, none: () => false });
  const finalGood = scan.good && !tooLong && regexOk;
  const extraMsg = tooLong
    ? "\n" + zip + " is longer than five characters."
    : finalGood
      ? "\n" + zip + " appears to be a valid ZIP code."
      : "";
  return s >= limit
    ? st
    : validateZips(s + 1, limit, {
        seed: gen.seed,
        validZips: st.validZips + (finalGood ? 1 : 0),
        invalidZips: st.invalidZips + (finalGood ? 0 : 1),
        badCharCount: st.badCharCount + scan.badChars,
        resultChars: st.resultChars + scan.chars + extraMsg.length(),
      });
};

const run = (): string => {
  const n = 50000;
  const e = validateEmails(0, n, { seed: 1234567, validEmails: 0, invalidEmails: 0, validUsers: 0, resultChars: 0 });
  const z = validateZips(0, n, { seed: e.seed, validZips: 0, invalidZips: 0, badCharCount: 0, resultChars: e.resultChars });
  return `${e.validEmails.show()} ${e.invalidEmails.show()} ${e.validUsers.show()} ${z.validZips.show()} ${z.invalidZips.show()} ${z.badCharCount.show()} ${z.resultChars.show()} ${z.seed.show()}`;
};

export const main: Main = run();
