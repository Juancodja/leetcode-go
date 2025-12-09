package main

func reverseVowels(s string) string {
	w := []byte(s)
	left, right := 0, len(w)-1
	for left < right {
		for left < right && !isVowel(w[left]) {
			left++
		}
		for left < right && !isVowel(w[right]) {
			right--
		}

		w[left], w[right] = w[right], w[left]

		left++
		right--
	}
	return string(w)
}

func isVowel(char byte) bool {
	switch char {
	case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
		return true
	default:
		return false
	}
}
