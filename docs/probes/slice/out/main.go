// Code generated from sample/main.ts. DO NOT EDIT.
package main

import "fmt"

func is[T any](v any) bool { _, ok := v.(T); return ok }

type Shape interface{ isShape() }

type Shape_circle struct {
	r float64
}

func (Shape_circle) isShape() {}

type Shape_square struct {
	side float64
}

func (Shape_square) isShape() {}

func area(s Shape) float64 {
	if is[Shape_circle](s) {
		return float64(3) * s.(Shape_circle).r * s.(Shape_circle).r
	}
	return s.(Shape_square).side * s.(Shape_square).side
}

func main() {
	fmt.Println(area(Shape_circle{r: float64(2)}), area(Shape_square{side: float64(3.5)}))
}
