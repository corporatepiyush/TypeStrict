// The longest sleep there is must still be a long one: it once wrapped round to no time at all.
const forever = sleep(9007199254740991);
export const main: Main = timeout(20, forever)
  .andThen((done) => print(done.map((_) => "woke").orElse("still asleep")))
  .andThen(() => timeout(9007199254740991, sleep(1)))
  .andThen((done) => print(done.map((_) => "in time").orElse("late")));
