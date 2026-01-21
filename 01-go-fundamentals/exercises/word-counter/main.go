package main

import (
	"fmt"
	"sort"
	"strings"
)

const texts = "Ghost in the machine machine hums hums hums at night ghost listens listens"

func main() {
	var wordMapWithCount = make(map[string]int)

	splitWords := strings.Split(texts, " ")
	sort.Strings(splitWords)
	for _, val := range splitWords {
		wordMapWithCount[val] = 0
	}

	for _, val := range splitWords {
		for k, v := range wordMapWithCount {
			if val == k {
				wordMapWithCount[k] = v + 1
			}
		}
	}

	for k, v := range wordMapWithCount {
		fmt.Printf("%s: %d\n", k, v)
	}
}


