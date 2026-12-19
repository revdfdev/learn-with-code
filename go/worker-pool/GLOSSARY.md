# Worker Pool — Jargon Glossary (English + Roman Hindi)

Plain-language meanings of the technical words used in [`NOTES.md`](NOTES.md) and [`pool.go`](pool.go).

| Term | Plain English | Roman Hindi |
| --- | --- | --- |
| **Goroutine** | A lightweight concurrent function managed by the Go runtime (much cheaper than an OS thread). | Go runtime ka lightweight thread/task; ek saath hazaaron goroutines chala sakte ho. |
| **Goroutine leak** | A goroutine that starts and never exits (e.g., stuck waiting on a channel that never closes), wasting memory forever. | Aisi goroutine jo shuru to ho jati hai par kabhi khatam nahi hoti (jaise unclosed channel pe atki rehna). |
| **Channel** | A typed pipe used by goroutines to pass values and synchronize with each other. | Goroutines ke beech data bhejne aur sync karne ka typed pipe. |
| **Unbuffered channel** | A channel with zero queue size (`make(chan int)`). Send blocks until another goroutine receives. | Bina buffer wala channel; jab tak receiver ready na ho, sender wait karta hai. |
| **Buffered channel** | A channel with a fixed queue size (`make(chan int, 10)`). Send only blocks when the queue is full. | Fixed queue size wala channel; queue full hone par hi sender block hota hai. |
| **Backpressure** | Slowing down the producer when consumers are busy so work doesn't pile up in memory. | Jab workers busy hon to naye kaam bhejne ki speed rok dena taaki queue/memory overfill na ho. |
| **Data race** | Two goroutines access the same variable at the same time, at least one writes, and there's no synchronization (mutex/channel/atomic). | Do goroutines ek hi variable ko bina sync ke ek saath read/write karein — bug aur unpredictable output. |
| **Race detector (`-race`)** | Go's runtime check (`go test -race`) that catches data races while tests run. | Go ka tool (`go test -race`) jo test chalte waqt data races pakadta hai. |
| **Mutex (`sync.Mutex`)** | A lock so only one goroutine can enter a critical section at a time. | Ek lock jo ensure karta hai ki ek time pe sirf ek goroutine shared data chhuye. |
| **`sync.Once`** | A helper that guarantees a function runs **exactly once** across goroutines. | Helper jo guarantee deta hai ki koi function sirf **ek hi baar** chale, chahe kitni goroutines call karein. |
| **`sync.WaitGroup`** | A counter used to wait until a group of goroutines finishes (`Add`, `Done`, `Wait`). | Ek counter jisse main goroutine wait karti hai jab tak saare workers kaam khatam na kar dein. |
| **Closure** | A function defined inside another function that remembers/uses variables from the outer function. | Function ke andar bana function jo bahar wale function ke variables access aur remember kar sakta hai. |
| **Context (`context.Context`)** | A standard object passed through calls to carry cancellation signals, deadlines, and timeouts. | Function calls me pass hone wala object jo cancellation, deadline, aur timeout ka signal deta hai. |
| **Child context** | A derived context created with `context.WithCancel(parent)`. Canceling it doesn't cancel the parent; canceling the parent cancels the child. | Parent context se bana naya context. Child cancel hone se parent nahi rukta, par parent ruke to child bhi ruk jata hai. |
| **Backing array** | The actual hidden array in memory that a Go slice points to. | Memory me woh asli array jisko ek Go slice point karta hai. |
| **Reallocate (`append`)** | When a slice runs out of capacity, Go allocates a bigger array and copies elements over (unsafe to do concurrently without sync). | Jab slice ki jagah bhar jaye to Go naya bada array banake data copy karta hai. |
| **Package-level variable** | A variable declared outside functions; shared by *every* call for the whole lifetime of the program. | Function ke bahar bana variable; poore program ki har call me shared rehta hai. |
| **Function-local variable** | A variable declared inside a function; fresh copy on every call. | Function ke andar bana variable; har call me nayi fresh copy milti hai. |
| **Dispatcher** | The loop that hands out jobs to workers one by one. | Woh loop jo ek-ek karke workers ko kaam (jobs) baantta hai. |
| **`select`** | A Go control statement that waits on multiple channel operations and runs whichever becomes ready first. | Multiple channels pe ek saath wait karta hai; jo sabse pehle ready ho uska case chalata hai. |
| **`defer`** | Schedules a call to run automatically right when the surrounding function returns. | Function return hone se theek pehle kisi cleanup line (jaise `cancel()` ya `wg.Done()`) ko automatically chalana. |
| **`close(ch)`** | Signals that no more values will be sent on a channel, letting `for range ch` loops exit. | Batata hai ki ab is channel pe aur data nahi aayega, taaki `for range ch` loop band ho sake. |
| **Sentinel error** | A predefined package error value (like `ErrInvalidWorkers`) callers check with `errors.Is`. | Pehle se bana error variable jise caller `errors.Is` se match karke check karta hai. |
| **Labeled `break`** | Naming a loop (e.g., `dispatch:`) so `break dispatch` exits the outer loop from inside a `select` or nested loop. In Go since 1.0. | Loop ko naam dena (`dispatch:`) taaki `select` ya inner loop ke andar se seedha outer loop break ho sake. Go 1.0 se hai. |
| **Range over int** | Writing `for range n` instead of `for i := 0; i < n; i++`. Added in Go 1.22. | `for i := 0; i < n; i++` ki jagah seedha `for range n` likhna. Go 1.22 me aaya. |
