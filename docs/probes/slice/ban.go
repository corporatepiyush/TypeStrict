// The first subset rule: constructs that switch type checking off are compile errors.
package main

var banned = map[int]string{
	132: "`any`",
	217: "`<T>value` assertion",
	235: "`as` assertion",
	236: "`!` assertion",
}

func violations(n *node) (found []string) {
	if name, ok := banned[n.kind]; ok {
		found = append(found, name)
	}
	for _, k := range n.kids {
		found = append(found, violations(k)...)
	}
	return found
}
