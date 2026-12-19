package main

import (
	"fmt"
	"sync"
)

func main() {
	// A channel is a pipe where we send job numbers (1, 2, 3, 4, 5).
	// Hindi: Yeh ek pipe hai jisme hum job numbers (1..5) bhejenge.
	jobs := make(chan int)

	// WaitGroup counts how many workers are still running.
	// Hindi: WaitGroup ginta hai ki abhi kitne workers kaam kar rahe hain.
	var wg sync.WaitGroup

	// Step 1: Start 2 workers (like hiring 2 chefs in a kitchen).
	// Hindi: Step 1 — 2 workers start karo (jaise kitchen me 2 chefs).
	for w := 1; w <= 2; w++ {
		// Tell WaitGroup "1 more worker is starting" BEFORE calling go.
		// Hindi: go likhne se PEHLE counter +1 karo.
		wg.Add(1)

		go func() {
			// When this worker finishes, tell WaitGroup "I'm done" (-1).
			// Hindi: Jab yeh worker khatam ho jaye, counter -1 karo.
			defer wg.Done()

			// Keep taking job numbers from the channel until it is closed.
			// Hindi: Jab tak jobs channel close na ho, ek-ek job uthate raho.
			// Each number goes to ONLY ONE worker (never duplicated).
			// Hindi: Ek job number sirf EK hi worker ko milta hai.
			for n := range jobs {
				fmt.Printf("worker %d working on job %d\n", w, n)
			}

			fmt.Printf("worker %d done\n", w)
		}()
	}

	// Step 2: Send 5 jobs into the channel.
	// Hindi: Step 2 — 5 jobs channel me bhejo.
	// Because jobs is unbuffered, each send waits until a worker picks it up.
	// Hindi: Channel unbuffered hai, isliye jab tak worker free na ho send wait karta hai.
	for i := 1; i <= 5; i++ {
		jobs <- i
	}

	// Tell all workers: "No more jobs are coming!"
	// Without this line, both workers wait forever (deadlock / leak).
	// Hindi: Workers ko batao "ab aur jobs nahi aayenge".
	// Iske bina dono workers forever wait karke atak jayenge.
	close(jobs)

	// Step 3: Wait here until both workers call wg.Done().
	// Hindi: Step 3 — yahin ruk jao jab tak dono workers wg.Done() na bol dein.
	wg.Wait()

	fmt.Println("all jobs finished")
}
