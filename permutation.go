package main

import "fmt"

func permute(arr []int, l int, r int) {
    if l == r {
        fmt.Println(arr)
    } else {
        for i := l; i <= r; i++ {
            arr[l], arr[i] = arr[i], arr[l]
            permute(arr, l+1, r)
            arr[l], arr[i] = arr[i], arr[l]
        }
    }
}

func main() {
    arr := []int{1, 2, 3}
    permute(arr, 0, len(arr)-1)
}
