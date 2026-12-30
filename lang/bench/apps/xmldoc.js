// The same XML reader and writer in idiomatic JavaScript.
class Bad extends Error { constructor(at, what) { super(what); this.at = at; } }
const bad = (at, what) => { throw new Bad(at, what); };
const blank = (c) => c === 32 || c === 10 || c === 9 || c === 13;
const nameByte = (c) => (c >= 97 && c <= 122) || (c >= 65 && c <= 90) || (c >= 48 && c <= 57) || c === 45 || c === 95 || c === 46 || c === 58 || c >= 128;
const unescape = (s) => (s.includes("&") ? s.replaceAll("&lt;", "<").replaceAll("&gt;", ">").replaceAll("&quot;", '"').replaceAll("&apos;", "'").replaceAll("&amp;", "&") : s);
const escape = (s) => s.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;");

function parse(data) {
  let i = 0;
  const starts = (s) => data.toString("latin1", i, i + s.length) === s;
  const find = (s, from) => data.indexOf(s, from);
  const space = () => { while (blank(data[i])) i++; };
  const name = () => {
    const from = i;
    while (nameByte(data[i])) i++;
    if (i === from) bad(from, "expected a name");
    return data.toString("utf8", from, i);
  };
  const element = () => {
    i++;
    const tag = name();
    const attributes = [];
    for (;;) {
      space();
      if (data[i] === 47 || data[i] === 62) break;
      const key = name();
      space();
      const equals = i;
      i++;
      space();
      const open = i;
      const quote = data[i];
      const close = data.indexOf(quote === undefined ? 0 : quote, open + 1);
      if (data[equals] !== 61 || (quote !== 34 && quote !== 39)) bad(equals, "expected = and a quoted value");
      if (close < 0) bad(open, "the value does not end");
      attributes.push([key, unescape(data.toString("utf8", open + 1, close))]);
      i = close + 1;
    }
    if (starts("/>")) { i += 2; return { tag, attributes, children: [] }; }
    if (data[i] !== 62) bad(i, "expected > or />");
    i++;
    const children = [];
    for (;;) {
      if (i >= data.length) bad(i, `<${tag}> is never closed`);
      if (starts("</")) {
        const at = i;
        i += 2;
        let end = i;
        while (nameByte(data[end])) end++;
        const found = data.toString("utf8", i, end);
        i = end;
        space();
        if (found !== tag) bad(at, `</${found}> closes <${tag}>`);
        if (data[i] !== 62) bad(i, "expected >");
        i++;
        return { tag, attributes, children };
      }
      if (starts("<!--")) {
        const end = find("-->", i);
        if (end < 0) bad(i, "a comment does not end");
        i = end + 3;
      } else if (starts("<![CDATA[")) {
        i += 9;
        const end = find("]]>", i);
        if (end < 0) bad(i, "CDATA does not end");
        children.push(data.toString("utf8", i, end));
        i = end + 3;
      } else if (data[i] === 60) {
        children.push(element());
      } else {
        const next = find("<", i);
        const end = next < 0 ? data.length : next;
        const raw = data.toString("utf8", i, end);
        if (raw.trim().length !== 0) children.push(unescape(raw));
        i = end;
      }
    }
  };
  for (;;) {
    space();
    if (starts("<?")) i = find("?>", i) + 2;
    else if (starts("<!--")) i = find("-->", i) + 3;
    else break;
  }
  if (data[i] !== 60) bad(i, "expected an element");
  return element();
}

const written = (n) => {
  if (typeof n === "string") return escape(n);
  const head = n.attributes.map(([k, v]) => ` ${k}="${escape(v)}"`).join("");
  return n.children.length === 0 ? `<${n.tag}${head}/>` : `<${n.tag}${head}>${n.children.map(written).join("")}</${n.tag}>`;
};
const leaf = (tag, body) => ({ tag, attributes: [], children: [body] });
const book = (i) => ({ tag: "book", attributes: [["id", `b${i}`], ["year", String((i % 40) + 1985)], ["genre", i % 4 === 0 ? "logic" : i % 4 === 1 ? "systems" : "fiction"]], children: [
  leaf("title", `Volume ${i} <of> "many" & more`), leaf("price", String((i % 90) + 10)), { tag: "stock", attributes: [["count", String(i % 7)]], children: [] },
] });
const attr = (n, key) => n.attributes.find(([k]) => k === key)?.[1] ?? "";
const textOf = (n) => (typeof n === "string" ? n : n.children.map(textOf).join(""));
const query = (root) => {
  const totals = new Map();
  for (const b of root.children) {
    const genre = attr(b, "genre");
    const price = Number(textOf(b.children.find((c) => c.tag === "price")));
    const count = Number(attr(b.children.find((c) => c.tag === "stock"), "count"));
    totals.set(genre, (totals.get(genre) ?? 0) + price * count);
  }
  return [...totals.keys()].sort().map((k) => `${k}=${totals.get(k)}`).join(" ");
};
const trial = (source) => {
  try { return `ok ${written(parse(Buffer.from(source)))}`; }
  catch (e) { return `at ${e.at}: ${e.message}`; }
};

const data = Buffer.from(written({ tag: "catalogue", attributes: [], children: Array.from({ length: 6000 }, (_, i) => book(i)) }));
let last = "";
for (let n = 0; n < 3; n++) {
  const root = parse(data);
  last = `books=${root.children.length} ${query(root)} same=${Buffer.from(written(root)).equals(data)}`;
}
const trials = [
  '<?xml version="1.0"?><!-- c --><a x=\'1\'><b/>t &amp; u<![CDATA[<raw>]]></a>', "<a><b></a></b>", "<a>", "<a x=1/>",
  '<a x="1/>', "plain", "<a><!-- </a>",
];
console.log(`bytes=${data.length} ${last}\n${trials.map(trial).join("\n")}`);
