package main

import (
	"fmt"
	"math"
)

func main() {
	for i := 0.0; i <= 6.29; i += 0.01 {
		fmt.Printf("sin(%f)=%f\n", i, math.Sin(i))
	}
}
