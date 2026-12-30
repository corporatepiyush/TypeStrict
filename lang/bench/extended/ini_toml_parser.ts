// Rich TOML-subset configuration parser, validator, and canonical serializer
// using TypeStrict's compiled lexer({...}) + LL(1) Grammar combinators,
// validate(...), between<1, 65535>(...), and newtype refinements.

type U32 = Integer<"u32">;

type TomlEntry = { readonly key: string; readonly value: TomlVal };

type TomlVal =
  | { readonly tag: "str"; readonly value: string }
  | { readonly tag: "int"; readonly value: Int }
  | { readonly tag: "bool"; readonly value: boolean }
  | { readonly tag: "arr"; readonly items: List<TomlVal> }
  | { readonly tag: "table"; readonly entries: List<TomlEntry> };

type TomlSection = { readonly name: string; readonly entries: List<TomlEntry> };

// ---- Lexer & LL(1) Grammar ----

const L = lexer({
  str: "\"([^\"\\\\]|\\\\.)*\"",
  yes: "true",
  no: "false",
  num: "-?(0|[1-9]\\d*)",
  ident: "[a-zA-Z_][a-zA-Z0-9_-]*",
  lbracket: "\\[",
  rbracket: "\\]",
  lbrace: "\\{",
  rbrace: "\\}",
  eq: "=",
  comma: ",",
  dot: "\\.",
  comment: skip("#[^\\n]*"),
  space: skip("[ \\t\\r\\n]+"),
});

const unquote = (s: string): string =>
  s.slice(1, s.length() - 1)
    .replace("\\n", "\n")
    .replace("\\t", "\t")
    .replace("\\\"", "\"")
    .replace("\\\\", "\\");

const quote = (s: string): string =>
  `"${s.replace("\\", "\\\\").replace("\"", "\\\"").replace("\n", "\\n").replace("\t", "\\t")}"`;

const tomlVal: Grammar<TomlVal> = recursive((val) => choice(
  L.token("str").map((t): TomlVal => ({ tag: "str", value: unquote(t.text) })),
  L.token("num").map((t): TomlVal => ({ tag: "int", value: t.text.parseInt().orElse(0) })),
  L.token("yes").map((_): TomlVal => ({ tag: "bool", value: true })),
  L.token("no").map((_): TomlVal => ({ tag: "bool", value: false })),
  enclosed(L.token("lbracket"), sepBy(val, L.token("comma")), L.token("rbracket"))
    .map((items): TomlVal => ({ tag: "arr", items: items })),
  enclosed(
    L.token("lbrace"),
    sepBy(
      L.token("ident").then(L.token("eq"), (k, _) => k.text).then(val, (key, value) => ({ key: key, value: value })),
      L.token("comma"),
    ),
    L.token("rbrace"),
  ).map((entries): TomlVal => ({ tag: "table", entries: entries })),
));

const entryGrammar: Grammar<TomlEntry> = L.token("ident")
  .then(L.token("eq"), (k, _) => k.text)
  .then(tomlVal, (key, value) => ({ key: key, value: value }));

const headerGrammar: Grammar<string> = enclosed(
  L.token("lbracket"),
  sepBy1(L.token("ident").map((t) => t.text), L.token("dot")),
  L.token("rbracket"),
).map((parts) => join(parts, "."));

const sectionGrammar: Grammar<TomlSection> = headerGrammar.then(
  many(entryGrammar),
  (name, entries) => ({ name: name, entries: entries }),
);

const tomlDoc: Grammar<List<TomlSection>> = many(sectionGrammar);

// ---- Canonical Serializer ----

const serializeVal = (v: TomlVal): string =>
  match(v, {
    str: (s) => quote(s.value),
    int: (n) => n.value.show(),
    bool: (b) => text(b.value),
    arr: (a) => `[${join(a.items.map(serializeVal), ", ")}]`,
    table: (t) => `{ ${join(t.entries.map((e) => `${e.key} = ${serializeVal(e.value)}`), ", ")} }`,
  });

const serializeSection = (sec: TomlSection): string =>
  `[${sec.name}]\n${join(sec.entries.map((e) => `${e.key} = ${serializeVal(e.value)}`), "\n")}`;

const serializeDoc = (secs: List<TomlSection>): string =>
  join(secs.map(serializeSection), "\n\n");

// ---- Refinement Newtypes & Multi-Error Validation ----

const TomlServiceName = newtype<string, "TomlServiceName">(
  "TomlServiceName",
  (s) => s.length() >= 3 && s.length() <= 32 && !s.contains(" "),
);

