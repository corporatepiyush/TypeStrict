// An XML reader and writer: elements, attributes, entities, comments, CDATA and self-closing
// tags, with a mismatched tag reported where it is. A catalogue is written, read and queried.
type Node =
  | { tag: "element"; name: string; attributes: List<Attribute>; children: List<Node> }
  | { tag: "text"; text: string };
type Attribute = { name: string; value: string };
type Bad = { at: Int; what: string };
type Read = { node: Node; next: Int };
type Word = { word: string; next: Int };
type Head = { attributes: List<Attribute>; next: Int };

const byte_ = (data: Bytes, i: Int): Int => data.at(i).orElse(0);
const blank = (c: Int): boolean => c === 32 || c === 10 || c === 9 || c === 13;
const space = (data: Bytes, i: Int): Int => blank(byte_(data, i)) ? space(data, i + 1) : i;
const bad = <T>(at: Int, what: string): Result<T, Bad> => err<Bad, T>({ at: at, what: what });
const starts = (data: Bytes, i: Int, spelled: Bytes): boolean => data.slice(i, i + spelled.length()) === spelled;
const find = (data: Bytes, i: Int, spelled: Bytes): Int =>
  data.length() <= i ? -1 : starts(data, i, spelled) ? i : find(data, i + 1, spelled);
const piece = (data: Bytes, from: Int, to: Int): string => data.slice(from, to).text().orElse("");

const nameByte = (c: Int): boolean =>
  (c >= 97 && c <= 122) || (c >= 65 && c <= 90) || (c >= 48 && c <= 57)
  || c === 45 || c === 95 || c === 46 || c === 58 || c >= 128;
const nameEnd = (data: Bytes, i: Int): Int => nameByte(byte_(data, i)) ? nameEnd(data, i + 1) : i;
const name_ = (data: Bytes, at: Int): Result<Word, Bad> => {
  const end = nameEnd(data, at);
  return at < end ? ok<Word, Bad>({ word: piece(data, at, end), next: end }) : bad<Word>(at, "expected a name");
};

const unescape = (s: string): string =>
  s.contains("&") ? s.replace("&lt;", "<").replace("&gt;", ">").replace("&quot;", "\"").replace("&apos;", "'").replace("&amp;", "&") : s;
const escape = (s: string): string =>
  s.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;").replace("\"", "&quot;");

const attributes = (data: Bytes, i: Int, seen: List<Attribute>): Result<Head, Bad> => {
  const at = space(data, i);
  const c = byte_(data, at);
  return c === 47 || c === 62 ? ok<Head, Bad>({ attributes: seen, next: at })
    : Do(function* () {
        const name = yield* name_(data, at);
        const equals = space(data, name.next);
        const open = space(data, equals + 1);
        const quote = byte_(data, open);
        const close = find(data, open + 1, byteOf(quote.toByteWrapping()));
        return yield* byte_(data, equals) !== 61 || !(quote === 34 || quote === 39) ? bad<Head>(equals, "expected = and a quoted value")
          : close < 0 ? bad<Head>(open, "the value does not end")
          : attributes(data, close + 1, seen.append({ name: name.word, value: unescape(piece(data, open + 1, close)) }));
      });
};

// at is the `<` of an element
const element = (data: Bytes, at: Int): Result<Read, Bad> => Do(function* () {
  const name = yield* name_(data, at + 1);
  const head = yield* attributes(data, name.next, list<Attribute>());
  return yield* starts(data, head.next, utf8("/>")) ? ok<Read, Bad>({ node: { tag: "element", name: name.word, attributes: head.attributes, children: list<Node>() }, next: head.next + 2 })
    : byte_(data, head.next) === 62 ? content(data, head.next + 1, name.word, head.attributes, list<Node>())
    : bad<Read>(head.next, "expected > or />");
});

const content = (data: Bytes, i: Int, name: string, given: List<Attribute>, children: List<Node>): Result<Read, Bad> =>
  data.length() <= i ? bad<Read>(i, `<${name}> is never closed`)
  : starts(data, i, utf8("</")) ? closing(data, i, name, given, children)
  : starts(data, i, utf8("<!--")) ? skipped(data, i, utf8("-->"), name, given, children)
  : starts(data, i, utf8("<![CDATA[")) ? cdata(data, i + 9, name, given, children)
  : byte_(data, i) === 60 ? element(data, i).andThen((child) => content(data, child.next, name, given, children.append(child.node)))
  : characters(data, i, name, given, children);

