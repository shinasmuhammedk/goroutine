package main

import (
	// "fmt"
	"goroutines/loop"
	// "goroutines/simple"
    "time"
)

func main() {
	// go simple.SimpleLaunch()
    // fmt.Println("Hello from main")
    
    loop.Run()
    time.Sleep(time.Millisecond)
}