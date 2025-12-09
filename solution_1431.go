package main

func kidsWithCandies(candies []int, extraCandies int) []bool {
	s := make([]bool, len(candies))
	m := 0
	for i := range candies {
		if candies[i] > m {
			m = candies[i]
		}
	}
	for i := range candies {
		s[i] = candies[i]+extraCandies >= m
	}

	return s
}
