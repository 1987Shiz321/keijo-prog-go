package main

import (
	"fmt"
	"math"
	"math/rand/v2"
)

func main() {
	var n int
	fmt.Printf("シミュレーション回数を入力してください: ")
	fmt.Scanf("%d\n", &n)

	fmt.Printf("%d回: 円周率は%fです\n", n, calc_pi(n))
}

// 0から1までの実数を返す
func real_rand() float64 {
	return float64(rand.Int()) / math.MaxInt
}

// 円周率をモンテカルロ法で求める
func calc_pi(number int) float64 {
	count := 0
	for i := 0; i < number; i++ {
		if math.Pow(real_rand(), 2)+math.Pow(real_rand(), 2) <= 1 {
			count++
		}
	}

	return 4 * float64(count) / float64(number)
}
