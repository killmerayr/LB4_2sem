package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// BankersAlgorithm - алгоритм банкира для избежания deadlock'а
type BankersAlgorithm struct {
	numProcesses int
	numResources int

	maxNeed   [][]int // максимум, что может потребоваться каждому процессу
	allocated [][]int // сколько выделено каждому процессу
	available []int   // сколько ресурсов свободно

	mu sync.Mutex
}

// NewBankersAlgorithm - создать новый экземпляр алгоритма банкира
func NewBankersAlgorithm(p, r int) *BankersAlgorithm {
	ba := &BankersAlgorithm{
		numProcesses: p,
		numResources: r,
		maxNeed:      make([][]int, p),
		allocated:    make([][]int, p),
		available:    make([]int, r),
	}

	for i := 0; i < p; i++ {
		ba.maxNeed[i] = make([]int, r)
		ba.allocated[i] = make([]int, r)
	}

	return ba
}

// Initialize - инициализировать систему
func (ba *BankersAlgorithm) Initialize(totalResources []int, maxNeeds [][]int) {
	ba.mu.Lock()
	defer ba.mu.Unlock()

	copy(ba.available, totalResources)
	for i := 0; i < ba.numProcesses; i++ {
		copy(ba.maxNeed[i], maxNeeds[i])
	}
}

// isSafe - проверить, является ли состояние безопасным
func (ba *BankersAlgorithm) isSafe() bool {
	work := make([]int, ba.numResources)
	copy(work, ba.available)

	finish := make([]bool, ba.numProcesses)
	count := 0

	for count < ba.numProcesses {
		found := false

		for i := 0; i < ba.numProcesses; i++ {
			if finish[i] {
				continue
			}

			// Проверить, может ли процесс завершиться
			canFinish := true
			for j := 0; j < ba.numResources; j++ {
				need := ba.maxNeed[i][j] - ba.allocated[i][j]
				if work[j] < need {
					canFinish = false
					break
				}
			}

			if canFinish {
				// Процесс может завершиться, освобождает ресурсы
				for j := 0; j < ba.numResources; j++ {
					work[j] += ba.allocated[i][j]
				}
				finish[i] = true
				found = true
				count++
				break
			}
		}

		if !found {
			return false
		}
	}

	return true
}

// RequestResources - запросить ресурсы
func (ba *BankersAlgorithm) RequestResources(processID int, request []int) bool {
	ba.mu.Lock()
	defer ba.mu.Unlock()

	// Проверить, не превышает ли запрос максимум
	for i := 0; i < ba.numResources; i++ {
		if request[i] > ba.maxNeed[processID][i]-ba.allocated[processID][i] {
			return false
		}
		if request[i] > ba.available[i] {
			return false
		}
	}

	// Пробуем выделить ресурсы
	for i := 0; i < ba.numResources; i++ {
		ba.available[i] -= request[i]
		ba.allocated[processID][i] += request[i]
	}

	// Проверить, является ли состояние безопасным
	if ba.isSafe() {
		return true
	}

	// Вернуть ресурсы обратно
	for i := 0; i < ba.numResources; i++ {
		ba.available[i] += request[i]
		ba.allocated[processID][i] -= request[i]
	}

	return false
}

// ReleaseResources - освободить ресурсы
func (ba *BankersAlgorithm) ReleaseResources(processID int, release []int) {
	ba.mu.Lock()
	defer ba.mu.Unlock()

	for i := 0; i < ba.numResources; i++ {
		ba.allocated[processID][i] -= release[i]
		ba.available[i] += release[i]
	}
}

// PrintState - вывести состояние системы
func (ba *BankersAlgorithm) PrintState() {
	ba.mu.Lock()
	defer ba.mu.Unlock()

	fmt.Print("Available resources: ")
	for _, r := range ba.available {
		fmt.Printf("%d ", r)
	}
	fmt.Println()

	fmt.Println("Allocated:")
	for i := 0; i < ba.numProcesses; i++ {
		fmt.Printf("  Process %d: ", i)
		for j := 0; j < ba.numResources; j++ {
			fmt.Printf("%d ", ba.allocated[i][j])
		}
		fmt.Println()
	}
}

func main() {
	fmt.Println("=== BANKER'S ALGORITHM ===")
	fmt.Println("Deadlock avoidance algorithm\n")

	// Инициализация
	numProcesses := 5
	numResources := 3

	totalResources := []int{10, 5, 7} // A, B, C

	// Максимальные потребности для каждого процесса
	maxNeeds := [][]int{
		{7, 5, 3}, // Process 0
		{3, 2, 2}, // Process 1
		{9, 0, 2}, // Process 2
		{2, 2, 2}, // Process 3
		{4, 3, 3}, // Process 4
	}

	banker := NewBankersAlgorithm(numProcesses, numResources)
	banker.Initialize(totalResources, maxNeeds)

	fmt.Println("Initial state:")
	banker.PrintState()
	fmt.Println()

	// Симуляция запросов ресурсов
	var wg sync.WaitGroup

	for pid := 0; pid < numProcesses; pid++ {
		wg.Add(1)
		go func(processID int) {
			defer wg.Done()
			time.Sleep(time.Duration(processID*100) * time.Millisecond)

			// Каждый процесс делает несколько запросов
			for req := 0; req < 3; req++ {
				request := []int{rand.Intn(3), rand.Intn(3), rand.Intn(3)}

				fmt.Printf("Process %d requests: ", processID)
				for _, r := range request {
					fmt.Printf("%d ", r)
				}

				if banker.RequestResources(processID, request) {
					fmt.Println(" -> GRANTED")
					time.Sleep(50 * time.Millisecond)

					// Освободить ресурсы
					banker.ReleaseResources(processID, request)
					fmt.Printf("Process %d releases resources\n", processID)
				} else {
					fmt.Println(" -> DENIED (deadlock risk)")
				}
			}
		}(pid)
	}

	wg.Wait()

	fmt.Println("\n=== Final state ===")
	banker.PrintState()
}
