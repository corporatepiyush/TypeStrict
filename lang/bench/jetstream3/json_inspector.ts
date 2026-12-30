// WebKit JetStream 3.0 / SeaMonster: json-parse-inspector & json-stringify-inspector
// Models the real WebKit Inspector protocol JSON stream (protocol commands, CSS properties,
// DOM node tree, Network request/response headers, Debugger.scriptParsed, nested
// Timeline.eventRecorded records, Heap.garbageCollected, and ScriptProfiler.trackingComplete
// stackTraces) and benchmarks parse -> deep stats traversal -> re-stringify -> round-trip check.
import { parse, write, type Json, type Field } from "../../lib/json";

const num = (v: number): Json => ({ tag: "num", value: v });
const int_ = (v: Int): Json => ({ tag: "num", value: v.toFloat() });
const str = (v: string): Json => ({ tag: "str", value: v });
const bool_ = (v: boolean): Json => ({ tag: "bool", value: v });
const nul: Json = { tag: "nul" };
const arr = (items: List<Json>): Json => ({ tag: "arr", items: items });
const obj = (fields: List<Field>): Json => ({ tag: "obj", fields: fields });
const f = (name: string, value: Json): Field => ({ name: name, value: value });

const cssPropNames = list(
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
);

const initCommands = (): List<Json> => list(
  obj(list<Field>(f("id", int_(1)), f("method", str("Inspector.enable")))),
  obj(list<Field>(f("id", int_(2)), f("method", str("CSS.getSupportedCSSProperties")))),
  obj(list<Field>(f("id", int_(3)), f("method", str("CSS.getSupportedSystemFontFamilyNames")))),
  obj(list<Field>(f("id", int_(4)), f("method", str("Page.enable")))),
  obj(list<Field>(f("id", int_(5)), f("method", str("Page.getResourceTree")))),
  obj(list<Field>(f("id", int_(6)), f("method", str("Network.enable")))),
  obj(list<Field>(f("id", int_(7)), f("method", str("DOMStorage.enable")))),
  obj(list<Field>(f("id", int_(8)), f("method", str("CSS.enable")))),
  obj(list<Field>(f("id", int_(9)), f("method", str("Runtime.enable")))),
  obj(list<Field>(f("id", int_(10)), f("method", str("Heap.enable")))),
  obj(list<Field>(f("id", int_(11)), f("method", str("Timeline.setInstruments")),
    f("params", obj(list<Field>(f("instruments", arr(list(str("Timeline"), str("ScriptProfiler"))))))))),
  obj(list<Field>(f("id", int_(12)), f("method", str("Debugger.enable")))),
  obj(list<Field>(f("id", int_(13)), f("method", str("Debugger.setAsyncStackTraceDepth")),
    f("params", obj(list<Field>(f("depth", int_(200))))))),
  obj(list<Field>(f("id", int_(14)), f("method", str("Debugger.setBreakpointByUrl")),
    f("params", obj(list<Field>(
      f("lineNumber", int_(11)),
      f("url", str("file:///Volumes/Data/test.js")),
      f("columnNumber", int_(0)),
      f("options", obj(list<Field>(
        f("condition", str("")),
        f("ignoreCount", int_(0)),
        f("actions", arr(list<Json>())),
        f("autoContinue", bool_(false)),
      ))),
    ))))),
  obj(list<Field>(f("id", int_(15)), f("method", str("Inspector.initialized")))),
  obj(list<Field>(
    f("result", obj(list<Field>(f("cssProperties", arr(cssPropNames.map((n) => obj(list<Field>(f("name", str(n)))))))))),
    f("id", int_(2)),
  )),
);

const domLeaf = (id: Int, tag: string, cls: string, label: string): Json => obj(list<Field>(
  f("nodeId", int_(id)),
  f("nodeType", int_(1)),
  f("nodeName", str(tag.toUpperCase())),
  f("localName", str(tag)),
  f("nodeValue", str("")),
  f("childNodeCount", int_(1)),
  f("attributes", arr(list(str("class"), str(cls), str("data-id"), str(id.show())))),
  f("children", arr(list(obj(list<Field>(
    f("nodeId", int_(id + 1000)),
    f("nodeType", int_(3)),
    f("nodeName", str("#text")),
    f("localName", str("")),
    f("nodeValue", str(label)),
  ))))),
));

