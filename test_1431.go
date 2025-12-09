package main

import "fmt"

func Test1431() {
	println("SOLUCION 1431:")

	candies := []int{2, 3, 5, 1, 3}
	s := kidsWithCandies(candies, 3)

	fmt.Printf("%v \n", s)
}
