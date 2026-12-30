// Run-time forms of refinements, type classes and the in-file database.
package rt

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Refinement is a checked rule, the proof that a value passed it.
type Refinement[T any] struct{ holds func(T) bool }

// NewRefinement wraps a predicate.
func NewRefinement[T any](holds func(T) bool) Refinement[T] { return Refinement[T]{holds} }

// Holds is the check itself, for a schema to run on what it reads.
func (r Refinement[T]) Holds(v T) bool { return r.holds(v) }

// Parse gives the value only if the rule holds.
func (r Refinement[T]) Parse(v T) Option[T] {
	if r.holds(v) {
		return Some(v)
	}
	return None[T]()
}

var Port = NewRefinement(func(n Int) bool { return n > 0 && n < 65536 })

// Ordering is the result of a comparison.
type Ordering interface{ isOrdering() }
type Less struct{}
type Equal struct{}
type Greater struct{}

// The three results.
func (Less) isOrdering()    {}
func (Equal) isOrdering()   {}
func (Greater) isOrdering() {}

// Eq, Show and Ord are the dictionaries behind generic code over any type.
type Eq[T any] struct{ Equals func(T, T) bool }
type Show[T any] struct{ Show func(T) string }
type Ord[T any] struct {
	Equals  func(T, T) bool
	Compare func(T, T) Ordering
	natural func(T, T) int           // for numbers and text: the same order, with nothing in between
	find    func([]T, T) (int, bool) // and a search of sorted keys written for the type
	shared  *Ord[T]                  // OPT-M3: singleton pointer so Dict[K,V] holds 8B *Ord[K] with 0 allocs
}

// cmp compares with the fastest means the type offers.
func (o Ord[T]) cmp(a, b T) int {
	if o.natural != nil {
		return o.natural(a, b)
	}
	switch o.Compare(a, b).(type) {
	case Less:
		return -1
	case Greater:
		return 1
	}
	return 0
}

// OrdBy is the order of a built-in comparable type.
// RT21: uses cmp.Compare for Equals and Compare so NaN ordering and equality are consistent
// across Unique, SortBy, Dict, and Max.
func OrdBy[T cmp.Ordered]() Ord[T] {
	return Ord[T]{
		natural: cmp.Compare[T],
		find:    slices.BinarySearch[[]T, T],
		Equals:  func(a, b T) bool { return cmp.Compare(a, b) == 0 },
		Compare: func(a, b T) Ordering {
			switch c := cmp.Compare(a, b); {
			case c < 0:
				return Less{}
			case c > 0:
				return Greater{}
			}
			return Equal{}
		},
	}
}

// findInt and findString are monomorphic binary searches for Dict[Int, V] and
// Dict[string, V], avoiding generic dictionary indirection inside slices.BinarySearch.
// OPT-M3: branchless power-of-two step eliminates branch mispredictions on arm64/x86_64.
func findInt(keys []Int, k Int) (int, bool) {
	n := len(keys)
	lo := 0
	for n > 1 {
		half := n >> 1
		if keys[lo+half] <= k {
			lo += half
		}
		n -= half
	}
	if lo < len(keys) {
		v := keys[lo]
		if v == k {
			return lo, true
		}
		if v < k {
			return lo + 1, false
		}
	}
	return lo, false
}

