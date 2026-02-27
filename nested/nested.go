package nested

import (
	"fmt"
	"sync"
)

func Run() {
	var wg sync.WaitGroup
    
    for i := 0; i < 5; i++ {
        wg.Add(1)
        go func (i int){
            defer wg.Done()
            go fmt.Println(i)
        }(i)
    }

    wg.Wait()
}