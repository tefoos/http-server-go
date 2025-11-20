package main

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"
)

func TestConcurrency(t *testing.T) {
	start := time.Now()

	// Lanzar 3 requests concurrentes
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			resp, _ := http.Get("http://localhost:4221")
			resp.Body.Close()
			fmt.Printf("Request %d completado\n", id)
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)

	// Si cada request toma 2s y se ejecutan en paralelo,
	// el total debe ser ~2s, no 6s
	fmt.Printf("Tiempo total: %v\n", duration)
}
