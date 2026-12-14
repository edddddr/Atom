package main

import (
	"fmt"
	"runtime"
	"time"
)

func leaky() {

	ch := make(chan int)
	go func() {
		v := <-ch // blocks forever: nobody will ever send
		fmt.Println(v)
	}()
}

func main() {
	for i := 0; i < 1000; i++ {
		leaky()
	}

	time.Sleep(100 * time.Millisecond)
	fmt.Println("goroutines:", runtime.NumGoroutine())
}
