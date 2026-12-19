package main

import (
	"fmt"
	"time"
)

func main() {
	// A ticker sends one signal every 500ms (= max 2 requests per second).
	// Hindi: Ticker har 500ms me 1 signal bhejta hai (= max 2 requests per second).
	limiter := time.NewTicker(500 * time.Millisecond)

	// Always stop a ticker when done so its timer resources don't leak.
	// Hindi: Kaam khatam hone pe ticker.Stop() zaroor call karo, warna leak hota hai.
	defer limiter.Stop()

	for i := 1; i <= 5; i++ {
		// Wait here until the next tick arrives (like waiting for a new arcade token).
		// Hindi: Agle tick ka wait karo (jaise naye token ka wait karna).
		<-limiter.C
		fmt.Printf("request %d allowed at %s\n", i, time.Now().Format("15:04:05.000"))
	}
}