func findString(keys []string, k string) (int, bool) {
	lo, hi := 0, len(keys)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if keys[mid] < k {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo, lo < len(keys) && keys[lo] == k
}

var (
	IntOrd = func() Ord[Int] {
		o := OrdBy[Int]()
		o.find = findInt
		p := new(Ord[Int])
		*p = o
		o.shared = p
		return o
	}()
	TextOrd = func() Ord[string] {
		o := OrdBy[string]()
		o.find = findString
		p := new(Ord[string])
		*p = o
		o.shared = p
		return o
	}()
)

// Derive orders and prints a value by its structure, field by field.
type Derived[T any] struct {
	compare func(a, b T) int
	Equals  func(T, T) bool
	Compare func(T, T) Ordering
	Show    func(T) string
}

// Derive orders and shows a value by looking at it, for the shapes the compiler does not
// write a comparison for.
func Derive[T any]() Derived[T] {
	// through the address, so that a union is seen as one: two of its variants are unequal
	// even when their fields agree
	return DeriveBy(func(a, b T) int { return structural(reflect.ValueOf(&a).Elem(), reflect.ValueOf(&b).Elem(), 0) })
}

// Alike is equality all the way down, for the shapes with no comparison written for them.
func Alike[T any](a, b T) bool {
	return structural(reflect.ValueOf(&a).Elem(), reflect.ValueOf(&b).Elem(), 0) == 0
}

// DeriveBy is the same with the comparison given.
func DeriveBy[T any](compare func(a, b T) int) Derived[T] {
	return Derived[T]{
		compare: compare,
		Equals:  func(a, b T) bool { return compare(a, b) == 0 },
		Compare: func(a, b T) Ordering {
			switch c := compare(a, b); {
			case c < 0:
				return Less{}
			case c > 0:
				return Greater{}
			}
			return Equal{}
		},
		Show: func(v T) string { return showText(v) },
	}
}

// Ord is the order alone; sorting and dictionaries call the comparison directly.
func (d Derived[T]) Ord() Ord[T] {
	return Ord[T]{Equals: d.Equals, Compare: d.Compare, natural: d.compare}
}

// CompareOrdered compares numbers and text.
func CompareOrdered[T cmp.Ordered](a, b T) int { return cmp.Compare(a, b) }

// CompareBool orders false before true.
func CompareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case b:
		return -1
	}
	return 1
}

// CompareList compares lists element by element.
func CompareList[T any](each func(a, b T) int) func(a, b List[T]) int {
	return func(a, b List[T]) int { return slices.CompareFunc(a.Items, b.Items, each) }
}

// CompareLists orders two lists by their items, where no function value need be made.
func CompareLists[T any](a, b List[T], each func(a, b T) int) int {
	return slices.CompareFunc(a.Items, b.Items, each)
}

// cased is a value that is one of two cases: which, and what it holds. `none` is below `some`
// and an error below a success, as in Haskell.
type cased interface{ which() (int, any) }

func (o Option[T]) which() (int, any) {
	if !o.Some {
		return 0, nil
	}
	return 1, &o.Value
}

func (r Result[T]) which() (int, any) {
	if r.IsErr {
		return 0, &r.Err
	}
	return 1, &r.Value
}

