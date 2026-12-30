// WebKit JetStream 3.0 / SeaMonster: json-parse-inspector & json-stringify-inspector (JS twin)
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

const quoted = (s) => `"${s.replaceAll("\\", "\\\\").replaceAll('"', '\\"').replaceAll("\n", "\\n").replaceAll("\t", "\\t").replaceAll("\r", "\\r")}"`;
const write = (j) =>
  j === null ? "null" : typeof j === "boolean" ? String(j) : typeof j === "number" ? String(j) : typeof j === "string" ? quoted(j)
  : Array.isArray(j) ? `[${j.map(write).join(",")}]` : `{${j.fields.map(([n, v]) => `${quoted(n)}:${write(v)}`).join(",")}}`;

const obj = (...fields) => ({ fields });
const f = (name, value) => [name, value];

const cssPropNames = [
  "color", "direction", "display", "font-family", "font-feature-settings", "font-optical-sizing",
  "font-size", "font-stretch", "font-style", "font-synthesis", "font-variant-alternates",
  "font-variant-caps", "font-variant-east-asian", "font-variant-ligatures", "font-variant-numeric",
  "font-variant-position", "font-variation-settings", "font-weight", "text-rendering", "writing-mode",
  "zoom", "-webkit-font-kerning", "-webkit-font-smoothing", "-webkit-locale", "-webkit-text-orientation",
  "-webkit-text-size-adjust", "-webkit-text-zoom", "align-content", "align-items", "align-self",
  "alignment-baseline", "all", "alt", "animation", "animation-delay", "animation-direction",
  "animation-duration", "animation-fill-mode", "animation-iteration-count", "animation-name",
  "background-color", "border-radius", "box-shadow", "clip-path", "grid-template-columns",
  "justify-content", "letter-spacing", "line-height", "margin", "opacity", "overflow", "padding",
  "position", "transform", "transition", "visibility", "white-space", "width", "height", "z-index",
];

function initCommands() {
  return [
    obj(f("id", 1), f("method", "Inspector.enable")),
    obj(f("id", 2), f("method", "CSS.getSupportedCSSProperties")),
    obj(f("id", 3), f("method", "CSS.getSupportedSystemFontFamilyNames")),
    obj(f("id", 4), f("method", "Page.enable")),
    obj(f("id", 5), f("method", "Page.getResourceTree")),
    obj(f("id", 6), f("method", "Network.enable")),
    obj(f("id", 7), f("method", "DOMStorage.enable")),
    obj(f("id", 8), f("method", "CSS.enable")),
    obj(f("id", 9), f("method", "Runtime.enable")),
    obj(f("id", 10), f("method", "Heap.enable")),
    obj(f("id", 11), f("method", "Timeline.setInstruments"), f("params", obj(f("instruments", ["Timeline", "ScriptProfiler"])))),
    obj(f("id", 12), f("method", "Debugger.enable")),
    obj(f("id", 13), f("method", "Debugger.setAsyncStackTraceDepth"), f("params", obj(f("depth", 200)))),
    obj(f("id", 14), f("method", "Debugger.setBreakpointByUrl"), f("params", obj(
      f("lineNumber", 11), f("url", "file:///Volumes/Data/test.js"), f("columnNumber", 0),
      f("options", obj(f("condition", ""), f("ignoreCount", 0), f("actions", []), f("autoContinue", false))),
    ))),
    obj(f("id", 15), f("method", "Inspector.initialized")),
    obj(f("result", obj(f("cssProperties", cssPropNames.map((n) => obj(f("name", n)))))), f("id", 2)),
  ];
}

const domLeaf = (id, tag, cls, label) => obj(
  f("nodeId", id), f("nodeType", 1), f("nodeName", tag.toUpperCase()), f("localName", tag),
  f("nodeValue", ""), f("childNodeCount", 1),
  f("attributes", ["class", cls, "data-id", String(id)]),
  f("children", [obj(f("nodeId", id + 1000), f("nodeType", 3), f("nodeName", "#text"), f("localName", ""), f("nodeValue", label))]),
);

