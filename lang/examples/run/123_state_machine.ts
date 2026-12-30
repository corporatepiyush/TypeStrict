type State = { tag: "idle" } | { tag: "busy"; job: string };
const step = (s: State): State => match(s, { idle: (): State => ({ tag: "busy", job: "j" }), busy: (b) => ({ tag: "idle" }) });
const states = range(0, 3).fold(list<State>({ tag: "idle" }), (acc, i) => acc.append(step(acc.get(i).orElse({ tag: "idle" }))));
export const main: Main = print(join(states.map((s) => s.tag), " "), states.filter((s) => s.tag === "busy").len().show());