// structural compares any two values of one type, for derived orders.
func structural(a, b reflect.Value, depth int) int {
	if depth%walkLevels == walkLevels-1 { // go on with a stack of its own
		var found int
		afresh(func() { found = structural(a, b, depth+1) })
		return found
	}
	// the compiler and the checker refuse these; were one to get this far, stopping tells
	// nothing about it, where an answer would
	if a.Kind() == reflect.Func {
		Trap("a function cannot be compared")
	}
	if a.Kind() == reflect.Struct && a.CanInterface() {
		if _, secret := a.Interface().(interface{ sealedSecret() }); secret {
			Trap("a secret cannot be compared")
		}
	}
	switch a.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return cmp.Compare(a.Int(), b.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return cmp.Compare(a.Uint(), b.Uint())
	case reflect.Float32, reflect.Float64:
		return cmp.Compare(a.Float(), b.Float())
	case reflect.String:
		return cmp.Compare(a.String(), b.String())
	case reflect.Bool:
		return cmp.Compare(strconv.FormatBool(a.Bool()), strconv.FormatBool(b.Bool()))
	case reflect.Struct:
		// RT3: compare List[T] solely by its exported `Items` slice — NEVER inspect the
		// private `end *atomic.Int64` field (which caused wrong equality, nil-deref panics,
		// and concurrent data races when one list had an append cursor and another did not).
		if a.Type().PkgPath() == "lang/rt" && strings.HasPrefix(a.Type().Name(), "List[") {
			return structural(a.Field(0), b.Field(0), depth+1)
		}
		if a.CanInterface() {
			if x, ok := a.Interface().(cased); ok { // only what its case holds is looked at
				i, inA := x.which()
				j, inB := b.Interface().(cased).which()
				if i != j || inA == nil {
					return cmp.Compare(i, j)
				}
				return structural(reflect.ValueOf(inA).Elem(), reflect.ValueOf(inB).Elem(), depth+1)
			}
		}
		if a.CanInterface() { // a dictionary is what it holds, not how its tree is shaped
			if x, ok := a.Interface().(interface{ entries() ([]any, []any) }); ok {
				xk, xv := x.entries()
				yk, yv := b.Interface().(interface{ entries() ([]any, []any) }).entries()
				for i := range min(len(xk), len(yk)) {
					if c := structural(reflect.ValueOf(&xk[i]).Elem(), reflect.ValueOf(&yk[i]).Elem(), depth+1); c != 0 {
						return c
					}
					if c := structural(reflect.ValueOf(&xv[i]).Elem(), reflect.ValueOf(&yv[i]).Elem(), depth+1); c != 0 {
						return c
					}
				}
				return cmp.Compare(len(xk), len(yk))
			}
		}
		for i := range a.NumField() {
			if c := structural(a.Field(i), b.Field(i), depth+1); c != 0 {
				return c
			}
		}
	case reflect.Pointer: // a record or nil-leaf ADT that holds itself (RT3, OPT-C8)
		if a.IsNil() || b.IsNil() {
			if a.IsNil() == b.IsNil() {
				return 0
			}
			if a.CanInterface() && b.CanInterface() {
				one, ranked := a.Interface().(interface{ Rank__() int })
				other, too := b.Interface().(interface{ Rank__() int })
				if ranked && too {
					return cmp.Compare(one.Rank__(), other.Rank__())
				}
			}
			if a.IsNil() {
				return -1
			}
			return 1
		}
		return structural(a.Elem(), b.Elem(), depth+1)
	case reflect.Slice:
		for i := range min(a.Len(), b.Len()) {
			if c := structural(a.Index(i), b.Index(i), depth+1); c != 0 {
				return c
			}
		}
		return cmp.Compare(a.Len(), b.Len())
	case reflect.Interface:
		x, y := a.Elem(), b.Elem()
		if !x.IsValid() || !y.IsValid() { // nothing is below something
			return cmp.Compare(strconv.FormatBool(x.IsValid()), strconv.FormatBool(y.IsValid()))
		}
		if x.Type() != y.Type() {
			// cases of a union go in the order it declares them; unlike kinds by their names
			if x.CanInterface() && y.CanInterface() {
				one, ranked := x.Interface().(interface{ Rank__() int })
				other, too := y.Interface().(interface{ Rank__() int })
				if ranked && too {
					return cmp.Compare(one.Rank__(), other.Rank__())
				}
			}
			return cmp.Compare(x.Type().Name(), y.Type().Name())
		}
		return structural(x, y, depth+1)
	}
	return 0
}

// ---- a database that is a JSON file: {"table": [ {...}, ... ]} ----

// DbError says why a database operation failed.
type DbError interface{ isDbError() }
type DbFailed struct{ Reason string }

func (DbFailed) isDbError() {}

// Database is a file of records, opened by path.
type Database struct{ path string }

// NewDatabase names the file a database lives in.
func NewDatabase(path string) Database { return Database{path} }

