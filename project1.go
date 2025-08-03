package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	var datetime string

	fmt.Scanln(&datetime)

	parts := strings.Split(datetime, "/")
	if len(parts) < 2 {
		fmt.Println("Неверный формат даты")
		return
	}

	timePart := parts[1] 

	timeFields := strings.Split(timePart, ":")
	if len(timeFields) < 2 {
		fmt.Println("Неверный формат времени")
		return
	}

	hoursStr := timeFields[0]
	minutesStr := timeFields[1]

	hours, err := strconv.Atoi(hoursStr)
	if err != nil {
		fmt.Println("Ошибка при обработке часов")
		return
	}

	minutes, err := strconv.Atoi(minutesStr)
	if err != nil {
		fmt.Println("Ошибка при обработке минут")
		return
	}

	fmt.Printf("Текущее время %d часов, %d минут. Ты точно не забыл про важные дела на сегодня?\n", hours, minutes)
}