function domRootMessage() {
  const items = Array.from({ length: 24 }, (_, i) => obj(
    f("nodeId", 100 + i * 3), f("nodeType", 1), f("nodeName", "LI"), f("localName", "li"),
    f("nodeValue", ""), f("childNodeCount", 2),
    f("attributes", ["class", i % 3 === 0 ? "completed" : "active"]),
    f("children", [
      domLeaf(101 + i * 3, "label", "todo-label", `Something to do ${i}`),
      domLeaf(102 + i * 3, "button", "destroy", "x"),
    ]),
  ));
  return obj(
    f("result", obj(f("root", obj(
      f("nodeId", 1), f("nodeType", 9), f("nodeName", "#document"), f("localName", ""), f("nodeValue", ""), f("childNodeCount", 2),
      f("children", [
        obj(f("nodeId", 2), f("nodeType", 10), f("nodeName", "html"), f("publicId", ""), f("systemId", "")),
        obj(f("nodeId", 3), f("nodeType", 1), f("nodeName", "HTML"), f("localName", "html"), f("nodeValue", ""), f("childNodeCount", 2), f("attributes", []),
          f("children", [
            obj(f("nodeId", 4), f("nodeType", 1), f("nodeName", "HEAD"), f("localName", "head"), f("childNodeCount", 4), f("attributes", [])),
            obj(f("nodeId", 5), f("nodeType", 1), f("nodeName", "BODY"), f("localName", "body"), f("childNodeCount", 24), f("attributes", ["class", "learn-bar"]), f("children", items)),
          ])),
      ]),
    )))),
    f("id", 34),
  );
}

const resourcePaths = [
  "todomvc/vanilla-examples/vanillajs/index.html",
  "todomvc/vanilla-examples/vanillajs/js/app.js",
  "todomvc/vanilla-examples/vanillajs/js/controller.js",
  "todomvc/vanilla-examples/vanillajs/js/model.js",
  "todomvc/vanilla-examples/vanillajs/js/store.js",
  "todomvc/vanilla-examples/vanillajs/js/view.js",
  "todomvc/architecture-examples/react/build/bundle.js",
  "todomvc/architecture-examples/emberjs/assets/app.js",
];

function networkMessages(n) {
  const out = [];
  for (let i = 0; i < n; i++) {
    const path = resourcePaths[i % resourcePaths.length];
    const url = `https://browserbench.org/Speedometer2.0/resources/${path}`;
    const reqId = `0.${i + 5}`;
    const ts = 19.0 + (i % 128) / 64.0;
    out.push(obj(
      f("method", "Network.requestWillBeSent"),
      f("params", obj(
        f("requestId", reqId), f("frameId", "0.3"), f("loaderId", reqId), f("documentURL", url),
        f("request", obj(f("url", url), f("method", "GET"), f("headers", obj(
          f("Referer", "https://browserbench.org/Speedometer2.0/InteractiveRunner.html"),
          f("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"),
          f("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_13_3) AppleWebKit/605.1.15"),
        )))),
        f("timestamp", ts),
      )),
    ));
    out.push(obj(
      f("method", "Network.responseReceived"),
      f("params", obj(
        f("requestId", reqId), f("frameId", "0.3"), f("loaderId", reqId),
        f("timestamp", ts + 0.015625), f("type", i % 6 === 0 ? "Document" : "Script"),
        f("response", obj(
          f("url", url), f("status", 200), f("statusText", "OK"),
          f("headers", obj(
            f("Content-Type", i % 6 === 0 ? "text/html; charset=UTF-8" : "application/javascript"),
            f("ETag", `"859-5574fd34${i}"`),
            f("Content-Length", String(2048 + i * 137)),
            f("Connection", "Keep-Alive"),
          )),
          f("fromDiskCache", i % 4 === 0),
        )),
      )),
    ));
  }
  return out;
}

function debuggerMessages(n) {
  return Array.from({ length: n }, (_, i) => obj(
    f("method", "Debugger.scriptParsed"),
    f("params", obj(
      f("scriptId", String(i + 1)),
      f("url", `https://browserbench.org/Speedometer2.0/resources/${resourcePaths[i % resourcePaths.length]}`),
      f("startLine", 0), f("startColumn", 0),
      f("endLine", 60 + (i * 37) % 520), f("endColumn", 1 + (i * 13) % 80),
      f("isContentScript", i % 5 === 0),
      f("sourceMapURL", i % 7 === 0 ? null : `bundle.${i}.js.map`),
    )),
  ));
}

