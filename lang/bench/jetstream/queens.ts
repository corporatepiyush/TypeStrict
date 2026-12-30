// N queens, all solutions (a classic): backtracking with immutable lists of placements.
const n = 11;
const safe = (queens: List<Int>, column: Int): boolean =>
  queens.enumerate().all((q) => q.item !== column && (q.item - column).abs() !== queens.len() - q.index);
const place = (queens: List<Int>): Int =>
  queens.len() === n ? 1
  : range(0, n).fold(0, (total, column) => safe(queens, column) ? total + place(queens.append(column)) : total);
export const main: Main = place(list<Int>()).show();
