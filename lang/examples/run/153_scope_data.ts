// Plain data may leave a scope, however it is built: recursive records, unions inside
// containers, and functions that return data.
type Note = { text: string; replies: List<Note> };
type Mood = { tag: "calm" } | { tag: "loud"; times: Int };
type Summary = { first: Note; moods: List<Mood>; mark: Option<(text: string) => string> };
const load = reading("note.txt", (f) => f.readText().map((body): Summary => ({
  first: { text: body, replies: list<Note>({ text: "re", replies: list<Note>() }) },
  moods: list<Mood>({ tag: "calm" }, { tag: "loud", times: body.length() }),
  mark: some((text: string) => `> ${text}`),
})));
export const main: Main = Do(function* () {
  yield* writing("note.txt", (f) => f.write("hello"));
  const s = yield* load;
  const task = yield* scoped((scope) => Do(function* () {
    const fiber = yield* scope.fork(pure(s.first.replies.len()));
    return yield* fiber.join();
  }));
  yield* print(s.mark.map((m) => m(s.first.text)).orElse(""), task.show(), s.moods.len().show());
  return unit;
}).recover((_) => print("file trouble"));
