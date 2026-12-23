package main

import "fmt"

func main() {
	var i uint64
	i = 101

	fmt.Printf("%d -- %p -- %d\n", i, &i, *&i)
}
