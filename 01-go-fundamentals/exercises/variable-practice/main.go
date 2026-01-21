package main

import (
	"fmt"
	"log"
	"strconv"
)

var name = "tolani baby"
var age = 89
var networth = "10_000_000_000_000.00"
const (
	RICH = "RICH"
	WEALTH = "WEALTH"
)

func main() {
	convertedNetWorth, err := strconv.ParseFloat(networth, 64)
	if err != nil {
		log.Printf("err: %v", err)
	}
	fmt.Printf("Name: %s\nAge: %d\nNetWorth: %.2f\nadjective: %s\n", name, age, convertedNetWorth, WEALTH)
}
