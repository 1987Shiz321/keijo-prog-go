package main

import "fmt"

func main() {
	var x [4]int
	x[0] = 2025

	fmt.Scanf("%d", &x[1])
	fmt.Printf("%p %p %p\n", &x, &x[0], &x[1])
	fmt.Printf("%d %d\n", x[0], *&x[0])
}
