type Reading_ = { sensor: string; value: Int };
type Summary = { sensor: string; max: Int; samples: Int };
const input = schema<List<Reading_>>().encode(range(0, 200).map((i) => ({ sensor: i % 3 === 0 ? "t" : "h", value: i * 37 % 101 })));
const summarise = (rows: List<Reading_>): List<Summary> => {
  const byName = rows.fold(dict<string, Summary>(), (d, r) => {
    const old = d.get(r.sensor).orElse({ sensor: r.sensor, max: 0, samples: 0 });
    return d.set(r.sensor, { sensor: r.sensor, max: old.max < r.value ? r.value : old.max, samples: old.samples + 1 });
  });
  return byName.keys().flatMap((k) => byName.get(k).map((s) => list<Summary>(s)).orElse(list<Summary>()));
};
export const main: Main = writing("raw.json", (f) => f.write(input))
  .andThen(() => reading("raw.json", (f) => f.read()))
  .andThen((raw) => match(schema<List<Reading_>>().decode(raw), {
    ok: (o) => print(schema<List<Summary>>().encode(summarise(o.value))),
    err: () => print("bad input"),
  }))
  .recover(() => print("file error"));
