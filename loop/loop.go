package loop

import (
	"fmt"
	"sync"
)

func Run() {
    var wg sync.WaitGroup
    wg.Add(1)
    
	go func() {
        defer wg.Done()
		for i := 1; i <= 5; i++ {
			fmt.Println("Hello")
		}
	}()
    
    wg.Wait()
    fmt.Println("Main fininshed")
}