const domRootMessage = (): Json => {
  const items = range(0, 24).map((i) => obj(list<Field>(
    f("nodeId", int_(100 + i * 3)),
    f("nodeType", int_(1)),
    f("nodeName", str("LI")),
    f("localName", str("li")),
    f("nodeValue", str("")),
    f("childNodeCount", int_(2)),
    f("attributes", arr(list(str("class"), str(i % 3 === 0 ? "completed" : "active")))),
    f("children", arr(list(
      domLeaf(101 + i * 3, "label", "todo-label", `Something to do ${i.show()}`),
      domLeaf(102 + i * 3, "button", "destroy", "x"),
    ))),
  )));
  return obj(list<Field>(
    f("result", obj(list<Field>(f("root", obj(list<Field>(
      f("nodeId", int_(1)),
      f("nodeType", int_(9)),
      f("nodeName", str("#document")),
      f("localName", str("")),
      f("nodeValue", str("")),
      f("childNodeCount", int_(2)),
      f("children", arr(list(
        obj(list<Field>(f("nodeId", int_(2)), f("nodeType", int_(10)), f("nodeName", str("html")), f("publicId", str("")), f("systemId", str("")))),
        obj(list<Field>(
          f("nodeId", int_(3)), f("nodeType", int_(1)), f("nodeName", str("HTML")), f("localName", str("html")),
          f("nodeValue", str("")), f("childNodeCount", int_(2)), f("attributes", arr(list<Json>())),
          f("children", arr(list(
            obj(list<Field>(f("nodeId", int_(4)), f("nodeType", int_(1)), f("nodeName", str("HEAD")), f("localName", str("head")), f("childNodeCount", int_(4)), f("attributes", arr(list<Json>())))),
            obj(list<Field>(
              f("nodeId", int_(5)), f("nodeType", int_(1)), f("nodeName", str("BODY")), f("localName", str("body")),
              f("childNodeCount", int_(24)), f("attributes", arr(list(str("class"), str("learn-bar")))),
              f("children", arr(items)),
            )),
          ))),
        )),
      ))),
    )))))),
    f("id", int_(34)),
  ));
};

const resourcePaths = list(
  "todomvc/vanilla-examples/vanillajs/index.html",
  "todomvc/vanilla-examples/vanillajs/js/app.js",
  "todomvc/vanilla-examples/vanillajs/js/controller.js",
  "todomvc/vanilla-examples/vanillajs/js/model.js",
  "todomvc/vanilla-examples/vanillajs/js/store.js",
  "todomvc/vanilla-examples/vanillajs/js/view.js",
  "todomvc/architecture-examples/react/build/bundle.js",
  "todomvc/architecture-examples/emberjs/assets/app.js",
);

const networkMessages = (n: Int): List<Json> => range(0, n).flatMap((i) => {
  const path = resourcePaths.at(i % 8);
  const url = `https://browserbench.org/Speedometer2.0/resources/${path}`;
  const reqId = `0.${(i + 5).show()}`;
  const ts = 19.0 + (i % 128).toFloat() / 64.0;
  const req = obj(list<Field>(
    f("method", str("Network.requestWillBeSent")),
    f("params", obj(list<Field>(
      f("requestId", str(reqId)),
      f("frameId", str("0.3")),
      f("loaderId", str(reqId)),
      f("documentURL", str(url)),
      f("request", obj(list<Field>(
        f("url", str(url)),
        f("method", str("GET")),
        f("headers", obj(list<Field>(
          f("Referer", str("https://browserbench.org/Speedometer2.0/InteractiveRunner.html")),
          f("Accept", str("text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")),
          f("User-Agent", str("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_13_3) AppleWebKit/605.1.15")),
        ))),
      ))),
      f("timestamp", num(ts)),
    ))),
  ));
  const resp = obj(list<Field>(
    f("method", str("Network.responseReceived")),
    f("params", obj(list<Field>(
      f("requestId", str(reqId)),
      f("frameId", str("0.3")),
      f("loaderId", str(reqId)),
      f("timestamp", num(ts + 0.015625)),
      f("type", str(i % 6 === 0 ? "Document" : "Script")),
      f("response", obj(list<Field>(
        f("url", str(url)),
        f("status", int_(200)),
        f("statusText", str("OK")),
        f("headers", obj(list<Field>(
          f("Content-Type", str(i % 6 === 0 ? "text/html; charset=UTF-8" : "application/javascript")),
          f("ETag", str(`"859-5574fd34${i.show()}"`)),
          f("Content-Length", str((2048 + i * 137).show())),
          f("Connection", str("Keep-Alive")),
        ))),
        f("fromDiskCache", bool_(i % 4 === 0)),
      ))),
    ))),
  ));
  return list(req, resp);
});

