// Recursive Ackermann, Fibonacci, and Takeuchi (JetStream 3.0 / SunSpider controlflow-recursive).
const ack = (m: Int, n: Int): Int =>
  m === 0 ? n + 1 : n === 0 ? ack(m - 1, 1) : ack(m - 1, ack(m, n - 1));

const fib = (n: Int): Int =>
  n < 2 ? 1 : fib(n - 2) + fib(n - 1);

const tak = (x: Int, y: Int, z: Int): Int =>
  y >= x ? z : tak(tak(x - 1, y, z), tak(y - 1, z, x), tak(z - 1, x, y));

const oneRound = (i: Int, acc: Int): Int =>
  i > 5
    ? acc
    : oneRound(i + 1, acc + ack(3, i) + fib(17 + i) + tak(3 * i + 3, 2 * i + 2, i + 1));

const repeat = (r: Int, limit: Int, acc: Int): Int =>
  r >= limit ? acc : repeat(r + 1, limit, acc + oneRound(3, 0));

const single = oneRound(3, 0);
const total = repeat(0, 200, 0);
export const main: Main = `${single.show()} ${total.show()}`;
