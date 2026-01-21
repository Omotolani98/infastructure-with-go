package main

import "fmt"

func main() {
	fizzbuzz()
}

func fizzbuzz() {
	for i := 1; i <= 100; i++ {
		isMultipleOfThree := i % 3 == 0
		isMultipleOfFive := i % 5 == 0
		if isMultipleOfThree {
			println("Fizz")
		} else if isMultipleOfFive {
			println("Buzz")
		} else if isMultipleOfFive && isMultipleOfThree {
			println("FizzBuzz")
		} else {
			fmt.Println(i)
		}
	}
}