const debuggerMessages = (n: Int): List<Json> => range(0, n).map((i) => obj(list<Field>(
  f("method", str("Debugger.scriptParsed")),
  f("params", obj(list<Field>(
    f("scriptId", str((i + 1).show())),
    f("url", str(`https://browserbench.org/Speedometer2.0/resources/${resourcePaths.at(i % 8)}`)),
    f("startLine", int_(0)),
    f("startColumn", int_(0)),
    f("endLine", int_(60 + (i * 37) % 520)),
    f("endColumn", int_(1 + (i * 13) % 80)),
    f("isContentScript", bool_(i % 5 === 0)),
    f("sourceMapURL", i % 7 === 0 ? nul : str(`bundle.${i.show()}.js.map`)),
  ))),
)));

const timelineMessages = (n: Int): List<Json> => range(0, n).map((i) => {
  const baseT = 18.0 + i.toFloat() / 32.0;
  const x = 100 + (i * 19) % 900;
  const y = 80 + (i * 23) % 500;
  const paintChild = (k: Int): Json => obj(list<Field>(
    f("startTime", num(baseT + (k + 1).toFloat() / 1024.0)),
    f("endTime", num(baseT + (k + 2).toFloat() / 1024.0)),
    f("frameId", str("0.1")),
    f("type", str(k === 0 ? "RecalculateStyles" : k === 1 ? "Layout" : "Paint")),
    f("data", k === 2
      ? obj(list<Field>(f("clip", arr(list(int_(x), int_(y), int_(x + 64), int_(y), int_(x + 64), int_(y + 26), int_(x), int_(y + 26))))))
      : obj(list<Field>(f("elementCount", int_(12 + i % 40)), f("dirty", bool_(true))))),
    f("children", arr(list<Json>())),
  ));
  return obj(list<Field>(
    f("method", str("Timeline.eventRecorded")),
    f("params", obj(list<Field>(f("record", obj(list<Field>(
      f("startTime", num(baseT)),
      f("endTime", num(baseT + 0.0078125)),
      f("frameId", str("0.1")),
      f("type", str("Composite")),
      f("data", obj(list<Field>())),
      f("children", arr(list(paintChild(0), paintChild(1), paintChild(2)))),
    )))))),
  ));
});

const heapMessages = (n: Int): List<Json> => range(0, n).map((i) => obj(list<Field>(
  f("method", str("Heap.garbageCollected")),
  f("params", obj(list<Field>(f("collection", obj(list<Field>(
    f("type", str(i % 3 === 0 ? "full" : "partial")),
    f("startTime", num(20.0 + i.toFloat() / 16.0)),
    f("endTime", num(20.0 + i.toFloat() / 16.0 + 0.00390625)),
    f("extra", nul),
  )))))),
)));

const frameNames = list("removeChild", "_removeFrame", "_finalize", "step", "runAllSteps", "bound ", "resolve", "then");

const profilerCompleteMessage = (sampleCount: Int): Json => {
  const traces = range(0, sampleCount).map((i) => {
    const frames = range(0, 6).map((k) => {
      const fnIdx = (i + k) % 8;
      const nativeFrame = fnIdx === 0 || fnIdx === 5;
      const line = nativeFrame ? -1 : 10 + ((i * 7 + k * 41) % 280);
      const col = nativeFrame ? -1 : 4 + ((i * 11 + k * 17) % 72);
      const baseFields = list<Field>(
        f("sourceID", str(nativeFrame ? "-1" : "7")),
        f("name", str(frameNames.at(fnIdx))),
        f("line", int_(line)),
        f("column", int_(col)),
        f("url", str(nativeFrame ? "" : "https://browserbench.org/Speedometer2.0/resources/benchmark-runner.js")),
      );
      return obj(nativeFrame ? baseFields : baseFields.append(
        f("expressionLocation", obj(list<Field>(f("line", int_(line + 1)), f("column", int_(col + 3))))),
      ));
    });
    return obj(list<Field>(
      f("timestamp", num(19.5 + i.toFloat() / 128.0)),
      f("stackFrames", arr(frames)),
    ));
  });
  return obj(list<Field>(
    f("method", str("ScriptProfiler.trackingComplete")),
    f("params", obj(list<Field>(f("samples", obj(list<Field>(f("stackTraces", arr(traces)))))))),
  ));
};

