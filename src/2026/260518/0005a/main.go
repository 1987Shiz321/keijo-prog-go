package main

import (
	"fmt"
	"math"
)

func main() {
	var x float64

	fmt.Printf("xの値を入力してください(型: float64)\n入力: ")
	fmt.Scanf("%f", &x)

	fmt.Printf("sin(%f)=%f", x, math.Sin(x))
}