const TomlHostName = newtype<string, "TomlHostName">(
  "TomlHostName",
  (s) => s.length() >= 4 && s.contains("."),
);

type ValidPort = Between<1, 65535>;
type ValidWorkers = Between<1, 256>;
type ValidWeight = Between<1, 100>;

type ConfigErr =
  | { readonly tag: "badName" }
  | { readonly tag: "badPort" }
  | { readonly tag: "badWorkers" }
  | { readonly tag: "badHost" }
  | { readonly tag: "badUpstreamPort" }
  | { readonly tag: "badUpstreamWeight" };

type ValidatedConfig = {
  readonly name: Refined<string, "TomlServiceName">;
  readonly host: Refined<string, "TomlHostName">;
  readonly port: ValidPort;
  readonly workers: ValidWorkers;
  readonly upstreamPort: ValidPort;
  readonly upstreamWeight: ValidWeight;
};

const findSection = (secs: List<TomlSection>, name: string): Option<TomlSection> =>
  secs.find((s) => s.name === name);

const findEntry = (entries: List<TomlEntry>, key: string): Option<TomlVal> =>
  entries.find((e) => e.key === key).map((e) => e.value);

const asStr = (v: Option<TomlVal>): Option<string> =>
  v.andThen((x) => match(x, { str: (s) => some(s.value), _: (_) => none<string>() }));

const asInt = (v: Option<TomlVal>): Option<Int> =>
  v.andThen((x) => match(x, { int: (n) => some(n.value), _: (_) => none<Int>() }));

const asTable = (v: Option<TomlVal>): Option<List<TomlEntry>> =>
  v.andThen((x) => match(x, { table: (t) => some(t.entries), _: (_) => none<List<TomlEntry>>() }));

const lookupStr = (secs: List<TomlSection>, sec: string, key: string): Option<string> =>
  findSection(secs, sec).andThen((s) => asStr(findEntry(s.entries, key)));

const lookupInt = (secs: List<TomlSection>, sec: string, key: string): Option<Int> =>
  findSection(secs, sec).andThen((s) => asInt(findEntry(s.entries, key)));

const lookupTable = (secs: List<TomlSection>, sec: string, key: string): Option<List<TomlEntry>> =>
  findSection(secs, sec).andThen((s) => asTable(findEntry(s.entries, key)));

const checkName = (secs: List<TomlSection>): Result<Refined<string, "TomlServiceName">, ConfigErr> =>
  match(lookupStr(secs, "service", "name").andThen((s) => TomlServiceName.parse(s)), {
    some: (v) => ok(v.value),
    none: (_) => err({ tag: "badName" }),
  });

const checkHost = (secs: List<TomlSection>): Result<Refined<string, "TomlHostName">, ConfigErr> =>
  match(lookupStr(secs, "network.http", "host").andThen((s) => TomlHostName.parse(s)), {
    some: (v) => ok(v.value),
    none: (_) => err({ tag: "badHost" }),
  });

const checkPort = (secs: List<TomlSection>): Result<ValidPort, ConfigErr> =>
  match(lookupInt(secs, "network.http", "port").andThen((p) => between<1, 65535>(p)), {
    some: (v) => ok(v.value),
    none: (_) => err({ tag: "badPort" }),
  });

const checkWorkers = (secs: List<TomlSection>): Result<ValidWorkers, ConfigErr> =>
  match(lookupInt(secs, "network.http", "workers").andThen((w) => between<1, 256>(w)), {
    some: (v) => ok(v.value),
    none: (_) => err({ tag: "badWorkers" }),
  });

const checkUpPort = (secs: List<TomlSection>): Result<ValidPort, ConfigErr> =>
  match(lookupTable(secs, "routing.upstream", "primary").andThen((es) => asInt(findEntry(es, "port"))).andThen((p) => between<1, 65535>(p)), {
    some: (v) => ok(v.value),
    none: (_) => err({ tag: "badUpstreamPort" }),
  });

const checkUpWeight = (secs: List<TomlSection>): Result<ValidWeight, ConfigErr> =>
  match(lookupTable(secs, "routing.upstream", "primary").andThen((es) => asInt(findEntry(es, "weight"))).andThen((w) => between<1, 100>(w)), {
    some: (v) => ok(v.value),
    none: (_) => err({ tag: "badUpstreamWeight" }),
  });

