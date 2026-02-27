package counterrace

import (
	"fmt"
	"sync"
)

func Run() {
	var wg sync.WaitGroup
    var mu sync.Mutex
    counter := 0
    
    for i:=0;i<10;i++{
        wg.Add(1)
        go func (){
            defer wg.Done()
            mu.Lock() 
            counter++
            fmt.Println(counter)
            mu.Unlock()
        }()
    }
    
    wg.Wait()
    fmt.Println("Final Counter",counter)
}