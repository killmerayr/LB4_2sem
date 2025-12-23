package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	EMPLOYEES_COUNT = 1000000
	THREADS         = 1000
)

// Employee - структура сотрудника
type Employee struct {
	Name      string
	Gender    rune
	BirthYear int
	Grade     string
}

// generateEmployees - генерирует случайные данные сотрудников
func generateEmployees(count int) []Employee {
	employees := make([]Employee, count)

	firstNames := []string{"Ivan", "Petr", "Alexey", "Dmitry", "Sergey",
		"Anna", "Elena", "Maria", "Olga", "Irina"}
	lastNames := []string{"Petrov", "Ivanov", "Sidorov", "Sokolov", "Lebedev",
		"Orlov", "Volkov", "Pavlov", "Smirnov", "Vasiliev"}
	grades := []string{"junior", "middle", "senior"}

	for i := 0; i < count; i++ {
		employees[i].Name = firstNames[rand.Intn(len(firstNames))] + " " +
			lastNames[rand.Intn(len(lastNames))]
		if rand.Intn(2) == 0 {
			employees[i].Gender = 'M'
		} else {
			employees[i].Gender = 'F'
		}
		employees[i].BirthYear = 1970 + rand.Intn(36)
		employees[i].Grade = grades[rand.Intn(len(grades))]
	}

	return employees
}

// getAge - вычисляет возраст
func getAge(birthYear int) int {
	return 2025 - birthYear
}

// processSingleThread - однопоточная обработка
func processSingleThread(employees []Employee) map[string]float64 {
	gradeStats := make(map[string][2]int64) // grade -> [sum, count]

	for _, emp := range employees {
		age := getAge(emp.BirthYear)
		stats := gradeStats[emp.Grade]
		stats[0] += int64(age)
		stats[1]++
		gradeStats[emp.Grade] = stats
	}

	results := make(map[string]float64)
	for grade, stats := range gradeStats {
		results[grade] = float64(stats[0]) / float64(stats[1])
	}

	return results
}

// MultiThreadProcessor - многопоточный обработчик
type MultiThreadProcessor struct {
	employees  []Employee
	gradeStats map[string][2]int64
	mu         sync.Mutex
}

// processChunk - обрабатывает кусок данных
func (mtp *MultiThreadProcessor) processChunk(start, end int) {
	localStats := make(map[string][2]int64)

	for i := start; i < end; i++ {
		emp := mtp.employees[i]
		age := getAge(emp.BirthYear)
		stats := localStats[emp.Grade]
		stats[0] += int64(age)
		stats[1]++
		localStats[emp.Grade] = stats
	}

	// Слияние с глобальной статистикой
	mtp.mu.Lock()
	defer mtp.mu.Unlock()

	for grade, stats := range localStats {
		globalStats := mtp.gradeStats[grade]
		globalStats[0] += stats[0]
		globalStats[1] += stats[1]
		mtp.gradeStats[grade] = globalStats
	}
}

// getResults - получить результаты
func (mtp *MultiThreadProcessor) getResults() map[string]float64 {
	mtp.mu.Lock()
	defer mtp.mu.Unlock()

	results := make(map[string]float64)
	for grade, stats := range mtp.gradeStats {
		results[grade] = float64(stats[0]) / float64(stats[1])
	}
	return results
}

// processMultiThread - многопоточная обработка
func processMultiThread(employees []Employee, numThreads int) map[string]float64 {
	processor := &MultiThreadProcessor{
		employees:  employees,
		gradeStats: make(map[string][2]int64),
	}

	var wg sync.WaitGroup
	chunkSize := len(employees) / numThreads

	for i := 0; i < numThreads; i++ {
		wg.Add(1)
		start := i * chunkSize
		end := start + chunkSize
		if i == numThreads-1 {
			end = len(employees)
		}

		go func() {
			defer wg.Done()
			processor.processChunk(start, end)
		}()
	}

	wg.Wait()
	return processor.getResults()
}

func main() {
	rand.Seed(time.Now().UnixNano())

	employees := generateEmployees(EMPLOYEES_COUNT)

	// ОДНОПОТОЧНАЯ ОБРАБОТКА
	fmt.Println("=== SINGLE THREAD PROCESSING ===")
	startSingle := time.Now()
	resultsSingle := processSingleThread(employees)
	timeSingle := time.Since(startSingle)

	fmt.Printf("Time: %d ms\n", timeSingle.Milliseconds())
	fmt.Println("Results:")
	for grade, avgAge := range resultsSingle {
		fmt.Printf("  %s: %.2f years\n", grade, avgAge)
	}
	fmt.Println()

	// МНОГОПОТОЧНАЯ ОБРАБОТКА
	fmt.Printf("=== MULTI THREAD PROCESSING (%d threads) ===\n", THREADS)
	startMulti := time.Now()
	resultsMulti := processMultiThread(employees, THREADS)
	timeMulti := time.Since(startMulti)

	fmt.Printf("Time: %d ms\n", timeMulti.Milliseconds())
	fmt.Println("Results:")
	for grade, avgAge := range resultsMulti {
		fmt.Printf("  %s: %.2f years\n", grade, avgAge)
	}
	fmt.Println()

	// СРАВНЕНИЕ
	fmt.Println("=== COMPARISON ===")
	speedup := float64(timeSingle.Milliseconds()) / float64(timeMulti.Milliseconds())
	efficiency := speedup / float64(THREADS) * 100

	fmt.Printf("Single thread time:  %d ms\n", timeSingle.Milliseconds())
	fmt.Printf("Multi thread time:   %d ms\n", timeMulti.Milliseconds())
	fmt.Printf("Speedup:             %.2fx\n", speedup)
	fmt.Printf("Efficiency:          %.2f%%\n", efficiency)
}
