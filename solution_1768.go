package main

func mergeAlternatly(word1, word2 string) string {
	s := ""
	l1 := len(word1)
	l2 := len(word2)
	l := l1 + l2
	c1 := 0
	c2 := 0
	for {
		if c1 < l1 {
			s += string(word1[c1])
			c1++
		}
		if c2 < l2 {
			s += string(word2[c2])
			c2++
		}
		if (c1 + c2) == l {
			break
		}
	}
	return s
}
