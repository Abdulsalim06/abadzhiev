package main

import (
	"fmt"
)
func main4() {

	var x string

	i := 0
	for {
		fmt.Scanln(&x)

		if x == "да" || x == "нет" || x == "чёрный" || x == "белый" {
			fmt.Println("Поражение")
			break
		} 
		fmt.Println("Игра продолжается")
		i++
		}
	} 


