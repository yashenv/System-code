package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	ch := make(chan struct{}, 3)
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			ch <- struct{}{}
			fmt.Println("done %d", id)
			time.Sleep(1 * time.Second)
			<-ch
		}(i)
	}
	wg.Wait()
}
