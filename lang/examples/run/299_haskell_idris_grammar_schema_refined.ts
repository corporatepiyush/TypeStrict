// Compiled DFA lexer + LL(1) Grammar + newtype Refinement + Schema<T> decoding + Bytes binary packing.
const evenPort = newtype<Int, "EvenPort299">("EvenPort299", (n) => n >= 1024 && n <= 65534 && n % 2 === 0);
type EvenPort = Refined<Int, "EvenPort299">;
type Endpoint = { readonly host: string; readonly port: EvenPort; readonly weight: Between<1, 10> };
const endpointSchema = schema<Endpoint>();

const L = lexer({
  space: skip("[ \\t\\n]+"),
  lbrack: "\\[",
  rbrack: "\\]",
  comma: ",",
  eq: "=",
  num: "[0-9]+",
  ident: "[a-z]+",
});

type Entry = { readonly key: string; readonly vals: List<Int> };
const numG: Grammar<Int> = L.token("num").map((t) => t.text.parseInt().orElse(0));
const listG: Grammar<List<Int>> = enclosed(L.token("lbrack"), sepBy(numG, L.token("comma")), L.token("rbrack"));
const entryG: Grammar<Entry> = L.token("ident").then(L.token("eq"), (k, _) => k.text).then(listG, (key, vals) => ({ key, vals }));
const docG: Grammar<List<Entry>> = many(entryG);

const parsed = docG.parse("alpha = [10, 20, 30] beta = [4, 5]");
const sumAll = match(parsed, {
  ok: (r) => r.value.fold(0, (acc, e) => acc + e.vals.sum()),
  err: () => -1,
});

const decodedOk = endpointSchema.decode(untrustedOf(utf8(`{"host":"api","port":8080,"weight":5}`)));
const decodedBad = endpointSchema.decode(untrustedOf(utf8(`{"host":"api","port":8081,"weight":5}`)));

const okDesc = match(decodedOk, {
  ok: (r) => {
    const p: Int = r.value.port.unwrap();
    const frame = joinBytes(list(
      word16be(p.toU16Wrapping()),
      word32be(r.value.weight.toU32Wrapping()),
      utf8(r.value.host),
    ));
    return `${r.value.host}:${p.show()}:${frame.int16At(0).orElse(0).show()}:${frame.int32At(2).orElse(0).show()}`;
  },
  err: () => "err",
});
const badTag = match(decodedBad, { ok: () => "ok", err: (e) => e.error.tag });

export const main: Main = print(sumAll.show(), okDesc, badTag, evenPort.parse(8080).map((p) => p.unwrap()).orElse(0).show());
