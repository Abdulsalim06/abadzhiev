package main

import (
	"fmt"
	"time"
)

func main1() {
	var day, month, year int
	var firstName, lastName, middleName string
	var sum1, sum2, sum3 float64

	fmt.Scanf("%d.%d.%d\n", &day, &month, &year)

	fmt.Scanln(&firstName)

	fmt.Scanln(&lastName)

	fmt.Scanln(&middleName)

	fmt.Scanln(&sum1)

	fmt.Scanln(&sum2)

	fmt.Scanln(&sum3)

	date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)

	contractDate := date.AddDate(0, 0, 15)

	total := sum1 + sum2 + sum3

	rubles := int64(total)
	kopecks := int64((total-float64(rubles))*100 + 0.5) // Округление

	if kopecks >= 100 {
		rubles += 1
		kopecks = 0
	}

	contractDateStr := contractDate.Format("02.01.2006")

	fmt.Printf(`Уважаемый, %s %s %s, доводим до вашего сведения, что бухгалтерия сформировала документы по факту выполненной вами работы.
Дата подписания договора: %s. Просим вас подойти в офис в любое удобное для вас время в этот день.
Общая сумма выплат составит %d руб. %d коп.

С уважением,
Гл. бух. Иванов А.Е.`,
		lastName, firstName, middleName, contractDateStr, rubles, kopecks)
}
