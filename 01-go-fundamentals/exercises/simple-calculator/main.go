package main

import "fmt"

const (
	ADD = "+"
	SUB = "-"
	MUL = "*"
	DIV = "/"
)
func main() {
	add, _ := calculator("+", 4, 7)
	sub, _ := calculator("-", 4, 7)
	mul, _ := calculator("*", 4, 7)
	div, _ := calculator("/", 4, 2)
	fmt.Printf("Add: %d\n", add)
	fmt.Printf("Sub: %d\n", sub)
	fmt.Printf("Mul: %d\n", mul)
	fmt.Printf("Div: %d\n", div)
}

func calculator(operator string, x, y int) (int, error) {
	switch operator {
	case ADD:
		return add(x, y), nil
	case SUB:
		return sub(x, y), nil
	case MUL:
		return multiply(x, y), nil
	case DIV:
		fX := float64(x)
		fY := float64(y)

		fDiv, err := divide(fX, fY)
		return int(*fDiv), err

	default:
		return 0, fmt.Errorf("invalid operator")
	}
}

func add(x, y int) int  {
	return x + y
}

func sub(x, y int) int {
	return x - y
}

func multiply(x, y int) int {
	return x * y
}

func divide(x, y float64) (*float64, error) {
	if y < 0 {
		return nil, fmt.Errorf("err: cannot divide by 0")
	}

	res := x / y
	return &res, nil
}
