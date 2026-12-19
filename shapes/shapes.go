package shapes

import (
	"fmt"
	"math"
)

// S1 Interface
type Shape interface {
	Area() float64
	Perimeter() float64
}

// S2 Rectangle
type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Height * r.Width
}
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Height + r.Width)
}

// S2:Circle
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// S2:Square
type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}
func (s Square) Perimeter() float64 {
	return s.Side * 4
}

// S2:Triangle
type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (t Triangle) Area() float64 {
	s := (t.SideA + t.SideB + t.SideC) / 2
	return math.Sqrt(s * (s - t.SideA) * (s - t.SideB) * (s - t.SideC))
}
func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

// S3 Storage
func RunDemo() {
	shapeList := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	fmt.Println("/nShapes")
	for _, s := range shapeList {
		fmt.Printf("%-10T | area: %6.2f | perimeter: %6.2f\n", s, s.Area(), s.Perimeter())
	}
}
