package main

func canPlaceFlowers(flowerbed []int, n int) bool {
	if n == 0 {
		return true
	}
	c := 1

	for i := range len(flowerbed) {
		if flowerbed[i] == 0 {
			c++
			if c == 3 {
				n--
				if n == 0 {
					return true
				}
				c = 1
			}
		} else {
			c = 0
		}
	}
	if c == 2 {
		n--
		if n == 0 {
			return true
		}
	}

	return false
}
