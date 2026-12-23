package main

import (
	"fmt"
	"math"
)

func main() {
	var x [100]int

	for i := 10; i <= 30; i = i + 10 {
		fmt.Printf("x[%d]に入力する値を入れてください: ", i)
		fmt.Scanf("%d\n", &x[i])
	}

	result := math.Pow(float64(x[10]), float64(2)/3) + float64(x[20])/float64(x[30])

	fmt.Printf("%f\n", result)
	//アドレス確認用.
	fmt.Printf("%p %p %p\n", &x[10], &x[20], &x[30])

}
