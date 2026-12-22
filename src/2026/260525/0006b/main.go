package main

import "fmt"

func main() {
	var x int

	for i := 0; i < 10; i++ {
		fmt.Printf("値を入力してください(%d回目): ", i+1)
		fmt.Scanf("%d\n", &x)

		if x%2 == 0 {
			fmt.Printf("even\n")
		} else {
			fmt.Printf("odd\n")
		}
	}
}
