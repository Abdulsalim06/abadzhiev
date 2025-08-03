package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
)

const queueSize = 5

func main5() {
    queue := make([]string, queueSize)
    for i := range queue {
        queue[i] = "-"
    }

    scanner := bufio.NewScanner(os.Stdin)

    for {

        if !scanner.Scan() {
            break
        }
        line := strings.TrimSpace(scanner.Text())

        if line == "" {
            continue
        }

        if line == "очередь" {
            for i := 0; i < queueSize; i++ {
                if queue[i] == "-" {
                    fmt.Printf("%d. -\n", i+1)
                } else {
                    fmt.Printf("%d. %s\n", i+1, queue[i])
                }
            }
            continue
        }

        if line == "количество" {
            occupied := 0
            for _, val := range queue {
                if val != "-" {
                    occupied++
                }
            }
            free := queueSize - occupied
            fmt.Printf("Осталось свободных мест: %d\n", free)
            fmt.Printf("Всего человек в очереди: %d\n", occupied)
            continue
        }

        if line == "конец" {
            for i := 0; i < queueSize; i++ {
                if queue[i] == "-" {
                    fmt.Printf("%d. -\n", i+1)
                } else {
                    fmt.Printf("%d. %s\n", i+1, queue[i])
                }
            }
            break
        }

        parts := strings.Fields(line)
        if len(parts) != 2 || !isAlpha(parts[0]) {
            fmt.Println("Запись на место номер некорректный ввод невозможна: некорректный ввод")
            continue
        }

        name := parts[0]
        numStr := parts[1]

        pos, err := strconv.Atoi(numStr)
        if err != nil {
            fmt.Println("Запись на место номер некорректный ввод невозможна: некорректный ввод")
            continue
        }

        if pos < 1 || pos > queueSize {
            fmt.Printf("Запись на место номер %d невозможна: некорректный ввод\n", pos)
            continue
        }

        idx := pos - 1

        if isQueueFull(queue) {
            fmt.Printf("Запись на место номер %d невозможна: очередь переполнена\n", pos)
            continue
        }

        if queue[idx] != "-" {
            fmt.Printf("Запись на место номер %d невозможна: место уже занято\n", pos)
            continue
        }

        queue[idx] = name
    }
}

func isAlpha(s string) bool {
    for _, r := range s {
        if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
            (r >= 'а' && r <= 'я') || (r >= 'А' && r <= 'Я') {
            continue
        }
        return false
    }
    return true
}

func isQueueFull(queue []string) bool {
    for _, val := range queue {
        if val == "-" {
            return false
        }
    }
    return true
}