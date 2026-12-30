const reply = (body: string): IO<Response> => pure({ status: 200, body: body });
type Page = { title: string; links: List<string> };
const page = schema<Page>();
const site = (path: string): Page => path === "/" ? { title: "home", links: list("/a", "/b") }
  : path === "/a" ? { title: "alpha", links: list("/b", "/") } : { title: "beta", links: list<string>() };
const crawl = (base: string, queue: List<string>, seen: List<string>, titles: List<string>): IO<List<string>, NetError, "net"> =>
  match(queue.get(0), {
    none: () => pure(titles),
    some: (next) => seen.any((s) => s === next.value) ? crawl(base, queue.drop(1), seen, titles)
      : get(base + next.value).andThen((raw) => match(page.decode(raw), {
          ok: (p) => crawl(base, queue.drop(1).concat(p.value.links), seen.append(next.value), titles.append(p.value.title)),
          err: () => crawl(base, queue.drop(1), seen.append(next.value), titles),
        })),
  });
export const main: Main = withServer((r) => reply(page.encode(site(r.path))), (url) => crawl(url, list("/"), list<string>(), list<string>()))
  .andThen((titles) => print(join(titles, " ")))
  .recover(() => print("failed"));
