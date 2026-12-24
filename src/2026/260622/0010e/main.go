package main

import (
	"fmt"
	"math/rand/v2"
)

func dice() int {
	return rand.Int() % 6
}

func main() {
	var count [6]int

	repCount := 10000

	for i := 0; i < repCount; i++ {
		result := dice()
		count[result]++
		fmt.Printf("%d回目:\t%d\n", i+1, result)
	}

	for i := 0; i < len(count); i++ {
		fmt.Printf("%dが出た回数:\t%d\n", i, count[i])
	}
}
