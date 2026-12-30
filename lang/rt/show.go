// Writing a value of any type as the language writes it, where no function was written for its
// type: the same value always prints the same text, and a secret never prints.
package rt

import (
	"reflect"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// page is what `show` writes into, and how deep in the value it is.
type page struct {
	strings.Builder
	depth int
}

// shown is a library type that writes itself.
type shown interface{ show(*page) }

// showText renders any value for `show`.
func showText(v any) string {
	var b page
	showValue(&b, reflect.ValueOf(v))
	return b.String()
}

// Shown is `show` of a value whose type has no function of its own: a type parameter, or one
// of the library's unions.
func Shown[T any](v T) string { return showText(v) }

// showValue walks a value by reflection, on a fresh stack now and then, so that a value a
// million deep is written and not refused.
func showValue(b *page, v reflect.Value) {
	b.depth++
	if b.depth%walkLevels == 0 {
		afresh(func() { showKind(b, v) })
	} else {
		showKind(b, v)
	}
	b.depth--
}

// showKind writes one value, whose parts go back through showValue.
func showKind(b *page, v reflect.Value) {
	switch v.Kind() {
	case reflect.Invalid:
		b.WriteString("none")
	case reflect.Bool:
		b.WriteString(strconv.FormatBool(v.Bool()))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		b.WriteString(strconv.FormatInt(v.Int(), 10))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		b.WriteString(strconv.FormatUint(v.Uint(), 10))
	case reflect.Float32, reflect.Float64:
		b.WriteString(numberText(v.Float()))
	case reflect.String:
		b.WriteString(strconv.Quote(v.String()))
	case reflect.Interface:
		showValue(b, v.Elem())
	case reflect.Struct:
		showStruct(b, v)
	case reflect.Pointer: // a record or nil-leaf ADT that holds itself (`OPT-C8`)
		if v.CanInterface() {
			if t, ok := tagName(v.Interface()); ok {
				if v.IsNil() {
					b.WriteString("{ tag: " + strconv.Quote(t) + " }")
					return
				}
				showStructWithTag(b, v.Elem(), t)
				return
			}
		}
		if v.IsNil() {
			b.WriteString("none")
			return
		}
		showValue(b, v.Elem())
	case reflect.Slice:
		b.WriteByte('[')
		for i := range v.Len() {
			if i > 0 {
				b.WriteString(", ")
			}
			showValue(b, v.Index(i))
		}
		b.WriteByte(']')
	default:
		b.WriteString("?") // a function has no text
	}
}

// showStruct writes a record, or a case of a union with its `tag` first.
func showStruct(b *page, v reflect.Value) {
	showStructWithTag(b, v, "")
}

func showStructWithTag(b *page, v reflect.Value, forcedTag string) {
	tag := forcedTag
	if tag == "" && v.CanInterface() {
		x := v.Interface()
		if s, ok := x.(shown); ok {
			s.show(b)
			return
		}
		if t, ok := tagName(x); ok {
			tag = t
		} else if s, ok := x.(interface{ Show() string }); ok {
			b.WriteString(s.Show())
			return
		}
	}
	if v.Type() == reflect.TypeFor[Unit]() {
		b.WriteString("unit")
		return
	}
	// a tuple is held as a record of its positions, and written as it was built
	tuple := tag == "" && v.NumField() > 0 && v.Type().Field(0).IsExported() && fieldName(v.Type().Field(0)) == "0"
	written := 0
	// next opens the value before its first part and separates it from the one before
	next := func() {
		switch {
		case written > 0:
			b.WriteString(", ")
		case tuple:
			b.WriteByte('[')
		default:
			b.WriteString("{ ")
		}
		written++
	}
	if tag != "" {
		disc := "tag"
		if by, ok := v.Interface().(interface{ By__() string }); ok {
			disc = by.By__()
		}
		next()
		b.WriteString(disc + ": " + strconv.Quote(tag))
	}
	for i := range v.NumField() {
		f := v.Type().Field(i)
		if !f.IsExported() {
			continue // how a library value is held is not part of it
		}
		next()
		if !tuple {
			b.WriteString(fieldName(f) + ": ")
		}
		showValue(b, v.Field(i))
	}
	switch {
	case written == 0:
		b.WriteString("{}")
	case tuple:
		b.WriteByte(']')
	default:
		b.WriteString(" }")
	}
}

// fieldName is a field as the program wrote it, rune-safe for non-ASCII names (`RT21`).
func fieldName(f reflect.StructField) string {
	if name, _, _ := strings.Cut(f.Tag.Get("json"), ","); name != "" {
		return name
	}
	if f.Name == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(f.Name)
	return string(unicode.ToLower(r)) + f.Name[size:]
}

// Unit, temporal types, and Grid implement shown so they never render as "{}" (`RT8`, `RT21`).
func (Unit) show(b *page)        { b.WriteString("unit") }
func (i Instant) show(b *page)   { b.WriteString(i.Iso()) }
func (d DateTime) show(b *page)  { b.WriteString(d.Iso()) }
func (c CivilDate) show(b *page) { b.WriteString(c.Iso()) }
func (z Zone) show(b *page)      { b.WriteString(z.Name()) }
func (g Grid) show(b *page)      { showValue(b, reflect.ValueOf(g.v)) }

// Lists and dictionaries print their contents.
func (l List[T]) show(b *page) { showValue(b, reflect.ValueOf(l.Items)) }

// show writes a dictionary as its keys and values, in order.
func (d Dict[K, V]) show(b *page) {
	b.WriteByte('{')
	first := true
	d.each(func(k K, v V) bool {
		if !first {
			b.WriteString(", ")
		}
		first = false
		showValue(b, reflect.ValueOf(&k).Elem())
		b.WriteString(": ")
		showValue(b, reflect.ValueOf(&v).Elem())
		return true
	})
	b.WriteByte('}')
}

// show writes `some(...)` or `none`.
func (o Option[T]) show(b *page) {
	if !o.Some {
		b.WriteString("none")
		return
	}
	b.WriteString("some(")
	showValue(b, reflect.ValueOf(&o.Value).Elem())
	b.WriteByte(')')
}

// show writes `ok(...)` or `err(...)`.
func (r Result[T]) show(b *page) {
	if r.IsErr {
		b.WriteString("err(")
		showValue(b, reflect.ValueOf(r.Err))
	} else {
		b.WriteString("ok(")
		showValue(b, reflect.ValueOf(&r.Value).Elem())
	}
	b.WriteByte(')')
}

// show writes bytes as their hex digits, since they need not be text.
func (b Bytes) show(p *page) { p.WriteString("bytes(" + b.Hex() + ")") }

// A secret is never written, wherever it sits.
func (Secret[T]) show(b *page) { b.WriteString("[secret]") }

// ShowList, ShowOption, ShowResult and ShowDict write data as the language would, given how
// to write what they hold; records and unions have a function each, written from their types.
func ShowList[T any](each func(T) string) func(List[T]) string {
	return func(l List[T]) string {
		parts := make([]string, len(l.Items))
		for i, x := range l.Items {
			parts[i] = each(x)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
}

// ShowOption, ShowResult and ShowDict compose the compiler's per-type show functions.
func ShowOption[T any](each func(T) string) func(Option[T]) string {
	return func(o Option[T]) string {
		if !o.Some {
			return "none"
		}
		return "some(" + each(o.Value) + ")"
	}
}

// ShowResult writes a result with a given function for its success.
func ShowResult[T any](each func(T) string) func(Result[T]) string {
	return func(r Result[T]) string {
		if r.IsErr {
			return "err(" + showText(r.Err) + ")"
		}
		return "ok(" + each(r.Value) + ")"
	}
}

// ShowDict writes a dictionary with given functions for its keys and values.
func ShowDict[K, V any](key func(K) string, value func(V) string) func(Dict[K, V]) string {
	return func(d Dict[K, V]) string {
		parts := make([]string, 0, d.Size())
		d.Fold(Unit{}, func(u Unit, k K, v V) Unit { parts = append(parts, key(k)+": "+value(v)); return u })
		return "{" + strings.Join(parts, ", ") + "}"
	}
}

// Quote and TextOf write text and the plain values inside data being shown.
func Quote(s string) string { return strconv.Quote(s) }

// ShowFloat is a float's text inside data, without boxing the float first.
func ShowFloat(f float64) string { return numberText(f) }

// TextOf is a value's text inside a template.
func TextOf[T any](v T) string {
	switch x := any(v).(type) {
	case interface{ Show() string }:
		return x.Show()
	case Unit:
		return "unit"
	}
	return Text(v)
}
