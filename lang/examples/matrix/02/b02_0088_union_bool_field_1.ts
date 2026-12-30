type Reply = { ok: true; value: Int } | { ok: false; why: string };
const read = (r: Reply): string => r.ok ? r.value.show() : r.why;
export const main: Main = Do(function* () {
const r: Reply = { ok: false, why: "no" };
  yield* print(read(r));
  return yield* print(show(r));
});
