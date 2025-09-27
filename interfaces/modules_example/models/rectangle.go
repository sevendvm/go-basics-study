package models

type Rectangle struct {
	A, B float32
}

func (r Rectangle) area() float32 {
	return r.A * r.B
}

func (r Rectangle) perimeter() float32 {
	return 2 * (r.A+r.B)
}
