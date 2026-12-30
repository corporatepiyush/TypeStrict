// WebKit JetStream 3.0 / SunSpider: tagcloud (JS twin)
const hexDigit = (c) => (c >= 48 && c <= 57 ? c - 48 : c >= 97 && c <= 102 ? c - 87 : c >= 65 && c <= 70 ? c - 55 : -1);
class Bad extends Error { constructor(at, what) { super(what); this.at = at; } }
const bad = (at, what) => { throw new Bad(at, what); };
const simple = { 34: 34, 92: 92, 47: 47, 110: 10, 116: 9, 114: 13, 98: 8, 102: 12 };

function parse(data) {
  let i = 0;
  const space = () => { while (data[i] === 32 || data[i] === 10 || data[i] === 9 || data[i] === 13) i++; };
  const decoder = new TextDecoder("utf-8", { fatal: true });
  const hex4 = (at) => { let t = 0; for (let k = 0; k < 4; k++) { const d = hexDigit(data[at + k]); if (d < 0) return -1; t = t * 16 + d; } return t; };
  const chars = () => {
    let from = i, out = "";
    for (;;) {
      if (i >= data.length) bad(i, "the string does not end");
      const c = data[i];
      if (c === 34) { out += decoder.decode(data.subarray(from, i)); i++; return out; }
      if (c === 92) {
        out += decoder.decode(data.subarray(from, i));
        const e = data[i + 1];
        if (e === 117) {
          const code = hex4(i + 2);
          const high = code >= 0xd800 && code < 0xdc00;
          const low = high ? hex4(i + 8) : 0;
          const paired = high && low >= 0xdc00 && low < 0xe000;
          if (code < 0 || (high && !paired)) bad(i, "a bad \\u escape");
          out += String.fromCodePoint(paired ? ((code - 0xd800) << 10) + (low - 0xdc00) + 0x10000 : code);
          i += paired ? 12 : 6;
        } else if (simple[e] !== undefined) { out += String.fromCharCode(simple[e]); i += 2; }
        else bad(i, "no such escape");
        from = i;
        continue;
      }
      if (c < 32) bad(i, "a control character in a string");
      i++;
    }
  };
  const word = (spelled, value) => {
    for (let k = 0; k < spelled.length; k++) if (data[i + k] !== spelled.charCodeAt(k)) bad(i, "not a value");
    i += spelled.length;
    return value;
  };
  const value = () => {
    space();
    const c = data[i];
    if (c === 34) { i++; return chars(); }
    if (c === 91) {
      i++; space();
      const items = [];
      if (data[i] === 93) { i++; return items; }
      for (;;) {
        items.push(value());
        space();
        if (data[i] === 44) { i++; continue; }
        if (data[i] === 93) { i++; return items; }
        bad(i, "expected , or ]");
      }
    }
    if (c === 123) {
      i++; space();
      const fields = [];
      if (data[i] === 125) { i++; return { fields }; }
      for (;;) {
        space();
        if (data[i] !== 34) bad(i, "expected a name");
        i++;
        const name = chars();
        space();
        if (data[i] !== 58) bad(i, "expected :");
        i++;
        fields.push([name, value()]);
        space();
        if (data[i] === 44) { i++; continue; }
        if (data[i] === 125) { i++; return { fields }; }
        bad(i, "expected , or }");
      }
    }
    if (c === 116) return word("true", true);
    if (c === 102) return word("false", false);
    if (c === 110) return word("null", null);
    const from = i;
    while (i < data.length && "0123456789-+.eE".includes(String.fromCharCode(data[i]))) i++;
    const n = Number(data.toString("latin1", from, i));
    if (i === from || Number.isNaN(n)) bad(from, "not a value");
    return n;
  };
  const v = value();
  space();
  if (i !== data.length) bad(i, "something follows the value");
  return v;
}

