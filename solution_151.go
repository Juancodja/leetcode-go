package main

func reverseWords(s string) string {
	b := []byte{}
	length := len(s)
	isWord := false
	wordEnd := length - 1
	wordStart := length - 1
	for i := length - 1; i >= 0; i-- {
		if isWord == false && s[i] != ' ' {
			isWord = true
			wordEnd = i
		}
		if isWord == true && s[i] == ' ' {
			isWord = false
			wordStart = i + 1
			if len(b) > 0 {
				b = append(b, ' ')
			}
			b = append(b, s[wordStart:wordEnd+1]...)
		}
	}
	if isWord == true {
		isWord = false
		wordStart = 0
		if len(b) > 0 {
			b = append(b, ' ')
		}
		b = append(b, s[wordStart:wordEnd+1]...)
	}
	return string(b)

}
