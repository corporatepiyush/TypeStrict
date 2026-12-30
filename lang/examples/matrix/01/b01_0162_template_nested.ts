const f = (n: Int): string => `<${`[${n}]`}>`;
export const main: Main = Do(function* () {
  yield* print(f(5));
  yield* print(`${f(1)}${f(2)}`);
  yield* print(``);
  yield* print(`a\`b`);
  yield* print(`$ {} $x`);
  return yield* print(`${1}${2}${"s"}${true}${0.5}`);
});
