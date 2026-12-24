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
		fmt.Printf("%d回目:\t%d\n", i+1, result)

		switch result {
		case 0:
			count[0]++
		case 1:
			count[1]++
		case 2:
			count[2]++
		case 3:
			count[3]++
		case 4:
			count[4]++
		case 5:
			count[5]++
		}
	}

	for i := 0; i < len(count); i++ {
		fmt.Printf("%dが出た回数:\t%d\n", i, count[i])
	}
}
