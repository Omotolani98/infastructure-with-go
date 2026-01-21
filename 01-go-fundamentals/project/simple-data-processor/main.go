package main

import (
	"fmt"
	"slices"
)

func main() {
	s := []int{3, 7, 9, 12, 15, 1}
	sum(s)
	avg(s)
	mini(s)
	maxi(s)
	median(s)
}

func sum(i []int) {
	var sum = 0
	for _ , value := range i {
		sum += value
	}

	fmt.Printf("Sum: %d\n", sum)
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

func median(i []int) {
	slices.Sort(i)
	var medi int
	length := len(i)

	if  length % 2 == 0 {
		// we need to find two numbers in the middle
		mid1 := i[length/2 - 1]
		mid2 := i[length/2]
		middleIndex :=  float64(mid1 + mid2)/ 2
		medi = int(middleIndex)
	} else {
		middleIndex := float64(len(i) + 1) / 2
		medi = i[int(middleIndex) - 1]
	}

	fmt.Printf("Median: %d\n", medi)
}
