package main

import "fmt"

func main() {
	var x, y float64
	var z int

	// 入力
	fmt.Println("x y zの順番で数値を入力してください。xとyは実数、zは整数となるように入力してください。")
	fmt.Scanf("%f %f %d", &x, &y, &z)

	fmt.Printf("zの10倍の値: %d\n", z*10)
	fmt.Printf("xとyの和: %f\n", x+y)
	fmt.Printf("zを7で割った余り: %d\n", z%7)
	fmt.Printf("x < yの計算結果: %t\n", x < y)
}
