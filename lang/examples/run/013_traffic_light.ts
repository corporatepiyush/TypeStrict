type Light = { tag: "red" } | { tag: "amber" } | { tag: "green" };
const next = (l: Light): Light => match(l, { red: () => ({ tag: "green" }), green: () => ({ tag: "amber" }), amber: () => ({ tag: "red" }) });
const name = (l: Light): string => match(l, { red: () => "red", amber: () => "amber", green: () => "green" });
const states = range(0, 6).fold(list<Light>({ tag: "red" }), (seen, i) => seen.append(next(seen.get(i).orElse({ tag: "red" }))));
export const main: Main = print(join(states.map(name), " "));
