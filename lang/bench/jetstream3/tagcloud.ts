// WebKit JetStream 3.0 / SunSpider: tagcloud
// Parses a 2,500-item JSON tag list using lib/json, log2-scales popularity, sorts alphabetically,
// validates printable ASCII characters, and generates the full HTML tagcloud markup + checksum.
import { parse, type Json, type Field } from "../../lib/json";

const vocab = list(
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
);

const suffixes = list("", "ly", "er", "ic", "al", "ism", "oid", "ous", "ize", "ate", "ness", "ship");

const makeTagName = (i: Int): string => {
  const w1 = vocab.at((i * 17 + 3) % 100);
  const w2 = vocab.at((i * 31 + 11) % 100);
  const suf = suffixes.at((i / 100) % 12);
  const base = i % 10 === 4 ? `${w1} ${w2}` : `${w1}${suf}`;
  // Include occasional non-ASCII tags so the ASCII validation filter is exercised
  return i % 197 === 196 ? `${base}é` : base;
};

const makeTagJson = (count: Int): Bytes => {
  const entries = range(0, count).map((i) => {
    const tag = makeTagName(i);
    const denom = (i + 1) * (i + 1);
    const pop = 4097 + 4294959000 / denom.nonZero().orElse(1);
    return `  {\n    "tag": "${tag}",\n    "popularity": ${pop.show()}\n  }`;
  });
  return utf8(`[\n${join(entries, ",\n")}\n]`);
};

type TagItem = { readonly tag: string; readonly popularity: number };

const log2 = 2.0.log();

const findField = (fields: List<Field>, name: string): Option<Json> =>
  fields.find((fld) => fld.name === name).map((fld) => fld.value);

const asStr = (j: Option<Json>): string => match(j, {
  none: () => "",
  some: (v) => match(v.value, { str: (s) => s.value, _: () => "" }),
});

const asNum = (j: Option<Json>): number => match(j, {
  none: () => 1.0,
  some: (v) => match(v.value, { num: (n) => n.value, _: () => 1.0 }),
});

const parseTags = (j: Json): List<TagItem> => match(j, {
  arr: (a) => a.items.map((item): TagItem => match(item, {
    obj: (o) => {
      const tag = asStr(findField(o.fields, "tag"));
      const rawPop = asNum(findField(o.fields, "popularity"));
      return { tag: tag, popularity: rawPop.log() / log2 };
    },
    _: () => ({ tag: "", popularity: 12.0 }),
  })),
  _: () => list<TagItem>(),
});

const tagOrd: Ord<TagItem> = {
  equals: (a, b) => a.tag === b.tag,
  compare: (a, b) => textOrd.compare(a.tag, b.tag),
};

const isAsciiPrintable = (b: Bytes, i: Int): boolean => {
  const c = b.at(i).orElse(0);
  return i >= b.length() ? true : c < 32 || c >= 127 ? false : isAsciiPrintable(b, i + 1);
};

const validateTag = (tag: string): boolean => isAsciiPrintable(utf8(tag), 0);

const renderItem = (item: TagItem): string => {
  const url = `http://example.com/tag/${item.tag.replace(" ", "").toLowerCase()}`;
  const red = (255.0 * (item.popularity - 12.0) / 20.0).floor().toInt().orElse(0);
  const color = `rgb(${red.show()}, 0, 255)`;
  return ` <a href="${url}" style="font-size: ${item.popularity.toFixed(2)}px; color: ${color}">${item.tag}</a> \n`;
};

type CloudOut = { readonly html: string; readonly validCount: Int; readonly skippedCount: Int; readonly firstLine: string };

const makeTagCloud = (items: List<TagItem>): CloudOut => {
  const sorted = items.sortBy(tagOrd);
  const valid = sorted.filter((it) => validateTag(it.tag));
  const parts = valid.map(renderItem);
  const html = `<div class="tagCloud" style="width: 100%">${join(parts, "")}</div>`;
  const firstLine = parts.get(0).orElse("").trim();
  return { html: html, validCount: valid.len(), skippedCount: sorted.len() - valid.len(), firstLine: firstLine };
};

const hashBytes = (b: Bytes, i: Int, h: Int): Int =>
  i >= b.length() ? h : hashBytes(b, i + 1, (h * 31 + b.at(i).orElse(0)).and(2147483647));

const round = (data: Bytes, n: Int, last: string): string =>
  n <= 0 ? last : match(parse(data), {
    ok: (r) => {
      const cloud = makeTagCloud(parseTags(r.value));
      const h = hashBytes(utf8(cloud.html), 0, 17);
      const line = `json=${data.length().show()} valid=${cloud.validCount.show()} skipped=${cloud.skippedCount.show()} html=${cloud.html.length().show()} hash=${h.show()}\n${cloud.firstLine}`;
      return round(data, n - 1, line);
    },
    err: (e) => `error at ${e.error.at.show()}: ${e.error.what}`,
  });

export const main: Main = round(makeTagJson(2500), 15, "");
