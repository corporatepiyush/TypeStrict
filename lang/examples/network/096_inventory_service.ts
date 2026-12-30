type Item = { sku: string; count: Int };
const item = schema<Item>();
const handle = (stock: Ref<Int>, r: Request): IO<Response, never, "task"> => match(item.decode(r.body), {
  ok: (o) => atomically(stock.update((n) => n + o.value.count).andThen(() => stock.read())).map((n) => ({ status: 200, body: schema<Int>().encode(n) })),
  err: () => pure({ status: 400, body: "bad" }),
});
const add = (url: string, count: Int): IO<Unit, NetError, "net" | "console"> => post(url, item.encode({ sku: "a1", count: count }))
  .andThen((raw) => match(schema<Int>().decode(raw), { ok: (o) => print("stock", o.value.show()), err: () => print("?") }));
export const main: Main = atomically(ref(0)).andThen((stock) =>
    withServer((r) => handle(stock, r), (url) => add(url, 5).andThen(() => add(url, 7))))
  .recover(() => print("failed"));
