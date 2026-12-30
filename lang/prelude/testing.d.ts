// Tests. `langc test file.ts` runs every exported `TestCase` of the file, in the order written,
// and says which failed and why. A trap inside a test fails that test and no other.
declare module "std/testing" {
  const testBrand: unique symbol;
  interface TestCase {
    readonly [testBrand]: "test";
  }
  interface Verdict {
    readonly [testBrand]: "verdict";
  }
  function test(name: string, check: () => Verdict): TestCase;
  // where finding out takes doing something: reading a file, asking a server
  // an error fails it; it is given no services, so it provides what it uses, as `main` does
  function testing<E, F extends BuiltinEffect>(name: string, work: IO<Verdict, E, F>): TestCase;
  // a list known to have items is compared with any list
  type Plain<T> = T extends NonEmptyList<infer Item> ? List<Item> : T;
  // equal as `===` is, and said with both values where they are not
  function expect<T>(
    actual: T, expected: NoInfer<Plain<T>> & ([T] extends [Bytes] ? unknown
      : [Opaque<T>] extends [never] ? unknown : CompileError<"these cannot be compared: a value that may hold a function has no equality">),
  ): Verdict;
  function truth(condition: boolean): Verdict;
  function every(...verdicts: Verdict[]): Verdict; // all of them, or the first that fails
}
