// The same documents as the Go and Rust table: an annotation, then a hand-written parser.
class Port {
  readonly #n: number;
  private constructor(n: number) { this.#n = n; }
  static parse(v: unknown): Port | undefined {
    return typeof v === "number" && Number.isInteger(v) && v > 0 && v < 65536 ? new Port(v) : undefined;
  }
  get value() { return this.#n; }
}
type Config = { host: string; port: number };

function parseConfig(doc: string): { host: string; port: Port } | undefined {
  const v: unknown = JSON.parse(doc);
  if (typeof v !== "object" || v === null) return undefined;
  if (Object.keys(v).some((k) => k !== "host" && k !== "port")) return undefined;
  if (!("host" in v) || typeof v.host !== "string" || !("port" in v)) return undefined;
  const port = Port.parse(v.port);
  return port && { host: v.host, port };
}

const cases: [string, string][] = [
  ["missing field", `{"host":"a"}`],
  ["unknown field", `{"host":"a","port":1,"admin":true}`],
  ["duplicate key", `{"host":"a","port":1,"port":2}`],
  ["wrong case", `{"host":"a","PORT":7}`],
  ["null", `{"host":"a","port":null}`],
  ["breaks invariant", `{"host":"a","port":0}`],
  ["wrong type", `{"host":"a","port":"x"}`],
  ["valid", `{"host":"a","port":8080}`],
];
for (const [name, doc] of cases) {
  const annotated: Config = JSON.parse(doc);
  console.log(`${name}: annotation takes ${JSON.stringify(annotated.port)}`);
  const parsed = parseConfig(doc);
  console.log(`${name}: parser ${parsed ? `takes ${parsed.port.value}` : "rejects"}`);
}
export {};
