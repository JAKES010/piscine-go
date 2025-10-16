package main

import "fmt"

func IterativeFactorial(nb int) int {
    if nb < 0 {
        return 0
    }
    if nb == 0 {
        return 1
    }
    
    result := 1
    for i := 1; i <= nb; i++ {
        if result > (1<<63-1)/i {
            return 0
        }
        result *= i
    }
    return result
}

func main() {
    arg := 4
    fmt.Println(IterativeFactorial(arg))
    
    // Test some other values
    fmt.Println("5! =", IterativeFactorial(5))
    fmt.Println("0! =", IterativeFactorial(0))
    fmt.Println("-1! =", IterativeFactorial(-1))
    fmt.Println("20! (overflow) =", IterativeFactorial(20))
}
