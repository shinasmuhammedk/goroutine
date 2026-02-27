// 🎯 Concept: Understanding basic goroutine execution
// 🧪 Task
// Launch 3 goroutines.
// Each goroutine prints: "Hello from goroutine X"
// Use WaitGroup to make sure main waits for all 3 goroutines.

package simplegoroutine

import (
	"fmt"
	"sync"
)

func Run(){
    var wg sync.WaitGroup
    
    for i := 0; i < 3; i++ {
        wg.Add(1)
        go func(id int){
            defer wg.Done()
            fmt.Println("Hello from goroutine",id)
        }(i)
    }
    wg.Wait()
}