// A matrix of floats whose shape is in its type, so a product of the wrong shapes is refused.
declare const gridBrand: unique symbol;
interface Grid<in out R extends number, in out C extends number> extends Inert {
  readonly [gridBrand]: (rows: R, columns: C) => [R, C];
  at(row: Int, column: Int): Option<number>;
  mul<K extends number>(other: Grid<C, K>): Grid<R, K>;
  plus(other: Grid<R, C>): Grid<R, C>;
  transposed(): Grid<C, R>;
  sum(): number;
  cells(): List<number>; // row after row
}
declare function gridOf<R extends number, C extends number>(
  rows: R & NoInfer<OneLength<R>>, columns: C & NoInfer<OneLength<C>>, at: (row: Int, column: Int) => number,
): Grid<R, C>;
