package main

import (
	"fmt"
	"math/rand/v2"
)

func dice() int {
	return rand.Int() % 6
}

func main() {
	fmt.Printf("%d\n", dice())
	fmt.Printf("%d\n", dice())
	fmt.Printf("%d\n", dice())
	fmt.Printf("%d\n", dice())
	fmt.Printf("%d\n", dice())
}
