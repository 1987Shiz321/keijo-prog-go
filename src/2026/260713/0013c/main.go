package main

import "fmt"

func main() {
	var x, y int
	fmt.Printf("1つ目の値を入力してください: ")
	fmt.Scanf("%d\n", &x)
	fmt.Printf("2つ目の値を入力してください: ")
	fmt.Scanf("%d\n", &y)

	if x < y {
		x, y = y, x
	}

	fmt.Printf("2つの数の最大公約数は%dです\n", euclidean_algorithm(x, y))

}

func euclidean_algorithm(a, b int) int {
	for b > 0 {
		tmp := a % b
		// fmt.Println(a, b, tmp)
		a, b = b, tmp
	}
	return a
}
