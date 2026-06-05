package belajar_golang_goroutines

import (
	"fmt"
	"strconv"
	"testing"
	"time"
)

func TestCreateChannel(t *testing.T) {
	channel := make(chan string)
	defer close(channel)

	go func() {
		time.Sleep(2 * time.Second)
		channel <- "Rafi Zimraan Arjuna Wijaya"
		fmt.Println("Mengirim Data Ke Channel")
	}()

	data := <-channel
	fmt.Println(data)

	time.Sleep(5 * time.Second)
}

func GiveMeResponse(channel chan string) {
	time.Sleep(2 * time.Second)
	channel <- "Rafi Zimraan Arjuna Wijaya"
}

func TestCreatAsParameter(t *testing.T) {

	channel := make(chan string)
	defer close(channel)

	go GiveMeResponse(channel)

	data := <-channel
	fmt.Println(data)

	time.Sleep(5 * time.Second)
}

// Menerima Data
func OnlyIn(channel chan<- string) {
	time.Sleep(2 * time.Second)
	channel <- "Rafi Zimraan Arjuna Wijaya"
}

// Mengeluarkan Data
func OnlyOut(channel <-chan string) {
	data := <-channel
	fmt.Println(data)
}

func TestRangeChannel(t *testing.T) {
	channel := make(chan string)

	go func() {
		for i := 0; i < 10; i++ {
			channel <- "Perulangan ke " + strconv.Itoa(i)
		}
		close(channel)
	}()

	for data := range channel {
		fmt.Println("Menerima Data:", data)
	}

	fmt.Println("selesai")
}