const closing = (data: Bytes, i: Int, name: string, given: List<Attribute>, children: List<Node>): Result<Read, Bad> => {
  const end = nameEnd(data, i + 2);
  const found = piece(data, i + 2, end);
  const last = space(data, end);
  return found !== name ? bad<Read>(i, `</${found}> closes <${name}>`)
    : byte_(data, last) !== 62 ? bad<Read>(last, "expected >")
    : ok<Read, Bad>({ node: { tag: "element", name: name, attributes: given, children: children }, next: last + 1 });
};
const skipped = (data: Bytes, i: Int, until: Bytes, name: string, given: List<Attribute>, children: List<Node>): Result<Read, Bad> => {
  const end = find(data, i, until);
  return end < 0 ? bad<Read>(i, "a comment does not end") : content(data, end + until.length(), name, given, children);
};
const cdata = (data: Bytes, i: Int, name: string, given: List<Attribute>, children: List<Node>): Result<Read, Bad> => {
  const end = find(data, i, utf8("]]>"));
  return end < 0 ? bad<Read>(i, "CDATA does not end")
    : content(data, end + 3, name, given, children.append({ tag: "text", text: piece(data, i, end) }));
};
const characters = (data: Bytes, i: Int, name: string, given: List<Attribute>, children: List<Node>): Result<Read, Bad> => {
  const next = find(data, i, utf8("<"));
  const end = next < 0 ? data.length() : next;
  const raw = piece(data, i, end);
  return content(data, end, name, given, raw.trim().length() === 0 ? children : children.append({ tag: "text", text: unescape(raw) }));
};

const prologue = (data: Bytes, i: Int): Int => {
  const at = space(data, i);
  return starts(data, at, utf8("<?")) ? prologue(data, find(data, at, utf8("?>")) + 2)
    : starts(data, at, utf8("<!--")) ? prologue(data, find(data, at, utf8("-->")) + 3)
    : at;
};
const parse = (data: Bytes): Result<Node, Bad> => {
  const at = prologue(data, 0);
  return byte_(data, at) === 60 ? element(data, at).map((r) => r.node) : bad<Node>(at, "expected an element");
};

const written = (n: Node): string => match(n, {
  text: (t) => escape(t.text),
  element: (e) => {
    const head = join(e.attributes.map((a) => ` ${a.name}="${escape(a.value)}"`), "");
    return e.children.len() === 0 ? `<${e.name}${head}/>` : `<${e.name}${head}>${join(e.children.map(written), "")}</${e.name}>`;
  },
});

const element_ = (name: string, given: List<Attribute>, children: List<Node>): Node => ({ tag: "element", name: name, attributes: given, children: children });
const leaf = (name: string, body: string): Node => element_(name, list<Attribute>(), list<Node>({ tag: "text", text: body }));
const book = (i: Int): Node => element_("book", list<Attribute>(
  { name: "id", value: `b${i.show()}` },
  { name: "year", value: (i % 40 + 1985).show() },
  { name: "genre", value: i % 4 === 0 ? "logic" : i % 4 === 1 ? "systems" : "fiction" },
), list<Node>(
  leaf("title", `Volume ${i.show()} <of> "many" & more`),
  leaf("price", (i % 90 + 10).show()),
  element_("stock", list<Attribute>({ name: "count", value: (i % 7).show() }), list<Node>()),
));
const catalogue = (n: Int): Node => element_("catalogue", list<Attribute>(), range(0, n).map(book));

const attribute = (given: List<Attribute>, name: string): string =>
  given.find((a) => a.name === name).map((a) => a.value).orElse("");
const named = (name: string, n: Node): boolean => match(n, { element: (e) => e.name === name, text: () => false });
const inside = (n: Node): List<Node> => match(n, { element: (e) => e.children, text: () => list<Node>() });
const attributeOf = (n: Node, name: string): string => match(n, { element: (e) => attribute(e.attributes, name), text: () => "" });
const textOf = (n: Node): string => match(n, { text: (t) => t.text, element: (e) => join(e.children.map(textOf), "") });
const child = (n: Node, name: string): string => inside(n).find((c) => named(name, c)).map(textOf).orElse("");

// the price of everything in stock, by genre
const query = (root: Node): string => {
  const totals = inside(root).fold(dict<string, Int>(), (acc: Dict<string, Int>, b) => {
    const genre = attributeOf(b, "genre");
    const price = child(b, "price").parseInt().orElse(0);
    const count = inside(b).find((c) => named("stock", c)).map((s) => attributeOf(s, "count").parseInt().orElse(0)).orElse(0);
    return acc.set(genre, acc.get(genre).orElse(0) + price * count);
  });
  return join(totals.keys().map((k) => `${k}=${totals.get(k).orElse(0).show()}`), " ");
};

const round = (data: Bytes, n: Int, last: string): string => n <= 0 ? last : match(parse(data), {
  ok: (r) => {
    const again = written(r.value);
    return round(data, n - 1, `books=${inside(r.value).len().show()} ${query(r.value)} same=${text(utf8(again) === data)}`);
  },
  err: (e) => `error at ${e.error.at.show()}: ${e.error.what}`,
});

const trial = (source: string): string => match(parse(utf8(source)), {
  ok: (r) => `ok ${written(r.value)}`,
  err: (e) => `at ${e.error.at.show()}: ${e.error.what}`,
});

const run = (): string => {
  const data = utf8(written(catalogue(6000)));
  const trials = list(
    "<?xml version=\"1.0\"?><!-- c --><a x='1'><b/>t &amp; u<![CDATA[<raw>]]></a>", "<a><b></a></b>", "<a>", "<a x=1/>",
    "<a x=\"1/>", "plain", "<a><!-- </a>",
  );
  return `bytes=${data.length().show()} ${round(data, 3, "")}\n${join(trials.map(trial), "\n")}`;
};
export const main: Main = run();
