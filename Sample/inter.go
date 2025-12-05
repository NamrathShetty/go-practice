package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Measurable interface {
	Perimeter() float64
}

type Geometry interface {
	Shape
	Measurable
}

type Rectangle struct {
	height float64
	width  float64
}

type Circle struct {
	radius float64
}

func (s Rectangle) Area() float64 {
	return s.height * s.width
}

func (s Rectangle) Perimeter() float64 {
	return 2 * (s.width + s.height)
}

func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

func calculateArea(s Shape) float64 {
	return s.Area()
}

func describeShape(g Geometry) {
	fmt.Println("Area: ", g.Area())
	fmt.Println("Perimeter: ", g.Perimeter())
}

func describeValue(t interface{}) {
	fmt.Println("Type: %T, Value: %v\n", t, t)
}

func main() {
	rect := Rectangle{height: 5, width: 2}

	fmt.Println("Area: \n", calculateArea(rect))
	mysterBox := interface{}(10)
	describeValue(mysterBox)
	describeShape(rect)

	myBox := interface{}("String")
	describeValue(myBox)

	retrievedInt, ok := mysterBox.(int)
	if ok {
		fmt.Println("Retrieved int:", retrievedInt)
	} else {
		fmt.Println("Value os not an integer")
	}
}

type CalculationError struct {
	msg string
}

func (ce CalculationError) Error() string {
	return ce.msg
}

func performCalc(val float64) (float64, error) {
	if val < 0 {
		return 0, CalculationError{msg: "Invalid input"}
	} else {
		return math.Sqrt(val), nil
	}
}
