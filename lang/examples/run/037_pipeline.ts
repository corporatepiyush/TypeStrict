type Sale = { region: string; amount: Int };
const sales = list<Sale>({ region: "north", amount: 120 }, { region: "south", amount: 80 }, { region: "north", amount: 45 }, { region: "east", amount: 200 });
const totals = sales.fold(dict<string, Int>(), (d, s) => d.set(s.region, d.get(s.region).orElse(0) + s.amount));
export const main: Main = print(join(totals.keys().map((r) => r + " " + totals.get(r).orElse(0).show()), ", "));
