package main

import "strings"

func NumbersToLetters(input string) string {
	str := []string{
		"0",
		"1",
		"2",
		"3",
		"4",
		"5",
		"6",
		"7",
		"8",
		"9",
		"+",
		"-",
		"*",
		"/",
	}

	num := []string{
		"ноль",
		"один",
		"два",
		"три",
		"четыре",
		"пять",
		"шесть",
		"семь",
		"восемь",
		"девять",
		"плюс",
		"минус",
		"умножить на",
		"разделить на",
	}

	result := input
	for i, symbol := range str {
		if i < len(num) {
			result = strings.ReplaceAll(result, symbol, num[i])
		}
	}
	return result
}