// Query runs a statement the checker has already validated against the schema.
func Query[R any](db Database, sql string, row Schema[R], columns []string, params ...any) IO[List[R]] {
	return func(env Env) (List[R], any) {
		fail := func(why string) (List[R], any) { return List[R]{}, DbFailed{why} }
		root, err := sandbox()
		if err != nil {
			return fail(err.Error())
		}
		b, err := root.ReadFile(db.path)
		if err != nil {
			return fail(err.Error())
		}
		if len(b) > maxInput { // RT11: bound database file size
			return fail("database file too large")
		}
		var tables map[string][]map[string]jsontext.Value
		if err := json.Unmarshal(b, &tables); err != nil {
			return fail("not a database file")
		}
		// RT11: quote-aware SQL tokenizer so string literals with spaces/commas stay intact.
		fields := splitSQL(sql)
		from, where := -1, len(fields)
		for i, f := range fields {
			if f == "FROM" && from < 0 {
				from = i
			}
			if f == "WHERE" && where == len(fields) {
				where = i
			}
		}
		if from < 0 || from+1 >= len(fields) {
			return fail("bad query")
		}
		var out []R
		next := 0
		table, there := tables[fields[from+1]]
		if !there {
			return fail("the database file has no table " + fields[from+1])
		}
		for _, record := range table {
			keep, p := true, next
			for i := where + 1; i+2 < len(fields); i += 4 {
				column, op, want := fields[i], fields[i+1], fields[i+2]
				if want == "?" {
					if p >= len(params) {
						return fail("missing query parameter")
					}
					enc, err := json.Marshal(params[p])
					if err != nil {
						return fail("bad parameter")
					}
					want, p = string(enc), p+1
				}
				keep = keep && satisfies(record[column], op, want)
			}
			if !keep {
				continue
			}
			picked := map[string]jsontext.Value{}
			for _, c := range columns {
				picked[c] = record[c]
			}
			raw, err := json.Marshal(picked)
			if err != nil {
				return fail("bad row")
			}
			r := row.Decode(Untrusted{raw})
			if r.IsErr {
				return fail(fmt.Sprintf("row does not match the schema: %+v", r.Err))
			}
			out = append(out, r.Value)
		}
		return List[R]{Items: out}, nil
	}
}

// splitSQL tokenizes a simple SQL query while keeping single- and double-quoted literals
// (including spaces and commas inside them) intact (`RT11`).
func splitSQL(sql string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	var quote byte
	for i := 0; i < len(sql); i++ {
		c := sql[i]
		if quote != 0 {
			cur.WriteByte(c)
			if c == quote {
				if i+1 < len(sql) && sql[i+1] == quote { // escaped '' inside SQL string
					cur.WriteByte(sql[i+1])
					i++
					continue
				}
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
			cur.WriteByte(c)
		case ' ', '\t', '\r', '\n', ',':
			flush()
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	return out
}

// satisfies tests one stored field against a query condition.
func satisfies(have jsontext.Value, op, want string) bool {
	text := string(have)
	if strings.HasPrefix(want, "'") {
		var s string
		if json.Unmarshal(have, &s) != nil {
			return false
		}
		text, want = s, strings.Trim(want, "'")
	} else if strings.HasPrefix(want, `"`) {
		var s, w string
		if json.Unmarshal(have, &s) != nil || json.Unmarshal([]byte(want), &w) != nil {
			return false
		}
		text, want = s, w
	}
	a, errA := strconv.ParseFloat(text, 64)
	b, errB := strconv.ParseFloat(want, 64)
	numbers := errA == nil && errB == nil
	switch op {
	case "=":
		return text == want
	case "<":
		return numbers && a < b || !numbers && text < want
	case ">":
		return numbers && a > b || !numbers && text > want
	}
	return false
}

// Newtype is the key to an abstract type. It holds nothing: the type exists only for tsc.
type Newtype[T any] struct{}

// TagNumber reads the number that tells a case apart.
func TagNumber(tag string) Int {
	n, _ := strconv.ParseInt(tag, 10, 64)
	return Int(n)
}

// CompareData orders two values of any data type, by their shape.
func CompareData[T any](a, b T) int {
	return structural(reflect.ValueOf(&a).Elem(), reflect.ValueOf(&b).Elem(), 0)
}

// walkLevels is how far a walk of a value goes before it continues on a stack of its own.
const walkLevels = 10000

// afresh runs a step on a new goroutine and waits for it, passing on what stops it.
func afresh(step func()) {
	done := make(chan any, 1)
	go func() {
		defer func() { done <- recover() }()
		step()
	}()
	if stopped := <-done; stopped != nil {
		panic(stopped)
	}
}
