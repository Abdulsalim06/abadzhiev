package main

import (
	"unicode"
)

func CheckOnlyASCII(s string) bool {
	if len(s) == 0 {
		return true
	}

	for _, char := range s {
		if char > unicode.MaxASCII {
			return false
		}
	}
	return true
}
