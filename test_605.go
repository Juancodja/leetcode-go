package main

import "fmt"

func Test605() {
	println("SOLUCION 605:")

	flowerbed := []int{1, 0, 0, 0, 1}
	n := 1
	s := canPlaceFlowers(flowerbed, n)

	fmt.Printf("%v \n", s)
}
