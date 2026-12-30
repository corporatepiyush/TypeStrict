// The same hostile documents through encoding/json and encoding/json/v2.
package main

import (
	v1 "encoding/json"
	"encoding/json/v2"
	"fmt"
)

// default: a plain int.
type Config struct {
	Host string `json:"host"`
	Port uint16 `json:"port"` // invariant: not 0
}

// pointer: the usual Go way to notice an absent field, checked by hand.
type Pointer struct {
	Host string  `json:"host"`
	Port *uint16 `json:"port"`
}

// hardened: a type that validates itself while being decoded.
type Port struct{ n int }

func (p *Port) UnmarshalJSON(b []byte) error {
	var n int
	if err := v1.Unmarshal(b, &n); err != nil {
		return err
	}
	if n < 1 || n > 65535 {
		return fmt.Errorf("bad port %d", n)
	}
	p.n = n
	return nil
}

type Hardened struct {
	Host string `json:"host"`
	Port Port   `json:"port"`
}

func main() {
	cases := []struct{ name, doc string }{
		{"missing field", `{"host":"a"}`},
		{"unknown field", `{"host":"a","port":1,"admin":true}`},
		{"duplicate key", `{"host":"a","port":1,"port":2}`},
		{"wrong case", `{"host":"a","PORT":7}`},
		{"null", `{"host":"a","port":null}`},
		{"breaks invariant", `{"host":"a","port":0}`},
		{"wrong type", `{"host":"a","port":"x"}`},
		{"valid", `{"host":"a","port":8080}`},
	}
	show := func(label string, c Config, err error) {
		if err != nil {
			fmt.Printf("  %-10s rejected\n", label)
		} else {
			fmt.Printf("  %-10s accepted port=%d\n", label, c.Port)
		}
	}
	for _, t := range cases {
		fmt.Println(t.name)
		var a, b, c Config
		err := v1.Unmarshal([]byte(t.doc), &a)
		show("json", a, err)
		err = json.Unmarshal([]byte(t.doc), &b)
		show("v2", b, err)
		err = json.Unmarshal([]byte(t.doc), &c, json.RejectUnknownMembers(true))
		show("v2+strict", c, err)
		var p Pointer
		if err := json.Unmarshal([]byte(t.doc), &p, json.RejectUnknownMembers(true)); err != nil || p.Port == nil || *p.Port == 0 {
			fmt.Println("  pointer    rejected")
		} else {
			fmt.Println("  pointer    accepted port=" + fmt.Sprint(*p.Port))
		}
		var h Hardened
		if err := json.Unmarshal([]byte(t.doc), &h, json.RejectUnknownMembers(true)); err != nil {
			fmt.Println("  hardened   rejected")
		} else {
			fmt.Println("  hardened   accepted port=" + fmt.Sprint(h.Port.n))
		}
	}
}
