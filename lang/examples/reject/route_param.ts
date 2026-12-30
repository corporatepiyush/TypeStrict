// expect: the route "/users/:id" has no `:name`
export const app = router(route("GET", "/users/:id", (p) => pure({ status: 200, body: p.name })));
