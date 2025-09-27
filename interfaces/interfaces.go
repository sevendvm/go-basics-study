package main

import (
	"fmt"
	"math"
)

type shape interface {
	area() float32
	perimeter() float32
}

type rectangle struct {
	a, b float32
}

type circle struct {
	radius float32
}

func (c circle) area() float32 {
	return float32(math.Sqrt(float64(c.radius))) * math.Pi
}

func (r rectangle) area() float32 {
	return r.a * r.b
}

func (c circle) perimeter() float32 {
	return c.radius * 2 * math.Pi
}

func (r rectangle) perimeter() float32 {
	return 2 * (r.a+r.b)
}

func measure(s shape) (area, perimeter float32) {

	return s.area(), s.perimeter()

}


func main() {

	rect := rectangle{a: 10, b: 12}
	area, perimeter := measure(rect)

	fmt.Printf("rect area = %f, rect perimeter = %f\n", area, perimeter)

	circ := circle{radius: 3}
	area, perimeter = measure(circ)

	fmt.Printf("circ area = %f, circ circumference = %f\n", area, perimeter)
}
