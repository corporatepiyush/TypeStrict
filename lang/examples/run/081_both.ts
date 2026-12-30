const work = (name: string, ms: Natural): IO<string, never, "clock"> => sleep(ms).map(() => name);
export const main: Main = both(work("slow", 30), work("fast", 1)).andThen((r) => print(r.first, r.second));