const buildInspectorPayload = (): Json => arr(
  initCommands()
    .append(domRootMessage())
    .concat(networkMessages(40))
    .concat(debuggerMessages(40))
    .concat(timelineMessages(60))
    .concat(heapMessages(20))
    .append(profilerCompleteMessage(240)),
);

type Stats = {
  readonly values: Int;
  readonly objects: Int;
  readonly arrays: Int;
  readonly strings: Int;
  readonly numbers: Int;
  readonly bools: Int;
  readonly nulls: Int;
  readonly letters: Int;
  readonly numSum: number;
  readonly methods: Int;
  readonly exprLocs: Int;
};

const emptyStats: Stats = {
  values: 0, objects: 0, arrays: 0, strings: 0, numbers: 0, bools: 0, nulls: 0,
  letters: 0, numSum: 0.0, methods: 0, exprLocs: 0,
};

const foldFields = (s: Stats, fld: Field): Stats => {
  const isMethod = fld.name === "method" ? 1 : 0;
  const isExprLoc = fld.name === "expressionLocation" ? 1 : 0;
  const s1: Stats = {
    values: s.values, objects: s.objects, arrays: s.arrays, strings: s.strings,
    numbers: s.numbers, bools: s.bools, nulls: s.nulls, letters: s.letters,
    numSum: s.numSum, methods: s.methods + isMethod, exprLocs: s.exprLocs + isExprLoc,
  };
  return collectStats(s1, fld.value);
};

const collectStats = (s: Stats, j: Json): Stats => match(j, {
  nul: () => ({
    values: s.values + 1, objects: s.objects, arrays: s.arrays, strings: s.strings,
    numbers: s.numbers, bools: s.bools, nulls: s.nulls + 1, letters: s.letters,
    numSum: s.numSum, methods: s.methods, exprLocs: s.exprLocs,
  }),
  bool: () => ({
    values: s.values + 1, objects: s.objects, arrays: s.arrays, strings: s.strings,
    numbers: s.numbers, bools: s.bools + 1, nulls: s.nulls, letters: s.letters,
    numSum: s.numSum, methods: s.methods, exprLocs: s.exprLocs,
  }),
  num: (x) => ({
    values: s.values + 1, objects: s.objects, arrays: s.arrays, strings: s.strings,
    numbers: s.numbers + 1, bools: s.bools, nulls: s.nulls, letters: s.letters,
    numSum: s.numSum + x.value, methods: s.methods, exprLocs: s.exprLocs,
  }),
  str: (x) => ({
    values: s.values + 1, objects: s.objects, arrays: s.arrays, strings: s.strings + 1,
    numbers: s.numbers, bools: s.bools, nulls: s.nulls, letters: s.letters + x.value.length(),
    numSum: s.numSum, methods: s.methods, exprLocs: s.exprLocs,
  }),
  arr: (x) => x.items.fold({
    values: s.values + 1, objects: s.objects, arrays: s.arrays + 1, strings: s.strings,
    numbers: s.numbers, bools: s.bools, nulls: s.nulls, letters: s.letters,
    numSum: s.numSum, methods: s.methods, exprLocs: s.exprLocs,
  }, collectStats),
  obj: (x) => x.fields.fold({
    values: s.values + 1, objects: s.objects + 1, arrays: s.arrays, strings: s.strings,
    numbers: s.numbers, bools: s.bools, nulls: s.nulls, letters: s.letters,
    numSum: s.numSum, methods: s.methods, exprLocs: s.exprLocs,
  }, foldFields),
});

const round = (data: Bytes, n: Int, last: string): string =>
  n <= 0 ? last : match(parse(data), {
    ok: (r) => {
      const s = collectStats(emptyStats, r.value);
      const again = write(r.value);
      const line = `bytes=${data.length().show()} values=${s.values.show()} obj=${s.objects.show()} arr=${s.arrays.show()} str=${s.strings.show()} num=${s.numbers.show()} bool=${s.bools.show()} null=${s.nulls.show()} letters=${s.letters.show()} sum=${s.numSum.toFixed(4)} methods=${s.methods.show()} exprLocs=${s.exprLocs.show()} same=${text(utf8(again) === data)}`;
      return round(data, n - 1, line);
    },
    err: (e) => `error at ${e.error.at.show()}: ${e.error.what}`,
  });

const run = (): string => {
  const data = utf8(write(buildInspectorPayload()));
  return round(data, 6, "");
};

export const main: Main = run();
