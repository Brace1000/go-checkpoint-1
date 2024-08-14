package main

import "fmt"

func Atoi(s string) int {
    result := 0
    sign := 1
    seenSign := false

    for _, char := range s {
        if char == '+' || char == '-' {
            if seenSign {
                return 0 // Multiple signs encountered
            }
            seenSign = true
            if char == '-' {
                sign = -1
            }
            continue
        }
        if char < '0' || char > '9' {
            return 0
        }
        result = result*10 + int(char-'0')
    }
    return result * sign
}

func main() {
    fmt.Println(Atoi("12345"))        // Should print 12345
    fmt.Println(Atoi("0000000012345")) // Should print 12345
    fmt.Println(Atoi("012 345"))      // Should print 0
    fmt.Println(Atoi("Hello World!")) // Should print 0
    fmt.Println(Atoi("+1234"))        // Should print 1234
    fmt.Println(Atoi("-1234"))        // Should print -1234
    fmt.Println(Atoi("++1234"))       // Should print 0
    fmt.Println(Atoi("--1234"))       // Should print 0
}
