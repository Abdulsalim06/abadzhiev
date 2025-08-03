package main 

import (
    "fmt"
)

func BuyFries(raz string)   {

    if raz == "S" {
        fmt.Println("Картошка фри будет стоить 49 рублей")
    } else if raz == "M" {
        fmt.Println("Картошка фри будет стоить 89 рублей")
    } else if raz == "L" {
        fmt.Println("Картошка фри будет стоить 99 рублей")
    } else {
        fmt.Println("Некорректный размер")
    }
    }

func BuyCola(razmer string)   {
    if razmer == "S" {
        fmt.Println("Кола будет стоить 99 рублей")
    } else if razmer == "M" {
            fmt.Println("Кола будет стоить 119 рублей")
    } else if razmer == "L" {
        fmt.Println("Кола будет стоить 139 рублей")
    } else {
        fmt.Println("Некорректный размер")
}
}

func printPrice(x int, y string) {
    fmt.Printf("%s будет стоить %d рублей\n", y, x)
}