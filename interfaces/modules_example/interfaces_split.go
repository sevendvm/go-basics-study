package main

import (
	"fmt"

	. "example.com/models"
)

func main() {

	rect := Rectangle{A: 10, B: 12}
	area, perimeter := Measure(rect)

	fmt.Printf("rect area = %f, rect perimeter = %f\n", area, perimeter)

	circ := Circle{Radius: 3}
	area, perimeter = Measure(circ)

	fmt.Printf("circ area = %f, circ circumference = %f\n", area, perimeter)

}
