// A secret cannot be printed, concatenated, compared with `===`, sent over a channel as
// text or written out: the only way to the value is `reveal`, which names its reason.
// Imported by name: `import { ... } from "std/secrets"`.
declare module "std/secrets" {
  const secretBrand: unique symbol;
  interface Secret<T> {
    readonly [secretBrand]: () => T;
    reveal<R extends string>(why: R & LiteralText<R>): T;
    readonly matches: (guess: T) => boolean; // takes the same time wherever the guess differs
    map<U>(f: (value: T) => U): Secret<U>; // still secret
  }
  function secret<T extends string>(value: T): Secret<string>;
  // A derived schema reads a `Secret<string>` field and writes it as "[secret]".
}
