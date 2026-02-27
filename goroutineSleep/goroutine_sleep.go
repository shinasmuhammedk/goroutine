// 🧪 Task
// Launch 3 goroutines.
// Each goroutine should:
// Print "Goroutine X started"
// Sleep for X seconds (time.Sleep)
// Print "Goroutine X finished"
// Use WaitGroup to wait for all goroutine

package goroutinesleep

import (
	"fmt"
	"sync"
	"time"
)

func Run(){
    var wg sync.WaitGroup
    
    for i := 0; i < 3; i++ {
        wg.Add(1)
        go func(id int){
            defer wg.Done()
            
            fmt.Println("Goroutine ",id," started")
            time.Sleep(time.Second)
            fmt.Println("Goroutine ",id," finished")
        }(i)
    }
    wg.Wait()
}