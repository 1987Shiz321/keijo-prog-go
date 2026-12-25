package main

import "fmt"

func main() {
	var number int
	fmt.Printf("正の整数値を入力してください: ")
	fmt.Scanf("%d\n", &number)
	fmt.Printf("%d\n", factorial(number))
}

func factorial(n int) int {
	result := 1
	for i := 1; i <= n; i++ {
		result *= i
	}
	return result
}
