const slow: IO<string, never, "clock"> = sleep(300).map(() => "slow");
const quick: IO<string> = pure("quick");
const report = (r: Option<string>): IO<Unit, never, "console"> => print(r.orElse("timed out"));
export const main: Main = timeout(20, slow).andThen(report).andThen(() => timeout(200, quick).andThen(report));
