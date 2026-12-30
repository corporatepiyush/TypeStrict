export type Sale = { region: string; units: Int; price: Int };
export const north = (xs: List<Sale>): List<Sale> => xs.filter((s) => s.region === "north");
export const revenues = (xs: List<Sale>): List<Int> => north(xs).map((s) => s.units * s.price);