const validateConfig = (secs: List<TomlSection>): Result<ValidatedConfig, List<ConfigErr>> =>
  validate({
    name: checkName(secs),
    host: checkHost(secs),
    port: checkPort(secs),
    workers: checkWorkers(secs),
    upstreamPort: checkUpPort(secs),
    upstreamWeight: checkUpWeight(secs),
  });

// ---- AST Metrics ----

type AstStats = { readonly values: Int; readonly intSum: Int; readonly strChars: Int };

const countVal = (s: AstStats, v: TomlVal): AstStats => {
  const base: AstStats = { values: s.values + 1, intSum: s.intSum, strChars: s.strChars };
  return match(v, {
    str: (x) => ({ values: base.values, intSum: base.intSum, strChars: base.strChars + x.value.length() }),
    int: (x) => ({ values: base.values, intSum: base.intSum + x.value, strChars: base.strChars }),
    bool: (_) => base,
    arr: (a) => a.items.fold(base, countVal),
    table: (t) => t.entries.fold(base, (acc, e) => countVal(acc, e.value)),
  });
};

const countDoc = (s: AstStats, secs: List<TomlSection>): AstStats =>
  secs.fold(s, (acc, sec) => sec.entries.fold(acc, (acc2, e) => countVal(acc2, e.value)));

// ---- Multi-Section TOML Config Generator (600 configs) ----

const envs = list("prod", "staging", "canary", "dev");
const regions = list("us-east", "eu-west", "ap-south", "us-west");

const makeRouteSection = (i: Int, k: Int, reg: string): string => {
  const seed = i * 13 + k * 7;
  const p = 10000 + (seed * 37) % 40000;
  return `\n[routing.rule_${k.show()}]\n` +
    `match = "/v${(1 + seed % 3).show()}/svc-${(seed % 19).show()}/items"\n` +
    `enabled = ${text(seed % 4 !== 0)}\n` +
    `priority = ${(-50 + seed % 200).show()}\n` +
    `header = "X-Trace-\\"${(seed % 99).show()}\\"\\treg\\\\${reg}"\n` +
    `weights = [${(1 + seed % 10).show()}, ${(10 + seed % 20).show()}, [${(seed % 7).show()}, ${(seed % 13).show()}]]\n` +
    `target = { host = "ep-${(seed % 23).show()}.${reg}.svc", port = ${p.show()}, tls = ${text(seed % 2 === 0)}, tags = ["r${k.show()}", "${reg}"] }\n`;
};

const makeExtraSections = (i: Int, k: Int, count: Int, reg: string, acc: List<string>): List<string> =>
  k < count ? makeExtraSections(i, k + 1, count, reg, acc.append(makeRouteSection(i, k, reg))) : acc;

const makeConfigSource = (i: Int): string => {
  const bad = i % 25 === 24;
  const svcName = bad && i % 50 === 49 ? "x" : `svc-${envs.at(i % 4)}-${(i % 97).show()}`;
  const httpPort = bad ? 70000 + i : 8000 + (i % 50000);
  const workers = 2 + (i % 64);
  const upPort = 9000 + ((i * 17) % 20000);
  const upWeight = 1 + (i % 100);
  const negBias = -10 - (i % 500);
  const reg = regions.at((i * 3) % 4);
  const base = `# Generated config #${i.show()}\n` +
    `[service]\n` +
    `name = "${svcName}"\n` +
    `env = "${envs.at(i % 4)}"\n` +
    `enabled = ${text(i % 3 !== 0)}\n` +
    `banner = "node \\"${i.show()}\\"\\n\\tpath\\\\v${(i % 9).show()}"\n` +
    `bias = ${negBias.show()}\n\n` +
    `# HTTP listener settings\n` +
    `[network.http]\n` +
    `host = "api-${(i % 19).show()}.${reg}.internal"\n` +
    `port = ${httpPort.show()}\n` +
    `workers = ${workers.show()}\n` +
    `tls = ${text(i % 2 === 0)}\n` +
    `ports_alt = [${(8080 + i % 10).show()}, ${(8443 + i % 10).show()}, [${(10 + i % 5).show()}, ${(20 + i % 7).show()}]]\n\n` +
    `[limits]\n` +
    `max_conn = ${(1024 + (i % 4096)).show()}\n` +
    `timeouts = [${(50 + i % 50).show()}, ${(200 + i % 100).show()}, ${(1000 + i % 500).show()}]\n` +
    `matrix = [[${(i % 11).show()}, ${(i % 13).show()}], [${(-1 - i % 7).show()}, ${(100 + i % 29).show()}]]\n` +
    `tags = ["edge", "region-${reg}", "tier-${(i % 3).show()}"]\n\n` +
    `[routing.upstream]\n` +
    `primary = { host = "up-${(i % 13).show()}.${reg}.svc", port = ${upPort.show()}, weight = ${upWeight.show()}, active = true }\n` +
    `backup = { host = "bk-${(i % 11).show()}.${reg}.svc", port = ${(upPort + 1).show()}, weight = ${(101 - upWeight).show()}, active = ${text(i % 5 !== 0)} }\n` +
    `retries = { count = ${(1 + i % 5).show()}, backoff = [${(10 + i % 20).show()}, ${(40 + i % 40).show()}, ${(160 + i % 80).show()}] }\n`;
  return `${base}${join(makeExtraSections(i, 0, 12, reg, list<string>()), "")}`;
};

