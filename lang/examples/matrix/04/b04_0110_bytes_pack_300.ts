const byte = (n: Int): Byte => n.toByteWrapping();
export const main: Main = Do(function* () {
const x = packBytes(range(0, 300).map((j) => byte(j * 37)));
  yield* print(x.length());
  yield* print(x.hex());
  yield* print(x.xor(x).hex());
  yield* print(show(x.slice(0, 4).text()));
  yield* print(show(x.at(2).map((v) => v + 1)));
  yield* print(joinBytes(list(x, x, noBytes)).length());
  return yield* print(joinBytes(list<Bytes>()).length());
});
