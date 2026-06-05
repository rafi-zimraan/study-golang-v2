package belajar_golang_goroutines

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestContext(t *testing.T) {
	background := context.Background()
	fmt.Println(background)

	todo := context.TODO()
	fmt.Println(todo)
}

func TestContextWithValue(t *testing.T) {
	contextA := context.Background()

	contextB := context.WithValue(contextA, "Baju", "B")
	contextC := context.WithValue(contextA, "Celana", 20)
	contextD := context.WithValue(contextA, "Daun", "C")
	contextF := context.WithValue(contextA, "Venezuela", 20)

	fmt.Println(contextB.Value("Baju"))
	fmt.Println(contextC.Value("Celana"))
	fmt.Println(contextD.Value("Daun"))
	fmt.Println(contextF.Value("Venezuela"))
}

func CreateCounter(ctx context.Context) <-chan int {
	destination := make(chan int)

	go func() {
		defer close(destination)
		counter := 1
		for {
			select {
			case <-ctx.Done():
				return
			default:
				destination <- counter
				counter++
				time.Sleep(1 * time.Second) // simulasi slow processing
			}
		}
	}()

	return destination
}

func TestContextWithCancel(t *testing.T) {
	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	parent := context.Background()
	ctx, cancel := context.WithCancel(parent)

	destination := CreateCounter(ctx) // create counter dengan context

	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	for i := range destination {
		fmt.Println("Counter", i)
		if i == 10 {
			break
		}
	}

	cancel() // mengirim sinyal ke goroutine untuk berhenti

	time.Sleep(2 * time.Second)

	fmt.Println("Total Goroutine", runtime.NumGoroutine())
}

func TestContextWithTimeOut(t *testing.T) {
	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	parent := context.Background()
	ctx, cancel := context.WithTimeout(parent, 5*time.Second) // membuat context dengan timeout 5 detik
	defer cancel()

	destination := CreateCounter(ctx) // create counter dengan context

	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	for i := range destination {
		fmt.Println("Counter", i)
		if i == 10 {
			break
		}
	}

	time.Sleep(2 * time.Second)

	fmt.Println("Total Goroutine", runtime.NumGoroutine())
}

func TestContextWithTimeDeadline(t *testing.T) {
	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	parent := context.Background()
	ctx, cancel := context.WithDeadline(parent, time.Now().Add(5*time.Second)) // membuat context dengan deadline 5 detik
	defer cancel()

	destination := CreateCounter(ctx) // create counter dengan context

	fmt.Println("Total Goroutine", runtime.NumGoroutine())

	for i := range destination {
		fmt.Println("Counter", i)
		if i == 10 {
			break
		}
	}

	time.Sleep(2 * time.Second)

	fmt.Println("Total Goroutine", runtime.NumGoroutine())
}
