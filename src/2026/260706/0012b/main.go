package main

import "fmt"

func sample(y *int) {
	*y = *y + 10
}

func main() {
	x := 10
	sample(&x)
	fmt.Printf("%d\n", x)
}
