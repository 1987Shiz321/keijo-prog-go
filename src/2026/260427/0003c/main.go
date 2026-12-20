package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Printf("%f\n", math.Sin(4))
	fmt.Printf("%f\n", math.Log(11))
	fmt.Printf("%f\n", math.Pow(2, math.Log(10)))
	fmt.Printf("%f\n", math.Sqrt(5))
	fmt.Printf("%f\n", (math.Sin(4)+math.Pow(2, math.Log(10)))/math.Sqrt(5))
}
