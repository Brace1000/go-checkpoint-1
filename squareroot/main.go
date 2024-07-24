package main

import "fmt"

func SquareRoot(number int) int {
    if number < 0 {
        return -1 // Square root of negative numbers is undefined
    }
    
    if number == 0 || number == 1 {
        return number // Square root of 0 is 0, and square root of 1 is 1
    }
    
    // Initial guess for the square root
    sqrt := number / 2
    
    // Iterate until we converge to the integer square root
    for sqrt*sqrt > number {
        sqrt = (sqrt + number/sqrt) / 2
    }
    
    return sqrt
}

func main() {
    fmt.Println(SquareRoot(9))   // Output: 3
    fmt.Println(SquareRoot(16))  // Output: 4
    fmt.Println(SquareRoot(25))  // Output: 5
    fmt.Println(SquareRoot(26))  // Output: 5
    fmt.Println(SquareRoot(0))   // Output: 0
    fmt.Println(SquareRoot(-1))  // Output: -1
    fmt.Println(SquareRoot(1))   // Output: 1
}
