package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	cond := sync.NewCond(&sync.Mutex{})
	ready := false

	go func() {
		cond.L.Lock()
		for !ready {
			fmt.Println("No.1 is wait")
			cond.Wait()
		}
		fmt.Println("No.1 is ready")
		cond.L.Unlock()
	}()

	go func() {
		cond.L.Lock()
		for !ready {
			fmt.Println("No.2 is wait")
			cond.Wait()
		}
		fmt.Println("No.2 is ready")
		cond.L.Unlock()
	}()

	time.Sleep(2 * time.Second)
	cond.L.Lock()
	fmt.Println("Main Thread is running")
	cond.Broadcast()
	cond.L.Unlock()
	time.Sleep(2 * time.Second)
	fmt.Println("Main Thread over")
}
