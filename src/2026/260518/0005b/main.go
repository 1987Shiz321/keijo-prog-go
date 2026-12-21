package main

import (
	"fmt"
	"math"
)

func main() {
	var x, y float64
	var z int

	// 入力
	fmt.Println("x y zの順番で数値を入力してください。xとyは実数、zは整数となるように入力してください。")
	fmt.Scanf("%f %f %d", &x, &y, &z)

	result := float64(1)/2*math.Pow(x, 2) + math.Log10(y)/math.Sqrt(float64(z))

	fmt.Printf("%f\n", result)

}
