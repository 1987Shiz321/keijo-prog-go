package main

import "fmt"

func main() {
	var x [3]int

	fmt.Printf("値を3つ入力してください\n")
	for i := 0; i < 3; i++ {
		fmt.Printf("%d番目: ", i+1)
		fmt.Scanf("%d\n", &x[i])
	}

	fmt.Printf("入力された値は以下です\n")
	for i := 2; i >= 0; i-- {
		fmt.Printf("%d番目の値: %d\n", i+1, x[i])
	}
}
