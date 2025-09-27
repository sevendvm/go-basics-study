package models

type Shape interface {
	area() float32
	perimeter() float32
}


func Measure(s Shape) (area, perimeter float32) {

	return s.area(), s.perimeter()

}
