package main

import (
    "fmt"
    "time"
)

func worker(stop chan bool) {
    for {
        select {
        case <-stop:
            fmt.Println("Goroutine stopped")
            return
        default:
            fmt.Println("Working...")
            time.Sleep(500 * time.Millisecond)
        }
    }
}

func main() {
    stop := make(chan bool)
    go worker(stop)
    time.Sleep(2 * time.Second)
    stop <- true
    time.Sleep(1 * time.Second)
}
