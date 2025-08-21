package main

import "fmt"

func main() {
    var x interface{} = "hello"
    switch v := x.(type) {
    case int:
        fmt.Println("x is int:", v)
    case string:
        fmt.Println("x is string:", v)
    default:
        fmt.Println("Unknown type")
    }
}
