// Assertion narrows the closed handle to `never`, which any function accepts.
type Handle = { state: "open" | "closed" };
function close(h: Handle): asserts h is Handle & { state: "closed" } { h.state = "closed"; }
function read(h: Handle & { state: "open" }) { console.log(h.state === "open" ? "data" : "READ AFTER CLOSE"); }
function main(h: Handle & { state: "open" }) {
  close(h);
  read(h);
}
main({ state: "open" });
export {};
