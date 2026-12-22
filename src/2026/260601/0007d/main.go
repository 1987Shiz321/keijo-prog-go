package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	var seed uint64
	fmt.Printf("乱数の種を入力してください: ")
	fmt.Scanf("%d\n", &seed)

	// 再現性を持たせるため、シードを固定する.
	r := rand.New(rand.NewPCG(seed, 0))

	for i := 0; i < 100; i++ {
		n := r.IntN(10000) //0~9999の乱数を1つ生成する.

		if n%2 == 0 {
			fmt.Printf("even")
		} else {
			fmt.Printf("odd")
		}

		fmt.Printf("(nの値: %d)\n", n)
	}
}