function timelineMessages(n) {
  return Array.from({ length: n }, (_, i) => {
    const baseT = 18.0 + i / 32.0;
    const x = 100 + (i * 19) % 900;
    const y = 80 + (i * 23) % 500;
    const paintChild = (k) => obj(
      f("startTime", baseT + (k + 1) / 1024.0),
      f("endTime", baseT + (k + 2) / 1024.0),
      f("frameId", "0.1"),
      f("type", k === 0 ? "RecalculateStyles" : k === 1 ? "Layout" : "Paint"),
      f("data", k === 2 ? obj(f("clip", [x, y, x + 64, y, x + 64, y + 26, x, y + 26])) : obj(f("elementCount", 12 + i % 40), f("dirty", true))),
      f("children", []),
    );
    return obj(
      f("method", "Timeline.eventRecorded"),
      f("params", obj(f("record", obj(
        f("startTime", baseT), f("endTime", baseT + 0.0078125), f("frameId", "0.1"),
        f("type", "Composite"), f("data", obj()),
        f("children", [paintChild(0), paintChild(1), paintChild(2)]),
      )))),
    );
  });
}

function heapMessages(n) {
  return Array.from({ length: n }, (_, i) => obj(
    f("method", "Heap.garbageCollected"),
    f("params", obj(f("collection", obj(
      f("type", i % 3 === 0 ? "full" : "partial"),
      f("startTime", 20.0 + i / 16.0),
      f("endTime", 20.0 + i / 16.0 + 0.00390625),
      f("extra", null),
    )))),
  ));
}

const frameNames = ["removeChild", "_removeFrame", "_finalize", "step", "runAllSteps", "bound ", "resolve", "then"];

function profilerCompleteMessage(sampleCount) {
  const traces = Array.from({ length: sampleCount }, (_, i) => {
    const frames = Array.from({ length: 6 }, (__, k) => {
      const fnIdx = (i + k) % frameNames.length;
      const nativeFrame = fnIdx === 0 || fnIdx === 5;
      const line = nativeFrame ? -1 : 10 + ((i * 7 + k * 41) % 280);
      const col = nativeFrame ? -1 : 4 + ((i * 11 + k * 17) % 72);
      const fields = [
        f("sourceID", nativeFrame ? "-1" : "7"),
        f("name", frameNames[fnIdx]),
        f("line", line),
        f("column", col),
        f("url", nativeFrame ? "" : "https://browserbench.org/Speedometer2.0/resources/benchmark-runner.js"),
      ];
      if (!nativeFrame) fields.push(f("expressionLocation", obj(f("line", line + 1), f("column", col + 3))));
      return { fields };
    });
    return obj(f("timestamp", 19.5 + i / 128.0), f("stackFrames", frames));
  });
  return obj(
    f("method", "ScriptProfiler.trackingComplete"),
    f("params", obj(f("samples", obj(f("stackTraces", traces))))),
  );
}

const payload = [
  ...initCommands(),
  domRootMessage(),
  ...networkMessages(40),
  ...debuggerMessages(40),
  ...timelineMessages(60),
  ...heapMessages(20),
  profilerCompleteMessage(240),
];

function collectStats(s, j) {
  s.values++;
  if (j === null) s.nulls++;
  else if (typeof j === "boolean") s.bools++;
  else if (typeof j === "number") { s.numbers++; s.numSum += j; }
  else if (typeof j === "string") { s.strings++; s.letters += j.length; }
  else if (Array.isArray(j)) { s.arrays++; for (const x of j) collectStats(s, x); }
  else {
    s.objects++;
    for (const [k, v] of j.fields) {
      if (k === "method") s.methods++;
      if (k === "expressionLocation") s.exprLocs++;
      collectStats(s, v);
    }
  }
  return s;
}

const data = Buffer.from(write(payload));
let last = "";
for (let n = 0; n < 6; n++) {
  const parsed = parse(data);
  const s = collectStats({ values: 0, objects: 0, arrays: 0, strings: 0, numbers: 0, bools: 0, nulls: 0, letters: 0, numSum: 0, methods: 0, exprLocs: 0 }, parsed);
  const again = write(parsed);
  last = `bytes=${data.length} values=${s.values} obj=${s.objects} arr=${s.arrays} str=${s.strings} num=${s.numbers} bool=${s.bools} null=${s.nulls} letters=${s.letters} sum=${s.numSum.toFixed(4)} methods=${s.methods} exprLocs=${s.exprLocs} same=${Buffer.from(again).equals(data)}`;
}
console.log(last);
