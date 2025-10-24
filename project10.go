package main

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

func currentDayOfTheWeek() string {
	a := time.Now()
	daysRu := []string{
		"Понедельник",
		"Вторник",
		"Среда",
		"Четверг",
		"Пятница",
		"Суббота",
		"Воскресенье",
	}
	return daysRu[int(a.Weekday())]
}

func dayOrNight() string {
	a := time.Now()
	if a.Hour() >= 10 && a.Hour() <= 22 {
		return "День"
	} else {
		return "Ночь"
	}
}

func nextFriday() int {
	a := time.Now()
	if a.Weekday() == time.Friday {
		return 0
	} else {
		return int(time.Friday - a.Weekday()-1)
	}
}

func CheckCurrentDayOfTheWeek(answer string) bool {
	a := time.Now()
	daysRu := []string{
		"Понедельник",
		"Вторник",
		"Среда",
		"Четверг",
		"Пятница",
		"Суббота",
		"Воскресенье",
	}
	if strings.ToLower(answer) == strings.ToLower(daysRu[int(a.Weekday())]) {
		return true
	}
	return false
}

func CheckNowDayOrNight(answer string) (bool, error) {
	if utf8.RuneCountInString(answer) == 4 {
		if strings.ToLower(answer) == strings.ToLower(dayOrNight()) {
			return true, nil
		}
		return false, nil
	}
	return false, errors.New("исправь свой ответ, а лучше ложись поспать")
}