const vocab = [
  "titillation", "foamless", "snarler", "multangularness", "Fesapo", "unventurous",
  "esthesioblast", "echeneidoid", "embryoctony", "undilatory", "predisregard", "allergenic",
  "uncloudy", "unforeseeably", "sturniform", "anesthetize", "ametabolia", "angiopathy",
  "sultanaship", "Frenchwise", "cerviconasal", "mercurialness", "glutelin", "venditate",
  "acred", "overblack", "Atik", "puncturer", "pukatea", "suberize",
  "Godfrey", "tetraptote", "lucidness", "tartness", "axfetch", "preacquittal",
  "matris", "hyphenate", "semifabulous", "oppressiveness", "Protococcales", "unpreventive",
  "Cordia", "Wakamba", "leaflike", "dacryoma", "inguinal", "responseless",
  "supplementarily", "emu", "countermeet", "purrer", "Corallinaceae", "speculum",
  "crimpness", "antidetonant", "topeewallah", "fidalgo", "ballant", "utriculose",
  "testata", "beltmaking", "necrotype", "ovistic", "swindlership", "augustal",
  "Titoist", "trisoctahedral", "sequestrator", "sideburns", "paraphrasia", "graminology",
  "unbay", "roofward", "lauder", "subjunctive", "subelongate", "guacimo",
  "cockade", "misgauge", "unexpensive", "chebel", "unpursuing", "kilobar",
  "obsecration", "nacarine", "spirituosity", "exostracism", "archipterygium", "monostrophic",
  "gynecide", "gladden", "throughbred", "groper", "Xenosaurus", "photoetcher",
  "glucosid", "Galtonian", "mesosporic", "theody",
];

const suffixes = ["", "ly", "er", "ic", "al", "ism", "oid", "ous", "ize", "ate", "ness", "ship"];

function makeTagName(i) {
  const n = vocab.length;
  const w1 = vocab[(i * 17 + 3) % n];
  const w2 = vocab[(i * 31 + 11) % n];
  const suf = suffixes[Math.trunc(i / 100) % suffixes.length];
  const base = i % 10 === 4 ? `${w1} ${w2}` : `${w1}${suf}`;
  return i % 197 === 196 ? `${base}é` : base;
}

function makeTagJson(count) {
  const entries = [];
  for (let i = 0; i < count; i++) {
    const tag = makeTagName(i);
    const denom = (i + 1) * (i + 1);
    const pop = 4097 + Math.trunc(4294959000 / denom);
    entries.push(`  {\n    "tag": "${tag}",\n    "popularity": ${pop}\n  }`);
  }
  return Buffer.from(`[\n${entries.join(",\n")}\n]`);
}

const log2 = Math.log(2);

function parseTags(arr) {
  const out = [];
  for (const item of arr) {
    let tag = "";
    let rawPop = 1.0;
    for (const [k, v] of item.fields) {
      if (k === "tag") tag = v;
      else if (k === "popularity") rawPop = v;
    }
    out.push({ tag, popularity: Math.log(rawPop) / log2 });
  }
  return out;
}

function validateTag(tag) {
  const b = Buffer.from(tag);
  for (let i = 0; i < b.length; i++) {
    if (b[i] < 32 || b[i] >= 127) return false;
  }
  return true;
}

function renderItem(item) {
  const url = "http://example.com/tag/" + item.tag.replaceAll(" ", "").toLowerCase();
  const red = Math.floor(255.0 * (item.popularity - 12.0) / 20.0);
  const color = `rgb(${red}, 0, 255)`;
  return ` <a href="${url}" style="font-size: ${item.popularity.toFixed(2)}px; color: ${color}">${item.tag}</a> \n`;
}

function makeTagCloud(items) {
  items.sort((a, b) => (a.tag < b.tag ? -1 : a.tag === b.tag ? 0 : 1));
  const valid = items.filter((it) => validateTag(it.tag));
  const parts = valid.map(renderItem);
  const html = `<div class="tagCloud" style="width: 100%">${parts.join("")}</div>`;
  const firstLine = (parts[0] || "").trim();
  return { html, validCount: valid.length, skippedCount: items.length - valid.length, firstLine };
}

function hashBytes(b) {
  let h = 17;
  for (let i = 0; i < b.length; i++) h = (h * 31 + b[i]) & 2147483647;
  return h;
}

const data = makeTagJson(2500);
let last = "";
for (let n = 0; n < 15; n++) {
  const cloud = makeTagCloud(parseTags(parse(data)));
  const h = hashBytes(Buffer.from(cloud.html));
  last = `json=${data.length} valid=${cloud.validCount} skipped=${cloud.skippedCount} html=${cloud.html.length} hash=${h}\n${cloud.firstLine}`;
}
console.log(last);
