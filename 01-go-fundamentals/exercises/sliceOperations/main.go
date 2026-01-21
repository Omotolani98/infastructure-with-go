package main

import (
	"fmt"
	"slices"
)

func main() {
	arrayOfIntegers := []int{1, 2, 3, 4, 5}
	arrayOfIntegers = append(arrayOfIntegers, 6, 7)

	fmt.Println(arrayOfIntegers)
	fmt.Println(RemoveIndex(arrayOfIntegers, 6))
	avg(arrayOfIntegers)
	mini(arrayOfIntegers)
	maxi(arrayOfIntegers)
}

func RemoveIndex(s []int, index int) []int {
    return append(s[:index], s[index+1:]...)
}

func avg(i []int) {
	var sum = 0
	for _ , value := range i {
		sum += value
	}

	average := sum / len(i)

	fmt.Printf("Avg: %d\n", average)
} 

func mini(i []int) {
	slices.Sort(i)

	minimum := i[0]
	for _, value := range i {
		if value < minimum {
			minimum = value
		}
	}

	fmt.Printf("Minimum: %d\n", minimum)
}

func maxi(i []int) {
	slices.Sort(i)

	maximum := i[len(i) - 1]
	for _, value := range i {
		if value > maximum {
			maximum = value
		}
	}

	fmt.Printf("Maximum: %d\n", maximum)
}
