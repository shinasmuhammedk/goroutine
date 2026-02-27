package main

import (
	// "fmt"
	// "goroutines/loop"
	// counterrace "goroutines/counterRace"
	// semaphorelimit "goroutines/semaphoreLimit"
	// goroutinesleep "goroutines/goroutineSleep"
	linkedlist "goroutines/linkedList"
	// simplegoroutine "goroutines/simpleGoroutine"
	// "goroutines/nested"
	// "goroutines/simple"
	"time"
)

func main() {
	// go simple.SimpleLaunch()
    // fmt.Println("Hello from main")
    
    // loop.Run()
    
    // nested.Run()
    
    // counterrace.Run()
    
    // semaphorelimit.Run()
    
    // simplegoroutine.Run()
    
    // goroutinesleep.Run()
    
    var list linkedlist.LinkedList
    list.InsertAtEnd(99)
    list.InsertAtEnd(998)
    list.InsertAtFirst(10)
    list.InsertAtFirst(1)
    list.Display()
    list.FindMiddle()
 
    time.Sleep(time.Millisecond)
}