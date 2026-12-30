const csv = " alice, bob ,carol ";
const names = csv.split(",").map((n) => n.trim());
export const main: Main = print(join(names, "|"), names.len().show(), join(names.filter((n) => n.startsWith("b")), ","));
