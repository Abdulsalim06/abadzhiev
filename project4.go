package main

import (
	"fmt"
)

func main3() {

	var x string
	var y int

	fmt.Scan(&x, &y)

	if x == "+" && y > 20 {
		fmt.Println("Стоит надеть майку и шорты")
	} else if x == "+" && y >= 10 {
		fmt.Println("Стоит надеть штаны и кофту")
	} else if x == "-" && y <= 5 || x == "+" && y > 0 || y == 0 {
		fmt.Println("Стоит надеть куртку")
	} else {
		fmt.Println("Стоит надеть зимнюю куртку")
	}
}
