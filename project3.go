package main

import (
	"fmt"
)

func main2() {
	var x int

	fmt.Scanln(&x)

	if x == 0 {
		fmt.Print("Число 0")
	} else if x > -10 && x < 10 {
		fmt.Print("Число однозначное")
	} else if x%2 == 0 {
		fmt.Print("Число чётное")
	} else if x > 0 {
		fmt.Print("Число положительное")
	} else {
		fmt.Print("Число красивое")
	}
}
