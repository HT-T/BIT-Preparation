package main

import (
	"fmt"
)

func main() {
	a := make([]int, 3, 5)

	a[0] = 10
	a[1] = 20
	a[2] = 30

	b := a

	b = append(b, 40)
	b[0] = 99

	fmt.Println(a)
	fmt.Println(b)

	fmt.Println(len(a), cap(a))
	fmt.Println(len(b), cap(b))

	fmt.Println(a[:4])
}
