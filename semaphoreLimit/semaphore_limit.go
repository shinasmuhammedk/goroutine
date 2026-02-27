// 🧠 Problem Statement
// You have 10 jobs.
// Each job:
// Takes 1 second
// Prints when it starts
// Prints when it finishes
// BUT…
// You are only allowed to run maximum 3 goroutines at the same time.

package semaphorelimit

import (
	"fmt"
	"sync"
	"time"
)

func Run(){
    var wg sync.WaitGroup
    
    sem := make(chan struct{}, 3)
    
    for i := 0; i <= 10; i++ {
        wg.Add(1)
        
        go func(jobId int){
            defer wg.Done()
            
            sem <- struct{}{}
            defer func ()  {
              <- sem  
            }()
            
            fmt.Println("Job",jobId,"started")
            time.Sleep(time.Second)
            fmt.Println("Job",jobId,"finished")
        }(i)
    }
    wg.Wait()
}