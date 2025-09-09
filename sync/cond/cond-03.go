package main

import (
	"fmt"
	"sync"
)

func main() {
	cond := sync.NewCond(&sync.Mutex{})
	ready := false

	var wg sync.WaitGroup
	wg.Add(2)

	var wgReady sync.WaitGroup
	wgReady.Add(2)

	go func() {
		defer wg.Done()

		cond.L.Lock()
		for !ready {
			fmt.Println("No.1 is wait")
			wgReady.Done()
			cond.Wait()
		}
		fmt.Println("No.1 is ready")
		cond.L.Unlock()
	}()

	go func() {
		defer wg.Done()

		cond.L.Lock()
		for !ready {
			fmt.Println("No.2 is wait")
			wgReady.Done()
			cond.Wait()
		}
		fmt.Println("No.2 is ready")
		cond.L.Unlock()
	}()

	wgReady.Wait()

	cond.L.Lock()
	fmt.Println("Main Thread is running")
	ready = true
	cond.Broadcast()
	cond.L.Unlock()

	wg.Wait()
	fmt.Println("all goroutine is done")
}
