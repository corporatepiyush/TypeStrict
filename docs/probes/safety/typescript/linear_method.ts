// Best case: method calls on the closed variable are rejected.
type Handle = { state: "open" | "closed"; read(): string };
function close(h: Handle): asserts h is Handle & { state: "closed" } { h.state = "closed"; }
function main(h: Handle & { state: "open" }) {
  close(h);
  h.read();
}
export { main };
