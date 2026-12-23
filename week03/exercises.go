//B1. Wait for them.
func runB1NoWaitGroup() {
	for i := 1; i <= 5; i++ {
		go fmt.Println("hello", i)
	}
}

func runB1WithWaitGroup() {
	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			fmt.Println("hello", n)
		}(i)
	}
	wg.Wait()
}

//B2. Predict.
func runB2() {
	ch := make(chan int, 2)
	ch <- 10
	ch <- 20
	close(ch)
	for v := range ch {
		fmt.Print(v, " ")
	}
	v, ok := <-ch
	fmt.Println(v, ok)
}

//B3. Fix the deadlock in two different ways:
func runB3Buffered() {
	ch := make(chan string, 1)
	ch <- "ping"
	fmt.Println(<-ch)
}

func runB3Goroutine() {
	ch := make(chan string)
	go func() {
		ch <- "ping"
	}()
	fmt.Println(<-ch)
}

//B4. Results in order
func squares(nums []int) []int {
	res := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Add(1)
		go func(idx, val int) {
			defer wg.Done()
			res[idx] = val * val
		}(i, n)
	}
	wg.Wait()
	return res
}

//I1. Predict select.
func runI1() {
	jobs := make(chan int, 1)
	for i := 1; i <= 3; i++ {
		select {
		case jobs <- i:
			fmt.Println("queued", i)
		default:
			fmt.Println("full", i)
		}
	}
}

//I2. Timeout
func firstOrTimeout(ch <-chan string, d time.Duration) (string, error) {
	select {
	case v, ok := <-ch:
		if !ok {
			return "", errors.New("channel closed")
		}
		return v, nil
	case <-time.After(d):
		return "", context.DeadlineExceeded
	}
}

//I3. Find and fix the race.
func collectTitlesSafe(titles []string, workers int) []string {
	var (
		mu  sync.Mutex
		out []string
		wg  sync.WaitGroup
	)
	size := (len(titles) + workers - 1) / workers
	for start := 0; start < len(titles); start += size {
		end := min(start+size, len(titles))
		wg.Add(1)
		go func(part []string) {
			defer wg.Done()
			for _, t := range part {
				mu.Lock()
				out = append(out, t)
				mu.Unlock()
			}
		}(titles[start:end])
	}
	wg.Wait()
	return out
}

//I4. Count by year.
func countByYear(ctx context.Context, books []batch.Book, after, workers int) map[int]int {
	jobs := make(chan batch.Book)
	years := make(chan int)
	var wg sync.WaitGroup

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				if b.Year > after {
					select {
					case years <- b.Year:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(years)
	}()

	go func() {
		defer close(jobs)
		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	counts := make(map[int]int)
	for y := range years {
		counts[y]++
	}
	return counts
}

//A1. Two counts, one pass
type Counts struct {
	After2000  int
	Before1970 int
}

func CountChannelsTwo(ctx context.Context, books []batch.Book, workers int) (Counts, error) {
	jobs := make(chan batch.Book)
	results := make(chan Counts)
	var wg sync.WaitGroup

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				var c Counts
				if b.Year > 2000 {
					c.After2000 = 1
				}
				if b.Year < 1970 {
					c.Before1970 = 1
				}
				if c.After2000 == 0 && c.Before1970 == 0 {
					continue
				}
				select {
				case results <- c:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		defer close(jobs)
		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	var total Counts
	for r := range results {
		total.After2000 += r.After2000
		total.Before1970 += r.Before1970
	}
	return total, ctx.Err()
}

//A2. Timeout instead of cancel
func runA2(books []batch.Book) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithTimeout(context.Background(), time.Microsecond)
	defer cancel()

	jobs := make(chan batch.Book)
	results := make(chan int)
	var wg sync.WaitGroup

	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				time.Sleep(time.Millisecond)
				if b.Year > 2000 {
					select {
					case results <- 1:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		defer close(jobs)
		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	total := 0
	for r := range results {
		total += r
	}
	time.Sleep(20 * time.Millisecond)

	fmt.Println("partial count:", total)
	fmt.Println("error:", ctx.Err())
	fmt.Println("all workers exited:", runtime.NumGoroutine() == before)
}

//A3. Benchmark the idea
func runA3() {
	books := batch.Generate(1_000_000)
	const after = 2000

	t0 := time.Now()
	seq := batch.CountSequential(books, after)
	dSeq := time.Since(t0)

	t1 := time.Now()
	ch, _ := batch.CountChannels(context.Background(), books, after, 4)
	dCh := time.Since(t1)

	t2 := time.Now()
	mu := batch.CountMutex(books, after, 4)
	dMu := time.Since(t2)

	fmt.Printf("seq=%d (%v), ch=%d (%v), mu=%d (%v)\n", seq, dSeq, ch, dCh, mu, dMu)
}

//A4. Fewer messages
func CountChannelsLocal(ctx context.Context, books []batch.Book, after, workers int) (int, error) {
	jobs := make(chan batch.Book)
	results := make(chan int, workers)
	var wg sync.WaitGroup

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := 0
			for b := range jobs {
				if b.Year > after {
					local++
				}
			}
			select {
			case results <- local:
			case <-ctx.Done():
				return
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		defer close(jobs)
		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	total := 0
	for r := range results {
		total += r
	}
	return total, ctx.Err()
}