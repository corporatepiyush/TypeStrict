// `-rows`: what the checker reports for the elements of an exported array called rows.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func rowType(p *program) {
	array := p.typeAt(strings.Index(p.source, "rows"))
	var args []tsType
	check(json.Unmarshal(p.call("getTypeArguments", p.args(map[string]any{"type": array.ID})), &args))
	var props []struct {
		Name      string
		Reference any
	}
	check(json.Unmarshal(p.call("getPropertiesOfType", p.args(map[string]any{"type": args[0].ID})), &props))
	for _, f := range props {
		var t tsType
		check(json.Unmarshal(p.call("getTypeOfSymbol", p.args(map[string]any{"symbol": f.Reference})), &t))
		fmt.Printf("row field %s: %s\n", f.Name, p.typeString(t.ID))
	}
}
