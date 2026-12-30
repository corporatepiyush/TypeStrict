// Routes whose parameters are read off the pattern: a handler cannot ask for one that is
// not there, and every `:name` is a string by the time it runs.
type PathNames<P extends string> =
  P extends `${string}:${infer N}/${infer Rest}` ? N | PathNames<`/${Rest}`>
  : P extends `${string}:${infer N}` ? N : never;
type PathParams<P extends string> = { readonly [K in PathNames<P>]: string };
declare const routeBrand: unique symbol;
interface HttpRoute<F extends Effect> extends Inert { readonly [routeBrand]: () => F }
type HttpMethod = "GET" | "POST";
declare function route<P extends string, F extends Effect>(
  method: HttpMethod, pattern: P & LiteralText<P>, handle: (params: PathParams<P>, request: Request) => IO<Response, never, F>,
): HttpRoute<F>;
type RouteEffects<R> = R extends HttpRoute<infer F> ? F : never;
// The first route whose method and pattern fit; 404 if none does.
declare function router<R extends HttpRoute<Effect>>(...routes: R[]): (request: Request) => IO<Response, never, RouteEffects<R>>;
