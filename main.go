package main

import (
	"fmt"
	"time"
)

// --- Paso 1: Definir la estructura del worker ---
func worker(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		fmt.Printf("Worker %d started job %d\n", id, job)
		time.Sleep(time.Second)
		fmt.Printf("Worker %d finished job %d\n", id, job)
		results <- job * 2
	}
}

func main() {
	const numJobs = 20
	const numWorkers = 4

	// --- Paso 2: Crear el worker pool ---
	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, results)
	}

	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// --- Paso 3: Recibir los resultados ---
	for a := 1; a <= numJobs; a++ {
		result := <-results
		fmt.Printf("Resultado recibido: %d\n", result)
	}

	fmt.Println("All jobs processed")
}
