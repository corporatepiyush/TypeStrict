type Res = { code: 200; body: string } | { code: 404 } | { code: 500; why: string };
const read = (r: Res): string => match(r).case({ code: 200 }, (v) => v.body).case({ code: 404 }, (_) => "missing").case({ code: 500 }, (v) => v.why).end();
export const main: Main = Do(function* () {
const r: Res = { code: 500, why: "boom" };
  yield* print(read(r));
  yield* print(r.code);
  return yield* print(r === r);
});
