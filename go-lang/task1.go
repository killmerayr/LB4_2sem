package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

const (
	THREADS    = 8
	ITERATIONS = 10000
)

// MutexTest - тестирование мьютекса
type MutexTest struct {
	mu         sync.Mutex
	cnt        int
	threadTime []int64
}

func (mt *MutexTest) benchmark() {
	mt.cnt = 0
	mt.threadTime = make([]int64, THREADS)
	var wg sync.WaitGroup

	for i := 0; i < THREADS; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			start := time.Now()

			for j := 0; j < ITERATIONS; j++ {
				mt.mu.Lock()
				mt.cnt++
				mt.mu.Unlock()
			}

			elapsed := time.Since(start).Milliseconds()
			mt.threadTime[id] = elapsed
			fmt.Printf("Thread %d (%d ms)\n", id, elapsed)
		}(i)
	}

	wg.Wait()
	printStats(mt.threadTime, "MUTEX")
}

// SemaphoreTest - тестирование семафора
type SemaphoreTest struct {
	sem        chan struct{}
	cnt        int
	threadTime []int64
	mu         sync.Mutex
}

func (st *SemaphoreTest) benchmark() {
	st.sem = make(chan struct{}, 1)
	st.sem <- struct{}{}
	st.cnt = 0
	st.threadTime = make([]int64, THREADS)
	var wg sync.WaitGroup

	for i := 0; i < THREADS; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			start := time.Now()

			for j := 0; j < ITERATIONS; j++ {
				<-st.sem
				st.mu.Lock()
				st.cnt++
				st.mu.Unlock()
				st.sem <- struct{}{}
			}

			elapsed := time.Since(start).Milliseconds()
			st.threadTime[id] = elapsed
			fmt.Printf("Thread %d (%d ms)\n", id, elapsed)
		}(i)
	}

	wg.Wait()
	printStats(st.threadTime, "SEMAPHORE")
}

// AtomicTest - тестирование atomic операций
type AtomicTest struct {
	cnt        int64
	threadTime []int64
}

func (at *AtomicTest) benchmark() {
	at.cnt = 0
	at.threadTime = make([]int64, THREADS)
	var wg sync.WaitGroup

	for i := 0; i < THREADS; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			start := time.Now()

			for j := 0; j < ITERATIONS; j++ {
				atomic.AddInt64(&at.cnt, 1)
			}

			elapsed := time.Since(start).Milliseconds()
			at.threadTime[id] = elapsed
			fmt.Printf("Thread %d (%d ms)\n", id, elapsed)
		}(i)
	}

	wg.Wait()
	printStats(at.threadTime, "ATOMIC")
}

// ChannelTest - тестирование каналов (producer-consumer)
type ChannelTest struct {
	buffer     chan int
	threadTime []int64
}

func (ct *ChannelTest) benchmark() {
	ct.buffer = make(chan int, 100)
	ct.threadTime = make([]int64, THREADS)
	var wg sync.WaitGroup

	producerCount := THREADS / 2
	consumerCount := THREADS - producerCount

	// Producers
	for i := 0; i < producerCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			start := time.Now()

			for j := 0; j < ITERATIONS; j++ {
				ct.buffer <- j
			}

			elapsed := time.Since(start).Milliseconds()
			ct.threadTime[id] = elapsed
		}(i)
	}

	// Consumers
	for i := 0; i < consumerCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			start := time.Now()

			consumed := 0
			for consumed < (ITERATIONS * producerCount / consumerCount) {
				<-ct.buffer
				consumed++
			}

			elapsed := time.Since(start).Milliseconds()
			ct.threadTime[producerCount+id] = elapsed
		}(i)
	}

	wg.Wait()
	close(ct.buffer)
	printStats(ct.threadTime, "CHANNEL")
}

func printStats(times []int64, name string) {
	if len(times) == 0 {
		return
	}

	var total int64
	for _, t := range times {
		total += t
	}
	avg := total / int64(len(times))

	minTime := times[0]
	maxTime := times[0]
	for _, t := range times {
		if t < minTime {
			minTime = t
		}
		if t > maxTime {
			maxTime = t
		}
	}

	fmt.Printf("Avg: %d ms | Min: %d ms | Max: %d ms\n", avg, minTime, maxTime)
	fmt.Printf("Result for %s: %d ms\n\n", name, avg)
}

func main() {
	fmt.Printf("Threads: %d | Iterations: %d\n\n", THREADS, ITERATIONS)

	fmt.Println("=== MUTEX ===")
	mt := &MutexTest{}
	mt.benchmark()

	fmt.Println("=== SEMAPHORE ===")
	st := &SemaphoreTest{}
	st.benchmark()

	fmt.Println("=== ATOMIC ===")
	at := &AtomicTest{}
	at.benchmark()

	fmt.Println("=== CHANNEL ===")
	ct := &ChannelTest{}
	ct.benchmark()
}
