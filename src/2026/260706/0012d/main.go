package main

import "fmt"

func main() {
	data := []int{5, 0, 2, 8, 1, 3, 6}

	print_array(data[:]) // ソート前
	sort_array(data[:])
	print_array(data[:]) // ソート後

}

func print_array(t []int) {
	fmt.Printf("配列の中身を表示します\n")
	for i := 0; i < len(t); i++ {
		fmt.Printf("%d\t", t[i])
	}
	fmt.Printf("\n")
}

func sort_array(t []int) {
	for i := 0; i < len(t)-1; i++ {
		for j := 0; j < len(t)-1; j++ {
			if t[j] > t[j+1] {
				// Goは多重代入を使用して入れかえ可能.
				t[j], t[j+1] = t[j+1], t[j]
			}
		}
	}
}
