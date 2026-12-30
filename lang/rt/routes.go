package rt

import "strings"

// Route is a method, a pattern and its handler.
type Route struct {
	method string
	want   []string // the pattern's segments, split once
	handle func([]string, Request) IO[Response]
}

// NewRoute builds a route.
func NewRoute(method, pattern string, handle func([]string, Request) IO[Response]) Route {
	return Route{method, strings.Split(pattern, "/"), handle}
}

// match returns the values of the `:name` segments, in order.
func (r Route) match(method string, got []string) ([]string, bool) {
	if method != r.method {
		return nil, false
	}
	want := r.want
	if len(want) != len(got) {
		return nil, false
	}
	var values []string
	for i, w := range want {
		switch {
		case strings.HasPrefix(w, ":") && got[i] != "" && got[i] != "." && got[i] != "..":
			values = append(values, got[i])
		case w != got[i]:
			return nil, false
		}
	}
	return values, true
}

// Router dispatches a request to the first matching route.
func Router(routes ...Route) func(Request) IO[Response] {
	return func(request Request) IO[Response] {
		path := strings.Split(request.Path, "/")
		for _, r := range routes {
			if values, ok := r.match(request.Method, path); ok {
				return r.handle(values, request)
			}
		}
		return Pure(Response{Status: 404, Body: "not found"})
	}
}
