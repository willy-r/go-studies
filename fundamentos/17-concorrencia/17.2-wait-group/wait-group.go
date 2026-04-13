package main

import (
	"fmt"
	"sync"
	"time"
)

func escrever(texto string) {
	for i := 0; i < 5; i++ {
		fmt.Println(texto)
		time.Sleep(time.Second)
	}
}

func main() {
	var waitGroup sync.WaitGroup
	waitGroup.Add(4) // Adiciona 4 goroutines ao wait group

	go func() {
		escrever("Olá, Mundo!")
		waitGroup.Done() // Indica que esta goroutine terminou
	}()

	go func() {
		escrever("Programando em Go!")
		waitGroup.Done() // Indica que esta goroutine terminou
	}()

	go func() {
		escrever("Goroutine 3!")
		waitGroup.Done() // Indica que esta goroutine terminou
	}()

	go func() {
		escrever("Goroutine 4!")
		waitGroup.Done() // Indica que esta goroutine terminou
	}()

	waitGroup.Wait() // Aguarda até que todas as goroutines tenham chamado Done()
}
