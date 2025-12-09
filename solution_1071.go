package main

func gcdOfStrings(str1 string, str2 string) string {
	var l int
	if len(str1) > len(str2) {
		l = len(str1)
	} else {
		l = len(str2)
	}

	for {
		if l == 0 {
			return ""
		}
		if len(str1)%l != 0 || len(str2)%l != 0 {
			l--
			continue
		}
		candidate := str1[:l]
		if check(str1, candidate) == false {
			l--
			continue
		}
		if check(str2, candidate) == false {
			l--
			continue
		}
		return candidate
	}
}

func check(str, div string) bool {
	l := len(div)
	for i := 0; i <= len(str)-l; i += l {
		if div != str[i:i+l] {
			return false
		}
	}
	return true
}
