// Import-free, so linters built before Go 1.27 can still analyse it.
package main

// sumtype:decl
//
//sumtype:decl
type Shape interface{ shape() }

type Circle struct{}
type Square struct{}

func (Circle) shape() {}
func (Square) shape() {}

type Color int

const (
	Red Color = iota
	Green
)

type Config struct {
	Host string
	Port int
}

type failure struct{}

func (failure) Error() string { return "disk full" }

func save() error { return failure{} }

type User struct{ Name string }

func find() *User { return nil }

func narrow(n int) int8 { return int8(n) }

func add(a, b int32) int32 { return a + b }

func main() {
	var s Shape = Square{}
	switch s.(type) { // missing Square
	case Circle:
		println("circle")
	}

	c := Green
	switch c { // missing Green
	case Red:
		println("red")
	}

	save()     // ignored error
	_ = save() // ignored error, explicitly

	var x any = "a"
	println(x.(int)) // unchecked assertion

	cfg := Config{Host: "h"} // Port left at zero
	println(cfg.Host, cfg.Port)

	println(find().Name) // nil dereference through a call

	var u *User
	println(u.Name) // obvious nil dereference

	xs := []int{1}
	i := len(xs)
	println(xs[i]) // out of range

	println(narrow(1000))        // lossy conversion
	println(add(1<<31-1, 1))     // overflow
	d := 0
	println(1 / (d * 1)) // divide by zero
}
