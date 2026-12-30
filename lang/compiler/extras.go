// The newer library: secrets, protocols, matrices, routes and files.
package main

import (
	"fmt"
	"strconv"
	"strings"
)

// extra compiles the library calls whose shape depends on their arguments' types.
func (e *emitter) extra(n *node, name string, args []*node, want *Type) (string, *Type) {
	text := simple(tString)
	switch name {
	case "ratio":
		return e.expr(args[0], simple(tFloat))
	case "once":
		return e.expr(args[0], want)
	case "secret":
		return "rt.NewSecret(" + e.args(args, text) + ")", of(tSecret, text)
	case "protocol":
		return e.fail(n, "`protocol` is not supported by the compiler yet")
	case "collect":
		items, t := e.expr(args[0], nil)
		return "rt.Collect(" + items + ")", of(tResult, of(tList, t.elem().elem()))
	case "somes":
		items, t := e.expr(args[0], nil)
		return "rt.Somes(" + items + ")", of(tList, t.elem().elem())
	case "exists":
		return "rt.Exists(" + e.args(args, text) + ")", of(tIO, simple(tBool))
	case "remove":
		return "rt.Remove(" + e.args(args, text) + ")", of(tIO, simple(tUnit))
	case "listFiles":
		return "rt.ListFiles(" + e.args(args, text) + ")", of(tIO, of(tList, text))
	case "foldLines":
		path, _ := e.expr(args[0], text)
		var w *Type
		if want != nil && want.K == tIO {
			w = want.elem()
		}
		if !w.known() {
			w = e.ioOf(n, want)
			if !w.known() {
				w = nil
			}
		}
		start, st := e.value(args[1], w)
		step, _ := e.lambda(args[2], []*Type{st, text}, st)
		return "rt.FoldLines(" + path + ", " + start + ", " + step + ")", of(tIO, st)
	case "route":
		return e.route(n, args)
	case "router":
		var routes []string
		for _, a := range args {
			code, _ := e.expr(a, nil)
			routes = append(routes, code)
		}
		handler := &Type{K: tFunc, Args: []*Type{named(tRecord, "rt.Request")}, Ret: of(tIO, named(tRecord, "rt.Response"))}
		return "rt.Router(" + strings.Join(routes, ", ") + ")", handler
	}
	return e.fail(n, "`%s` is not supported by the compiler yet", name)
}

// route turns a handler of typed parameters into one of the matched strings.
func (e *emitter) route(n *node, args []*node) (string, *Type) {
	if args[1].kind != kString {
		return e.fail(args[1], "a route pattern is a literal")
	}
	pattern := args[1].text
	seen := map[string]bool{}
	for _, name := range pathNames(pattern) {
		if !validRouteParam(name) {
			return e.fail(args[1], "route parameter `:%s` must be a simple identifier", name)
		}
		if seen[name] {
			return e.fail(args[1], "route pattern repeats parameter `:%s`", name)
		}
		seen[name] = true
	}
	params := e.reg.params(pattern)
	request := named(tRecord, "rt.Request")
	handle, _ := e.lambda(args[2], []*Type{params, request}, of(tIO, named(tRecord, "rt.Response")))
	var values []string
	for i, name := range pathNames(pattern) {
		values = append(values, fmt.Sprintf("%s: values__r[%d]", exported(name), i))
	}
	method, _ := e.expr(args[0], simple(tString))
	return fmt.Sprintf("rt.NewRoute(%s, %s, func(values__r []string, request__r rt.Request) rt.IO[rt.Response] {\nreturn (%s)(%s{%s}, request__r)\n})",
		method, strconv.Quote(pattern), handle, params, strings.Join(values, ", ")), named(tOpaque, "Route")
}

// opaqueMethod covers the methods of protocols and matrices.
