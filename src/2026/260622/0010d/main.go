package main

import (
	"fmt"
	"math/rand/v2"
)

func dice() int {
	return rand.Int() % 6
}

func main() {
	for i := 0; i < 10000; i++ {
		fmt.Printf("%d回目:\t%d\n", i+1, dice())
	}
}
