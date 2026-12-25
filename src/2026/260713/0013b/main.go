package main

import "fmt"

func main() {
	const idxNumber = 5
	var array [idxNumber]int

	for i := 0; i < idxNumber; i++ {
		fmt.Printf("%d番目の値を入力してください: ", i+1)
		fmt.Scanf("%d\n", &array[i])
	}

	fmt.Printf("最大値は%dです(max_array)\n", max_array(array[:]))
	fmt.Printf("最大値は%dです(max_array_go)\n", max_array_go(array[:]))
}

func max_array(t []int) int {
	max := t[0]
	for i := 0; i < len(t); i++ {
		if t[i] > max {
			max = t[i]
		}
	}
	return max
}

func max_array_go(t []int) int {
	max := t[0]
	for _, v := range t[1:] {
		if v > max {
			max = v
		}
	}
	return max
}
