const item = regex("(?<name>[a-z]+):(?<qty>\\d+)");
const total = (line: string): Int => line.split(",").map((part) => item.parse(part.trim()).map((m) => m.qty).orElse(0)).sum();
export const main: Main = Do(function* () {
  yield* print(total("a:1, b:22 ,c:333"));
  yield* print(total(""));
  return yield* print(total("a:1,b,c:x"));
});
