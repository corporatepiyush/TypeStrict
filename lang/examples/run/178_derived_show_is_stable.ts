type R = { url: string; items: List<Int> };
const d = derive<R>();
type Q = { seen: Dict<Int, Int> };
const q = derive<Q>();
export const main: Main = print(
  d.show({ url: "http://a", items: list(1, 2).append(3) }),
  d.show({ url: "x", items: range(0, 9).append(9) }),
  q.show({ seen: dict<Int, Int>().set(1, 2) }),
);
