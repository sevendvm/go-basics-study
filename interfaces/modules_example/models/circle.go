package models

import "math"

type Circle struct {
	Radius float32
}

func (c Circle) area() float32 {
	return float32(math.Sqrt(float64(c.Radius))) * math.Pi
}

func (c Circle) perimeter() float32 {
	return c.Radius * 2 * math.Pi
}
