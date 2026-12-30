// Which conversions between sizes of integer lose nothing.
package main

import (
	"slices"
	"strings"
)

// conversion gives the run-time method and the size a conversion's name asks for.
func conversion(name string) (string, string) {
	size := map[string]string{"toByte": "U8", "toU16": "U16", "toU32": "U32", "toU64": "U64",
		"toI8": "I8", "toI16": "I16", "toI32": "I32", "toInt": "Int", "widen": "Int"}[name]
	return "To" + map[bool]string{true: "Byte", false: size}[size == "U8"], size
}

// fits reports that every value of one size is a value of the other: the same list the
// library's types give the checker.
func fits(from, to string) bool {
	if from == "" {
		from = "Int"
	}
	holds := map[string]string{"I8": "I8", "I16": "I8 I16 U8", "I32": "I8 I16 I32 U8 U16", "Int": "I8 I16 I32 Int U8 U16 U32",
		"U8": "U8", "U16": "U8 U16", "U32": "U8 U16 U32", "U64": "U8 U16 U32 U64"}
	return slices.Contains(strings.Fields(holds[to]), from)
}
