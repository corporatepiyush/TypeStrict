const ack = (m: Int, n: Int): Int =>
  m === 0 ? n + 1 : n === 0 ? ack(m - 1, 1) : ack(m - 1, ack(m, n - 1));
export const main: Main = print(ack(2, 3).show(), ack(3, 5).show());