const fnvPrime: U32 = 16777619;
const fnvOffset: U32 = 2166136261;

const fnvUpdate = (buf: Bytes, idx: Int, n: Int, h: U32): U32 =>
  idx < n
    ? fnvUpdate(buf, idx + 1, n, h.xor(buf.at(idx).orElse(0).toU32Wrapping()).mulWrapping(fnvPrime))
    : h;

type BenchAcc = {
  readonly parsedOk: Int;
  readonly validOk: Int;
  readonly validErrs: Int;
  readonly canonicalMatch: Int;
  readonly canonicalBytes: Int;
  readonly portSum: Int;
  readonly stats: AstStats;
  readonly checksum: U32;
};

const stepConfig = (i: Int, acc: BenchAcc): BenchAcc => {
  const src = makeConfigSource(i);
  return match(tomlDoc.parse(src), {
    ok: (parsed) => {
      const secs = parsed.value;
      const canon = serializeDoc(secs);
      const canonBytes = utf8(canon);
      const h = fnvUpdate(canonBytes, 0, canonBytes.length(), acc.checksum);
      const reok = match(tomlDoc.parse(canon), {
        ok: (p2) => serializeDoc(p2.value) === canon,
        err: (_) => false,
      });
      const st = countDoc(acc.stats, secs);
      return match(validateConfig(secs), {
        ok: (vc) => ({
          parsedOk: acc.parsedOk + 1,
          validOk: acc.validOk + 1,
          validErrs: acc.validErrs,
          canonicalMatch: acc.canonicalMatch + (reok ? 1 : 0),
          canonicalBytes: acc.canonicalBytes + canonBytes.length(),
          portSum: acc.portSum + vc.value.port + vc.value.upstreamPort + vc.value.workers + vc.value.upstreamWeight + vc.value.name.unwrap().length() + vc.value.host.unwrap().length(),
          stats: st,
          checksum: h,
        }),
        err: (errs) => ({
          parsedOk: acc.parsedOk + 1,
          validOk: acc.validOk,
          validErrs: acc.validErrs + errs.error.len(),
          canonicalMatch: acc.canonicalMatch + (reok ? 1 : 0),
          canonicalBytes: acc.canonicalBytes + canonBytes.length(),
          portSum: acc.portSum,
          stats: st,
          checksum: h,
        }),
      });
    },
    err: (_) => acc,
  });
};

const runConfigs = (i: Int, n: Int, acc: BenchAcc): BenchAcc =>
  i < n ? runConfigs(i + 1, n, stepConfig(i, acc)) : acc;

const run = (): string => {
  const res = runConfigs(0, 600, {
    parsedOk: 0,
    validOk: 0,
    validErrs: 0,
    canonicalMatch: 0,
    canonicalBytes: 0,
    portSum: 0,
    stats: { values: 0, intSum: 0, strChars: 0 },
    checksum: fnvOffset,
  });
  const badSyntax = match(tomlDoc.parse("[bad\nkey = 1"), {
    ok: (_) => "ok",
    err: (e) => `err@${e.error.line.show()}:${e.error.column.show()}`,
  });
  return `configs=600 parsed=${res.parsedOk.show()} valid=${res.validOk.show()} errs=${res.validErrs.show()} canonOk=${res.canonicalMatch.show()} canonBytes=${res.canonicalBytes.show()} vals=${res.stats.values.show()} intSum=${res.stats.intSum.show()} strChars=${res.stats.strChars.show()} portSum=${res.portSum.show()} checksum=${res.checksum.show()} syntax=${badSyntax}`;
};

export const main: Main = run();
